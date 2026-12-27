package planbrief

import (
	"context"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

type fakeTransport struct {
	posts int
	body  string
}

func (f *fakeTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	body := `{"models":[{"name":"` + Model + `","digest":"` + ManifestDigest + `"}]}`
	if r.Method == "POST" {
		f.posts++
		if r.GetBody != nil {
			panic("replay enabled")
		}
		body = f.body
	}
	return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}, nil
}
func TestClientInvalidUsageNeverRetries(t *testing.T) {
	f := &fakeTransport{body: `{"model":"` + Model + `","response":"{}","done":true,"done_reason":"stop","prompt_eval_count":-1,"eval_count":1}`}
	c := NewClient()
	c.http.Transport = f
	r, e := c.Generate(context.Background(), "prompt")
	if e == nil || f.posts != 1 || r.Effect != "response_observed" || r.Text != "" {
		t.Fatal(r, e, f.posts)
	}
}
func TestClientCompleteResponse(t *testing.T) {
	f := &fakeTransport{body: `{"model":"` + Model + `","response":"{}","done":true,"done_reason":"stop","prompt_eval_count":10,"eval_count":2}`}
	c := NewClient()
	c.http.Transport = f
	r, e := c.Generate(context.Background(), "prompt")
	if e != nil || r.Text != "{}" || *r.InputTokens != 10 || f.posts != 1 {
		t.Fatal(r, e)
	}
}

func TestDecodeRetainedResponseRejectsNullContextItems(t *testing.T) {
	base := `{"model":"` + Model + `","response":"{}","done":true,"done_reason":"stop","prompt_eval_count":10,"eval_count":2`
	for _, contextValue := range []string{`[null]`, `[1,null]`, `[1.2]`, `[-1]`, `null`} {
		r, e := DecodeResponse([]byte(base + `,"context":` + contextValue + `}`))
		if e == nil || r.Text != "" {
			t.Fatalf("accepted %s", contextValue)
		}
	}
	r, e := DecodeResponse([]byte(base + `,"context":[0,1]}`))
	if e != nil || r.Text != "{}" || r.InputTokens == nil || *r.InputTokens != 10 {
		t.Fatal(r, e)
	}
}
func TestDecodeTokenCount(t *testing.T) {
	n, err := decodeTokenCount([]byte(`{"tokens":[0,151935]}`))
	if err != nil || n != 2 {
		t.Fatalf("n=%d err=%v", n, err)
	}
	bad := []string{
		`{}`, `{"tokens":null}`, `{"tokens":[]}`, `{"Tokens":[1]}`,
		`{"tokens":[1],"extra":0}`, `{"tokens":[1],"tokens":[2]}`,
		`{"tokens":[null]}`, `{"tokens":[-1]}`, `{"tokens":[1.0]}`,
		`{"tokens":[151936]}`, `{"tokens":["1"]}`, `{"tokens":[1]} {}`,
	}
	for _, raw := range bad {
		if n, err = decodeTokenCount([]byte(raw)); err == nil {
			t.Errorf("accepted %q as %d", raw, n)
		}
	}
	boundary := `{"tokens":[` + strings.Repeat("0,", 5631) + `0]}`
	if n, err = decodeTokenCount([]byte(boundary)); err != nil || n != 5632 {
		t.Fatalf("boundary n=%d err=%v", n, err)
	}
	over := `{"tokens":[` + strings.Repeat("0,", 5632) + `0]}`
	if _, err = decodeTokenCount([]byte(over)); err == nil {
		t.Fatal("accepted over-limit count")
	}
	if _, err = decodeTokenCount([]byte(strings.Repeat(" ", 131073))); err == nil {
		t.Fatal("accepted oversized response")
	}
}

func TestCounterFixedArgumentsAndCleanEnvironment(t *testing.T) {
	t.Setenv("LLAMA_ARG_MODEL", "foreign")
	t.Setenv("GGML_BACKEND_PATH", "foreign")
	t.Setenv("DYLD_INSERT_LIBRARIES", "foreign")
	for _, item := range counterEnvironment() {
		if strings.HasPrefix(item, "LLAMA_") || strings.HasPrefix(item, "GGML_") || strings.HasPrefix(item, "DYLD_") {
			t.Fatal("ambient runtime override", item)
		}
	}
	args := strings.Join(counterArguments("/fixed/model", "/private/fixed.sock"), " ")
	for _, required := range []string{"--no-warmup", "--fit off", "--device none", "--n-gpu-layers 0", "--no-kv-offload", "--no-op-offload", "--flash-attn off", "--no-mmproj", "--spec-type none", "--threads 1", "--threads-batch 1"} {
		if !strings.Contains(args, required) {
			t.Fatal("missing fixed flag", required)
		}
	}
}
func TestCounterFailsBeforeSpawnWithoutEvidence(t *testing.T) {
	if _, e := StartCounter(context.Background(), CounterConfig{}); e == nil {
		t.Fatal("unprovisioned helper started")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, e := StartCounter(ctx, CounterConfig{}); e != context.Canceled {
		t.Fatal(e)
	}
}

func TestCounterClosesOnlyOwnedSyntheticChild(t *testing.T) {
	logPath := filepath.Join(t.TempDir(), "child.log")
	log, e := os.OpenFile(logPath, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		t.Fatal(e)
	}
	cmd := exec.Command("/bin/sleep", "30")
	if e = cmd.Start(); e != nil {
		t.Fatal(e)
	}
	counter := &TokenCounter{PID: cmd.Process.Pid, cmd: cmd, log: log, done: make(chan struct{})}
	go func() { counter.waitErr = cmd.Wait(); close(counter.done) }()
	if e = counter.Close(); e != nil {
		t.Fatal(e)
	}
	if _, e = os.Stat(logPath); e != nil {
		t.Fatal("evidence log removed", e)
	}
	if _, e = counter.Count(context.Background(), "prompt"); e == nil {
		t.Fatal("closed counter accepted work")
	}
	if e = counter.Close(); e != nil {
		t.Fatal("idempotent close", e)
	}
}
func TestCounterUnexpectedExitBlocksCompletion(t *testing.T) {
	log, e := os.OpenFile(filepath.Join(t.TempDir(), "child.log"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		t.Fatal(e)
	}
	cmd := exec.Command("/usr/bin/true")
	if e = cmd.Run(); e != nil {
		t.Fatal(e)
	}
	done := make(chan struct{})
	close(done)
	counter := &TokenCounter{PID: cmd.Process.Pid, cmd: cmd, log: log, done: done}
	if e = counter.Close(); e == nil {
		t.Fatal("unexpected helper exit acknowledged")
	}
}

func TestQ2CachedCountIsOptionalStrictAndBounded(t *testing.T) {
	base := `{"model":"` + Model + `","response":"{}","done":true,"done_reason":"stop","prompt_eval_count":10,"eval_count":2`
	for _, v := range []string{"0", "6144"} {
		if _, e := DecodeResponse([]byte(base + `,"prompt_eval_cached_count":` + v + `}`)); e != nil {
			t.Fatal(v, e)
		}
	}
	for _, v := range []string{"null", "-1", "6145", "1.5", "\"0\""} {
		if _, e := DecodeResponse([]byte(base + `,"prompt_eval_cached_count":` + v + `}`)); e == nil {
			t.Fatal("accepted", v)
		}
	}
}
