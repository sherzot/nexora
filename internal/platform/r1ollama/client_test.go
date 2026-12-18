package r1ollama

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

type rewrite struct {
	base      string
	transport http.RoundTripper
}

func (r rewrite) RoundTrip(q *http.Request) (*http.Response, error) {
	u := *q.URL
	v := *q
	u.Scheme = "http"
	u.Host = strings.TrimPrefix(r.base, "http://")
	v.URL = &u
	return r.transport.RoundTrip(&v)
}
func fixture(t *testing.T, body string, cut bool) (*Client, *atomic.Int64) {
	t.Helper()
	calls := new(atomic.Int64)
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/api/tags" {
			json.NewEncoder(w).Encode(map[string]any{"models": []map[string]string{{"name": Model, "digest": ManifestDigest}}})
			return
		}
		calls.Add(1)
		if cut {
			c, _, _ := w.(http.Hijacker).Hijack()
			c.Close()
			return
		}
		w.Write([]byte(body))
	}))
	t.Cleanup(s.Close)
	c := New()
	c.http.Transport = rewrite{s.URL, c.http.Transport}
	return c, calls
}
func TestOnePOSTAndValidation(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		ok         bool
	}{{"valid", `{"model":"qwen2.5-coder:1.5b","response":"yes","done":true,"done_reason":"stop","prompt_eval_count":3,"eval_count":1}`, true}, {"missing", `{"model":"qwen2.5-coder:1.5b","response":"yes","done":true,"done_reason":"stop"}`, false}, {"truncated", `{"model":"qwen2.5-coder:1.5b","response":"yes","done":true,"done_reason":"length","prompt_eval_count":3,"eval_count":256}`, false}, {"oversized", strings.Repeat("x", 65537), false}} {
		t.Run(tc.name, func(t *testing.T) {
			c, n := fixture(t, tc.body, false)
			r, e := c.Generate(context.Background(), "hello")
			if (e == nil) != tc.ok || n.Load() != 1 || !r.Attempted {
				t.Fatalf("result %+v error %v calls %d", r, e, n.Load())
			}
			if !tc.ok && r.Text != "" {
				t.Fatal("invalid successful text")
			}
		})
	}
}
func TestLostResponseNeverReplays(t *testing.T) {
	c, n := fixture(t, "", true)
	r, e := c.Generate(context.Background(), "hello")
	if e == nil || n.Load() != 1 || r.Effect != "may_have_run" {
		t.Fatal(r, e, n.Load())
	}
}
func TestCanceledDoesNotSend(t *testing.T) {
	c, n := fixture(t, "", false)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	r, e := c.Generate(ctx, "hello")
	if e == nil || n.Load() != 0 || r.Attempted {
		t.Fatal(r, e, n.Load())
	}
}
func TestFixedTransport(t *testing.T) {
	c := New()
	tr := c.http.Transport.(*http.Transport)
	if tr.Proxy != nil || !tr.DisableKeepAlives || c.http.Timeout != 60*time.Second {
		t.Fatal("unsafe transport")
	}
	if c.http.CheckRedirect(nil, nil) == nil {
		t.Fatal("redirect allowed")
	}
}
func TestLiveR1Qualification(t *testing.T) {
	if os.Getenv("NEXORA_R1_LIVE_QUALIFY") != "1" {
		t.Skip("explicit qualification gate required")
	}
	root := os.Getenv("NEXORA_R1_QUALIFICATION_ROOT")
	if !filepath.IsAbs(root) {
		t.Fatal("absolute evidence root required")
	}
	source := os.Getenv("NEXORA_R1_SOURCE_ID")
	if len(source) != 64 || strings.Trim(source, "0123456789abcdef") != "" {
		t.Fatal("reviewed source tree SHA-256 required")
	}
	f, e := os.OpenFile(filepath.Join(root, "qualification.json"), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	cases := [][3]string{{"marker", "Reply with exactly: NEXORA_R1_READY", "NEXORA_R1_READY"}, {"copy", "Copy exactly this word, with no other text: orchard", "orchard"}, {"extract", "From red, blue, green, return only the second word.", "blue"}, {"label", "Classify the input as TEXT. Reply with exactly TEXT and no other characters. Input: hello", "TEXT"}, {"count", "Return only the number of items in this list: apple, pear, plum", "3"}}
	rows := []map[string]any{}
	pass := true
	for _, tc := range cases {
		r, e := New().Generate(context.Background(), tc[1])
		ok := e == nil && strings.TrimSpace(r.Text) == tc[2]
		pass = pass && ok
		errtext := ""
		if e != nil {
			errtext = e.Error()
		}
		rows = append(rows, map[string]any{"id": tc[0], "prompt": tc[1], "expected": tc[2], "result": r, "pass": ok, "error": errtext})
	}
	status := "FAIL"
	if pass {
		status = "PASS"
	}
	if e = json.NewEncoder(f).Encode(map[string]any{"status": status, "pass": pass, "model": Model, "digest": ManifestDigest, "source_tree_sha256": source, "synthetic_test_only": false, "cases": rows}); e != nil {
		t.Fatal(e)
	}
	if e = f.Sync(); e != nil {
		t.Fatal(e)
	}
	if !pass {
		t.Fatal("model qualification failed; activation blocked")
	}
}

func TestDuplicateProviderFieldsRejected(t *testing.T) {
	c, n := fixture(t, `{"model":"wrong","model":"qwen2.5-coder:1.5b","response":"yes","done":true,"done_reason":"stop","prompt_eval_count":3,"eval_count":1}`, false)
	r, e := c.Generate(context.Background(), "hello")
	if e == nil || r.Text != "" || n.Load() != 1 {
		t.Fatal(r, e, n.Load())
	}
}

func TestBoundedMetadataDepth(t *testing.T) {
	if validateJSON([]byte(strings.Repeat("[", 32)+"0"+strings.Repeat("]", 32))) == nil {
		t.Fatal("deep provider data accepted")
	}
}
