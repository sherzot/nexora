package runmonitor

import (
	"context"
	"encoding/json"
	"github.com/sherzot/nexora/internal/inference"
	"github.com/sherzot/nexora/internal/platform/r1pilot"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

type testReader struct {
	clock            *atomic.Int64
	expireDuringRead atomic.Bool
	hold             atomic.Bool
	entered          chan struct{}
	release          chan struct{}
	calls            atomic.Int64
	denied           atomic.Bool
	account          r1pilot.Account
}

func (f *testReader) Read(ctx context.Context, account r1pilot.Account) (inference.Result, error) {
	f.calls.Add(1)
	if f.denied.Load() || account != f.account {
		return inference.Result{}, inference.ErrDenied
	}
	if f.hold.Load() {
		f.entered <- struct{}{}
		select {
		case <-ctx.Done():
			return inference.Result{}, ctx.Err()
		case <-f.release:
		}
	}
	if f.expireDuringRead.Swap(false) {
		f.clock.Add(int64(5 * time.Minute))
	}
	a, b := int64(39), int64(7)
	return inference.Result{ParentRun: "run_" + strings.Repeat("1", 32), ChildRun: "run_" + strings.Repeat("2", 32), State: "Finished", Outcome: "Succeeded", Effect: "response_observed", Text: "NEXORA_R1_READY", InputTokens: &a, OutputTokens: &b}, nil
}
func (f *testReader) ExpectedAccount() r1pilot.Account { return f.account }
func (f *testReader) Close() error                     { return nil }
func httpFixture(t *testing.T) (*Server, *testReader, *httptest.Server, *atomic.Int64) {
	t.Helper()
	reader := &testReader{account: r1pilot.Account{UID: uint32(os.Geteuid()), GID: uint32(os.Getegid())}}
	clock := new(atomic.Int64)
	clock.Store(time.Now().UnixNano())
	reader.clock = clock
	reader.entered = make(chan struct{}, 1)
	reader.release = make(chan struct{})
	server := &Server{reader: reader, assets: map[string]servedAsset{"/index.html": {[]byte("reviewed"), "text/html"}}, now: func() time.Time { return time.Unix(0, clock.Load()) }}
	transport := httptest.NewServer(server)
	t.Cleanup(transport.Close)
	server.origin = transport.URL
	server.host = strings.TrimPrefix(transport.URL, "http://")
	return server, reader, transport, clock
}
func requestAPI(t *testing.T, transport *httptest.Server, method, path, body, token string, change func(*http.Request)) (int, map[string]any) {
	t.Helper()
	req, err := http.NewRequest(method, transport.URL+path, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Origin", transport.URL)
	req.Header.Set("Sec-Fetch-Site", "same-origin")
	req.Header.Set("X-Nexora-Monitor", "1")
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	if change != nil {
		change(req)
	}
	reply, err := transport.Client().Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer reply.Body.Close()
	data, err := io.ReadAll(reply.Body)
	if err != nil {
		t.Fatal(err)
	}
	if reply.Header.Get("Cache-Control") != "no-store" || reply.Header.Get("X-Frame-Options") != "DENY" || reply.Header.Get("Access-Control-Allow-Origin") != "" {
		t.Fatal("response protections")
	}
	var value map[string]any
	if json.Unmarshal(data, &value) != nil {
		t.Fatal(string(data))
	}
	return reply.StatusCode, value
}
func paired(t *testing.T, s *Server, transport *httptest.Server) string {
	t.Helper()
	code, err := s.sessions.issue(s.now())
	if err != nil {
		t.Fatal(err)
	}
	status, reply := requestAPI(t, transport, "POST", "/api/pair", `{"pairing_code":"`+code+`"}`, "", nil)
	if status != 200 || reply["code"] != "PAIRED" {
		t.Fatal(status, reply)
	}
	return reply["session_token"].(string)
}
func TestHTTPCurrentReadRevocationLimitsAndExpiry(t *testing.T) {
	s, reader, transport, clock := httpFixture(t)
	token := paired(t, s, transport)
	status, reply := requestAPI(t, transport, "GET", "/api/run", "", token, nil)
	if status != 200 || reply["code"] != "OK" {
		t.Fatal(status, reply)
	}
	if _, ok := reply["run"].(map[string]any)["Token"]; ok {
		t.Fatal("private token disclosed")
	}
	status, _ = requestAPI(t, transport, "GET", "/api/run", "", token, nil)
	if status != 429 {
		t.Fatal("poll cap", status)
	}
	clock.Add(int64(5 * time.Second))
	reader.denied.Store(true)
	status, reply = requestAPI(t, transport, "GET", "/api/run", "", token, nil)
	if status != 403 || reply["code"] != "DENIED" || reply["run"] != nil {
		t.Fatal("revocation disclosure", status, reply)
	}
	reader.denied.Store(false)
	clock.Add(int64(5 * time.Second))
	status, _ = requestAPI(t, transport, "GET", "/api/run", "", token, func(r *http.Request) { r.Header.Del("Origin"); r.Header.Set("Referer", transport.URL+"/") })
	if status != 200 {
		t.Fatal("same origin Referer", status)
	}
	clock.Add(int64(5 * time.Minute))
	status, reply = requestAPI(t, transport, "GET", "/api/run", "", token, nil)
	if status != 403 || reply["code"] != "EXPIRED" {
		t.Fatal("expiry", reply)
	}
}
func TestHTTPDenialsHappenBeforeProtectedLookup(t *testing.T) {
	s, reader, transport, _ := httpFixture(t)
	token := paired(t, s, transport)
	before := reader.calls.Load()
	cases := []struct {
		name, path string
		change     func(*http.Request)
	}{
		{"foreign origin", "/api/run", func(r *http.Request) { r.Header.Set("Origin", "https://foreign.invalid") }},
		{"null origin", "/api/run", func(r *http.Request) { r.Header.Set("Origin", "null") }},
		{"wrong host", "/api/run", func(r *http.Request) { r.Host = "localhost:1234" }},
		{"forwarded", "/api/run", func(r *http.Request) { r.Header.Set("X-Forwarded-Host", s.host) }},
		{"missing origin evidence", "/api/run", func(r *http.Request) { r.Header.Del("Origin") }},
		{"foreign fetch", "/api/run", func(r *http.Request) { r.Header.Set("Sec-Fetch-Site", "cross-site") }},
		{"missing custom header", "/api/run", func(r *http.Request) { r.Header.Del("X-Nexora-Monitor") }},
		{"target query", "/api/run?target=other", nil},
		{"dispatch", "/api/execute", nil},
		{"admin", "/api/admin", nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			status, reply := requestAPI(t, transport, "GET", tc.path, "", token, tc.change)
			if status < 400 || reply["run"] != nil {
				t.Fatal(status, reply)
			}
		})
	}
	if reader.calls.Load() != before {
		t.Fatal("invalid requests reached owner")
	}
}
func TestMalformedPairingAndUnpairedReadDeny(t *testing.T) {
	_, reader, transport, _ := httpFixture(t)
	for _, body := range []string{`{"pairing_code":"x","pairing_code":"y"}`, `{"pairing_code":"x","uid":501}`, strings.Repeat("x", 1025), `null`} {
		status, reply := requestAPI(t, transport, "POST", "/api/pair", body, "", nil)
		if status < 400 || reply["run"] != nil {
			t.Fatal(status, reply)
		}
	}
	status, reply := requestAPI(t, transport, "GET", "/api/run", "", "", nil)
	if status != 403 || reply["run"] != nil || reader.calls.Load() != 0 {
		t.Fatal(status, reply)
	}
}
func TestProjectionRejectsInvalidStateAndPreservesUnknownUsage(t *testing.T) {
	r := inference.Result{ParentRun: "run_" + strings.Repeat("1", 32), ChildRun: "run_" + strings.Repeat("2", 32), State: "Finished", Outcome: "Indeterminate", Effect: "may_have_run"}
	view, err := project(r, time.Now())
	if err != nil || view.Input != nil || view.Output != nil {
		t.Fatal(err)
	}
	r.ChildRun = r.ParentRun
	if _, err = project(r, time.Now()); err == nil {
		t.Fatal("identity collision")
	}
	r.ChildRun = "run_" + strings.Repeat("2", 32)
	r.Text = "unacknowledged output"
	if _, err = project(r, time.Now()); err == nil {
		t.Fatal("failed output disclosure")
	}
}

func TestLeaseExpiryDuringReadPreventsDisclosure(t *testing.T) {
	s, reader, transport, _ := httpFixture(t)
	token := paired(t, s, transport)
	reader.expireDuringRead.Store(true)
	status, reply := requestAPI(t, transport, "GET", "/api/run", "", token, nil)
	if status != 403 || reply["code"] != "EXPIRED" || reply["run"] != nil {
		t.Fatal("expired lease disclosed", status, reply)
	}
}
func TestOneInflightReadAndUpstreamDeadline(t *testing.T) {
	s, reader, transport, _ := httpFixture(t)
	token := paired(t, s, transport)
	reader.hold.Store(true)
	done := make(chan int, 1)
	go func() { status, _ := requestAPI(t, transport, "GET", "/api/run", "", token, nil); done <- status }()
	select {
	case <-reader.entered:
	case <-time.After(time.Second):
		t.Fatal("read did not enter")
	}
	status, reply := requestAPI(t, transport, "GET", "/api/run", "", token, nil)
	if status != 429 || reply["run"] != nil {
		t.Fatal("parallel read admitted", status, reply)
	}
	select {
	case status = <-done:
		if status != 403 {
			t.Fatal("upstream timeout", status)
		}
	case <-time.After(4 * time.Second):
		t.Fatal("read deadline did not bound work")
	}
}
