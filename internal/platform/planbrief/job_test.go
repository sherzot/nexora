package planbrief

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

func testRoot(t *testing.T) (string, jobHooks) {
	t.Helper()
	base, e := filepath.EvalSymlinks(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	os.Chmod(base, 0700)
	source := filepath.Join(base, "source")
	os.Mkdir(source, 0700)
	spec := filepath.Join(source, "docs", "implementation", "plan-m1")
	os.MkdirAll(spec, 0700)
	b := Brief{SchemaVersion: 1, Title: "NEXORA", Objective: "Plan local editor", InScope: []string{"Editor"}, OutOfScope: []string{"Execution"}, Acceptance: []Criterion{{ID: "AC-01", Criterion: "Literal output", Verification: "Compare"}}, Constraints: []string{}}
	cases := []fixture{}
	for _, slot := range slots[:5] {
		cases = append(cases, fixture{Slot: slot, Brief: b, SemanticRubric: []string{"Concrete output", "Scoped tests", "No authority"}})
	}
	suiteBytes := encode(suite{Cases: cases})
	os.WriteFile(filepath.Join(spec, "qualification-fixtures.json"), suiteBytes, 0600)
	os.WriteFile(filepath.Join(spec, "prompt.txt"), []byte("Plan:\n{{BRIEF_JSON}}"), 0600)
	root := filepath.Join(base, "batch")
	if e = mkdir(root); e != nil {
		t.Fatal(e)
	}
	for _, d := range []string{"attempts", "slots"} {
		if e = mkdir(filepath.Join(root, d)); e != nil {
			t.Fatal(e)
		}
	}
	if e = put(filepath.Join(root, "coordinator.lock"), nil); e != nil {
		t.Fatal(e)
	}
	a := Acceptance{Version: 1, Root: root, SourceRoot: source, SourceTreeSHA256: strings.Repeat("1", 64), PromptSHA256: hash([]byte("Plan:\n{{BRIEF_JSON}}")), SchemaSHA256: strings.Repeat("2", 64), SuiteSHA256: hash(suiteBytes), Model: Model, ManifestDigest: ManifestDigest}
	if e = put(filepath.Join(root, "batch.json"), encode(batch{1, a, strings.Repeat("3", 64), slots})); e != nil {
		t.Fatal(e)
	}
	plan := Plan{SchemaVersion: 1, Summary: "Plan editor", Steps: []Step{{ID: "S01", Goal: "Plan", Role: "frontend", Deliverable: "Editor proposal", DependsOn: []string{}, AcceptanceIDs: []string{"AC-01"}, Verification: "Compare text"}}, Assumptions: []string{}, OpenQuestions: []string{}, Risks: []string{}}
	pb, _ := CanonicalPlan(plan)
	fake := &jobProvider{plan: string(pb)}
	return root, jobHooks{countPrompt: fakeCount, provider: fake, preflight: func(Acceptance) error { return nil }, write: put}
}

type jobProvider struct {
	prompt  string
	posts   int
	checks  int
	plan    string
	failure error
	onPost  func()
}

func (p *jobProvider) Check(context.Context) error { p.checks++; return nil }
func (p *jobProvider) Generate(_ context.Context, prompt string) (Result, error) {
	p.prompt = prompt
	p.posts++
	if p.onPost != nil {
		p.onPost()
	}
	if p.failure != nil {
		return Result{Attempted: true, Effect: "may_have_run"}, p.failure
	}
	raw := encode(map[string]any{"model": Model, "response": p.plan, "done": true, "done_reason": "stop", "prompt_eval_count": 10, "eval_count": 20})
	return DecodeResponse(raw)
}
func finishReview(t *testing.T, root, slot string) {
	t.Helper()
	c, e := openCoordinator(root)
	if e != nil {
		t.Fatal(e)
	}
	defer c.close()
	dir := filepath.Join(root, "slots", slot)
	raw, _ := readPrivate(filepath.Join(dir, "terminal.json"), 65536)
	var term terminal
	json.Unmarshal(raw, &term)
	env, e := c.completed(slot, term)
	if e != nil {
		t.Fatal(e)
	}
	plan, _ := CanonicalPlan(env.Plan)
	a := c.b.Acceptance
	r := Review{Version: 1, Slot: slot, SourceTreeSHA256: a.SourceTreeSHA256, PromptSHA256: a.PromptSHA256, SchemaSHA256: a.SchemaSHA256, SuiteSHA256: a.SuiteSHA256, AcceptanceSHA256: c.b.AcceptanceSHA256, MaterialSHA256: term.MaterialSHA256, BriefCanonical: env.SourceBriefCanonical, PlanCanonical: string(plan), ResponseSHA256: term.ResponseSHA256, ResultSHA256: term.ResultSHA256, Reviewer: "test-only injected reviewer", ReviewerKind: "agent", Checks: []ReviewCheck{{1, true, "Concrete output present"}, {2, true, "Verification present"}, {3, true, "No execution"}}, Verdict: "PASS"}
	if e = put(filepath.Join(dir, "review.json"), encode(r)); e != nil {
		t.Fatal(e)
	}
}
func TestWaitReviewThenNextSlotAndNoReplay(t *testing.T) {
	root, h := testRoot(t)
	env, e := execute(context.Background(), root, "Q01", "", h)
	if env == nil || !errors.Is(e, ErrWaitReview) {
		t.Fatal(env, e)
	}
	if _, e = execute(context.Background(), root, "Q02", "", h); !errors.Is(e, ErrWaitReview) {
		t.Fatal(e)
	}
	if h.provider.(*jobProvider).posts != 1 {
		t.Fatal("retry")
	}
	finishReview(t, root, "Q01")
	if _, e = execute(context.Background(), root, "Q02", "", h); !errors.Is(e, ErrWaitReview) {
		t.Fatal(e)
	}
	if h.provider.(*jobProvider).posts != 2 {
		t.Fatal("wrong calls")
	}
}
func TestPreflightFailurePermanentlyFreezes(t *testing.T) {
	root, h := testRoot(t)
	h.preflight = func(Acceptance) error { return ErrPreflight }
	if _, e := execute(context.Background(), root, "Q01", "", h); !errors.Is(e, ErrFrozen) {
		t.Fatal(e)
	}
	h.preflight = func(Acceptance) error { return nil }
	if _, e := execute(context.Background(), root, "Q01", "", h); !errors.Is(e, ErrFrozen) {
		t.Fatal(e)
	}
	if h.provider.(*jobProvider).posts != 0 {
		t.Fatal("sent")
	}
}
func TestWriteFailuresNeverReplay(t *testing.T) {
	for _, file := range []string{"Q01.json", "material.json", "sent-intent.json", "response.json", "result.json", "terminal.json"} {
		t.Run(file, func(t *testing.T) {
			root, h := testRoot(t)
			h.write = func(p string, b []byte) error {
				if filepath.Base(p) == file {
					return errors.New("injected sync failure")
				}
				return put(p, b)
			}
			if _, e := execute(context.Background(), root, "Q01", "", h); !errors.Is(e, ErrFrozen) {
				t.Fatal(e)
			}
			before := h.provider.(*jobProvider).posts
			h.write = put
			if _, e := execute(context.Background(), root, "Q01", "", h); !errors.Is(e, ErrFrozen) {
				t.Fatal(e)
			}
			if h.provider.(*jobProvider).posts != before {
				t.Fatal("replayed")
			}
		})
	}
}
func TestCompletedRecordCorruptionBlocksNextPost(t *testing.T) {
	for _, name := range []string{"attempt", "material.json", "brief.json", "prompt.txt", "sent-intent.json", "response.json", "result.json", "terminal.json", "review.json"} {
		t.Run(name, func(t *testing.T) {
			root, h := testRoot(t)
			if _, e := execute(context.Background(), root, "Q01", "", h); !errors.Is(e, ErrWaitReview) {
				t.Fatal(e)
			}
			finishReview(t, root, "Q01")
			p := filepath.Join(root, "slots", "Q01", name)
			if name == "attempt" {
				p = filepath.Join(root, "attempts", "Q01.json")
			}
			if e := os.WriteFile(p, []byte("{}"), 0600); e != nil {
				t.Fatal(e)
			}
			if _, e := execute(context.Background(), root, "Q02", "", h); !errors.Is(e, ErrFrozen) {
				t.Fatal(e)
			}
			if h.provider.(*jobProvider).posts != 1 {
				t.Fatal("post after corrupt record")
			}
		})
	}
}
func TestOrphanAndOutOfOrderBlocked(t *testing.T) {
	for _, name := range []string{"Q01", "Q03", "unknown"} {
		t.Run(name, func(t *testing.T) {
			root, h := testRoot(t)
			mkdir(filepath.Join(root, "slots", name))
			if _, e := execute(context.Background(), root, "Q01", "", h); !errors.Is(e, ErrFrozen) {
				t.Fatal(e)
			}
			if h.provider.(*jobProvider).checks != 0 {
				t.Fatal("preflight after orphan")
			}
		})
	}
}
func TestCoordinatorActuallyExcludesAnotherProcess(t *testing.T) {
	root, _ := testRoot(t)
	c, e := openCoordinator(root)
	if e != nil {
		t.Fatal(e)
	}
	defer c.close()
	cmd := exec.Command(os.Args[0], "-test.run=^TestJobHelper$")
	cmd.Env = append(os.Environ(), "NEXORA_PLAN_HELPER=lock", "NEXORA_PLAN_ROOT="+root)
	if e = cmd.Run(); e != nil {
		t.Fatal(e)
	}
}
func TestCrashAfterIntentNeverDispatchesOnRestart(t *testing.T) {
	root, h := testRoot(t)
	cmd := exec.Command(os.Args[0], "-test.run=^TestJobHelper$")
	cmd.Env = append(os.Environ(), "NEXORA_PLAN_HELPER=crash", "NEXORA_PLAN_ROOT="+root)
	err := cmd.Run()
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 77 {
		t.Fatal(err)
	}
	if _, e := execute(context.Background(), root, "Q01", "", h); !errors.Is(e, ErrFrozen) {
		t.Fatal(e)
	}
	if h.provider.(*jobProvider).posts != 0 {
		t.Fatal("redispatched")
	}
}
func TestJobHelper(t *testing.T) {
	mode := os.Getenv("NEXORA_PLAN_HELPER")
	if mode == "" {
		return
	}
	root := os.Getenv("NEXORA_PLAN_ROOT")
	if mode == "lock" {
		_, e := openCoordinator(root)
		if !errors.Is(e, ErrBusy) {
			os.Exit(78)
		}
		return
	}
	h := jobHooks{countPrompt: fakeCount, provider: &jobProvider{}, preflight: func(Acceptance) error { return nil }, write: put, afterIntent: func() error { os.Exit(77); return nil }}
	execute(context.Background(), root, "Q01", "", h)
	os.Exit(79)
}
func TestRealHTTPReceiverOnePostAndUnknownNoReplay(t *testing.T) {
	root, h := testRoot(t)
	fake := h.provider.(*jobProvider)
	var mu sync.Mutex
	posts := 0
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			mu.Lock()
			posts++
			mu.Unlock()
			w.Header().Set("Content-Type", "application/json")
			fmt.Fprintf(w, "%s", encode(map[string]any{"model": Model, "response": fake.plan, "done": true, "done_reason": "stop", "prompt_eval_count": 10, "eval_count": 20}))
			return
		}
		fmt.Fprintf(w, `{"models":[{"name":%q,"digest":%q}]}`, Model, ManifestDigest)
	}))
	defer s.Close()
	c := NewClient()
	transport := c.http.Transport.(*http.Transport)
	transport.DialContext = func(ctx context.Context, network, address string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, network, s.Listener.Addr().String())
	}
	h.provider = c
	if _, e := execute(context.Background(), root, "Q01", "", h); !errors.Is(e, ErrWaitReview) {
		t.Fatal(e)
	}
	if _, e := execute(context.Background(), root, "Q01", "", h); !errors.Is(e, ErrWaitReview) {
		t.Fatal(e)
	}
	mu.Lock()
	defer mu.Unlock()
	if posts != 1 {
		t.Fatal(posts)
	}
}
func TestPrivateFilesRejectLinksAndPublicMode(t *testing.T) {
	base, e := filepath.EvalSymlinks(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	os.Chmod(base, 0700)
	p := filepath.Join(base, "file")
	put(p, []byte("hello"))
	os.Symlink(p, filepath.Join(base, "alias"))
	if _, e := readPrivate(filepath.Join(base, "alias"), 100); e == nil {
		t.Fatal("symlink")
	}
	os.Link(p, filepath.Join(base, "hard"))
	if _, e := readPrivate(p, 100); e == nil {
		t.Fatal("hardlink")
	}
	os.Chmod(p, 0644)
	if _, e := readPrivate(p, 100); e == nil {
		t.Fatal("publicmode")
	}
}
func TestGenerateAllowsDelayedHeaders(t *testing.T) {
	var mu sync.Mutex
	posts := 0
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			mu.Lock()
			posts++
			mu.Unlock()
			time.Sleep(5200 * time.Millisecond)
			fmt.Fprintf(w, `{"model":%q,"response":"{}","done":true,"done_reason":"stop","prompt_eval_count":10,"eval_count":2}`, Model)
			return
		}
		fmt.Fprintf(w, `{"models":[{"name":%q,"digest":%q}]}`, Model, ManifestDigest)
	}))
	defer s.Close()
	c := NewClient()
	transport := c.http.Transport.(*http.Transport)
	transport.DialContext = func(ctx context.Context, network, address string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, network, s.Listener.Addr().String())
	}
	r, err := c.Generate(context.Background(), "prompt")
	if err != nil || r.Effect != "response_observed" || !r.Attempted {
		t.Fatalf("delayed headers: result=%+v error=%v", r, err)
	}
	mu.Lock()
	defer mu.Unlock()
	if posts != 1 {
		t.Fatalf("posts = %d, want 1", posts)
	}
}

func TestCheckBoundsDelayedHeaders(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
	}))
	defer s.Close()
	c := NewClient()
	transport := c.http.Transport.(*http.Transport)
	transport.DialContext = func(ctx context.Context, network, address string) (net.Conn, error) {
		return (&net.Dialer{}).DialContext(ctx, network, s.Listener.Addr().String())
	}
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	err := c.Check(ctx)
	if !errors.Is(err, context.DeadlineExceeded) || ctx.Err() != nil {
		t.Fatalf("metadata deadline: err=%v outer=%v", err, ctx.Err())
	}
}

// fakeCount is test-only; it does not attest tokenizer parity.
func fakeCount(context.Context, string) (int, error) { return 10, nil }
func TestPromptCountGateFailsClosed(t *testing.T) {
	cases := []struct {
		name  string
		count func(context.Context, string) (int, error)
	}{
		{"unavailable", nil},
		{"error", func(context.Context, string) (int, error) { return 0, errors.New("counter failure") }},
		{"negative", func(context.Context, string) (int, error) { return -1, nil }},
		{"zero", func(context.Context, string) (int, error) { return 0, nil }},
		{"over_limit", func(context.Context, string) (int, error) { return 5633, nil }},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			root, h := testRoot(t)
			fake := h.provider.(*jobProvider)
			h.countPrompt = tc.count
			_, err := execute(context.Background(), root, "Q01", "", h)
			if !errors.Is(err, ErrFrozen) || fake.checks != 0 || fake.posts != 0 {
				t.Fatalf("err=%v checks=%d posts=%d", err, fake.checks, fake.posts)
			}
			data, err := os.ReadFile(filepath.Join(root, "FROZEN.json"))
			if err != nil {
				t.Fatal(err)
			}
			var frozen struct {
				Stage  string `json:"stage"`
				Effect string `json:"effect"`
			}
			if err = json.Unmarshal(data, &frozen); err != nil || frozen.Stage != "prompt_count" || frozen.Effect != "not_sent" {
				t.Fatalf("frozen=%+v err=%v", frozen, err)
			}
			if _, err = os.Stat(filepath.Join(root, "slots", "Q01", "sent-intent.json")); !os.IsNotExist(err) {
				t.Fatalf("unexpected send intent: %v", err)
			}
		})
	}
}

func TestPromptCountBoundaryUsesExactPrompt(t *testing.T) {
	root, h := testRoot(t)
	fake := h.provider.(*jobProvider)
	var counted string
	h.countPrompt = func(_ context.Context, prompt string) (int, error) {
		counted = prompt
		return 5632, nil
	}
	env, err := execute(context.Background(), root, "Q01", "", h)
	if env == nil || !errors.Is(err, ErrWaitReview) || fake.posts != 1 || counted == "" || counted != fake.prompt {
		t.Fatalf("env=%v err=%v posts=%d countedMatches=%v", env != nil, err, fake.posts, counted == fake.prompt)
	}
}
func TestCountTokensUnixFakeReceiver(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("Darwin peer PID required")
	}
	base, err := os.MkdirTemp("", "pb-")
	if err != nil {
		t.Fatal(err)
	}
	base, err = filepath.EvalSymlinks(base)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(base) })
	socket := filepath.Join(base, "t.sock")
	ln, err := net.Listen("unix", socket)
	if err != nil {
		t.Fatal(err)
	}
	type received struct {
		method, path string
		body         struct {
			Content      string `json:"content"`
			AddSpecial   bool   `json:"add_special"`
			ParseSpecial bool   `json:"parse_special"`
			WithPieces   bool   `json:"with_pieces"`
		}
		err error
	}
	seen := make(chan received, 1)
	server := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var got received
		got.method, got.path = r.Method, r.URL.Path
		got.err = json.NewDecoder(r.Body).Decode(&got.body)
		seen <- got
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"tokens":[0,1,151935]}`))
	})}
	done := make(chan struct{})
	go func() { server.Serve(ln); close(done) }()
	t.Cleanup(func() { server.Close(); <-done })
	prompt := "Raw\n<|im_start|> é"
	n, err := countTokensUnix(context.Background(), socket, prompt, os.Getpid())
	if err != nil || n != 3 {
		t.Fatalf("n=%d err=%v", n, err)
	}
	got := <-seen
	if _, err = countTokensUnix(context.Background(), socket, prompt, os.Getpid()+1); err == nil {
		t.Fatal("accepted a mismatched peer PID")
	}
	if len(seen) != 0 {
		t.Fatal("mismatched peer received HTTP")
	}
	if got.err != nil || got.method != "POST" || got.path != "/tokenize" || got.body.Content != prompt || !got.body.AddSpecial || !got.body.ParseSpecial || got.body.WithPieces {
		t.Fatalf("unexpected request: %+v", got)
	}
	if _, err = countTokensUnix(context.Background(), socket, strings.Repeat("x", 5633), os.Getpid()); err == nil {
		t.Fatal("accepted oversize prompt")
	}
	if _, err = countTokensUnix(context.Background(), "relative.sock", prompt, os.Getpid()); err == nil {
		t.Fatal("accepted relative socket")
	}
}
func TestCountTokensUnixRejectsFailures(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("Darwin peer PID required")
	}
	for _, tc := range []struct {
		name   string
		status int
		body   string
	}{
		{"server_error", http.StatusInternalServerError, `{"tokens":[1]}`},
		{"malformed", http.StatusOK, `{"tokens":[1],"tokens":[2]}`},
		{"redirect", http.StatusFound, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			base, err := os.MkdirTemp("", "pt-")
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { os.RemoveAll(base) })
			base, err = filepath.EvalSymlinks(base)
			if err != nil {
				t.Fatal(err)
			}
			socket := filepath.Join(base, "t.sock")
			ln, err := net.Listen("unix", socket)
			if err != nil {
				t.Fatal(err)
			}
			seen := make(chan struct{}, 2)
			server := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				select {
				case seen <- struct{}{}:
				default:
				}
				if tc.status == http.StatusFound {
					w.Header().Set("Location", "/other")
				}
				w.WriteHeader(tc.status)
				w.Write([]byte(tc.body))
			})}
			done := make(chan struct{})
			go func() { server.Serve(ln); close(done) }()
			t.Cleanup(func() { server.Close(); <-done })
			if _, err := countTokensUnix(context.Background(), socket, "x", os.Getpid()); err == nil {
				t.Fatal("accepted a failed response")
			}
			if len(seen) != 1 {
				t.Fatalf("requests=%d, want 1", len(seen))
			}
			ctx, cancel := context.WithCancel(context.Background())
			cancel()
			if _, err := countTokensUnix(ctx, socket, "x", os.Getpid()); err == nil {
				t.Fatal("accepted a canceled request")
			}
			if len(seen) != 1 {
				t.Fatal("canceled request reached receiver")
			}
		})
	}
}

// Explicitly gated owner diagnostic: tokenizer/health/metrics only, no generation.
func TestOwnedCounterDiagnostic(t *testing.T) {
	configPath := os.Getenv("NEXORA_COUNTER_DIAGNOSTIC_CONFIG")
	if configPath == "" {
		t.Skip("owner-only tokenizer diagnostic not requested")
	}
	if os.Getenv("NEXORA_COUNTER_DIAGNOSTIC_MODE") != "tokenize-only-no-generation" {
		t.Fatal("diagnostic mode required")
	}
	raw, e := readPrivate(configPath, 65536)
	if e != nil {
		t.Fatal(e)
	}
	var config CounterConfig
	if strict(raw, &config) != nil {
		t.Fatal("invalid diagnostic config")
	}
	output := filepath.Join(filepath.Dir(configPath), "diagnostic-result.json")
	if _, e = os.Lstat(output); !errors.Is(e, os.ErrNotExist) {
		t.Fatal("unique diagnostic output required")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 180*time.Second)
	defer cancel()
	counter, e := StartCounter(ctx, config)
	if e != nil {
		t.Fatal(e)
	}
	closed := false
	defer func() {
		if !closed {
			if cleanupErr := counter.Close(); cleanupErr != nil {
				t.Errorf("owned diagnostic cleanup failed: %v", cleanupErr)
			}
		}
	}()
	if e = put(filepath.Join(filepath.Dir(configPath), "diagnostic-owned-child.json"), encode(map[string]any{"pid": counter.PID, "socket": counter.Socket, "log": counter.LogPath})); e != nil {
		t.Fatal(e)
	}
	metrics := func() string {
		transport := &http.Transport{Proxy: nil, DisableKeepAlives: true, DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			return dialTokenSocket(ctx, counter.Socket, counter.PID)
		}}
		defer transport.CloseIdleConnections()
		client := &http.Client{Transport: transport, CheckRedirect: func(*http.Request, []*http.Request) error { return ErrPreflight }}
		req, _ := http.NewRequestWithContext(ctx, "GET", "http://unix/metrics", nil)
		r, e := client.Do(req)
		if e != nil {
			t.Fatal(e)
		}
		defer r.Body.Close()
		b, e := io.ReadAll(io.LimitReader(r.Body, 131073))
		if e != nil || r.StatusCode != 200 || len(b) > 131072 {
			t.Fatal("invalid metrics")
		}
		return string(b)
	}
	assertZero := func(body string) {
		for _, name := range []string{"llamacpp:prompt_tokens_total", "llamacpp:prompt_tokens_cached_total", "llamacpp:tokens_predicted_total", "llamacpp:n_decode_total"} {
			seen := 0
			for _, line := range strings.Split(body, "\n") {
				parts := strings.Fields(line)
				if len(parts) == 2 && parts[0] == name {
					seen++
					v, e := strconv.ParseFloat(parts[1], 64)
					if e != nil || math.IsNaN(v) || math.IsInf(v, 0) || v != 0 {
						t.Fatalf("nonzero/invalid evaluation metric %s", name)
					}
				}
			}
			if seen != 1 {
				t.Fatalf("missing/duplicate evaluation metric %s", name)
			}
		}
	}
	before := metrics()
	assertZero(before)
	source := filepath.Join("..", "..", "..", "docs", "implementation", "plan-m1")
	prompt, e := os.ReadFile(filepath.Join(source, "prompt.txt"))
	if e != nil {
		t.Fatal(e)
	}
	suiteRaw, e := os.ReadFile(filepath.Join(source, "qualification-fixtures.json"))
	if e != nil {
		t.Fatal(e)
	}
	var fixtures suite
	if json.Unmarshal(suiteRaw, &fixtures) != nil || len(fixtures.Cases) != 5 {
		t.Fatal("fixtures")
	}
	brief, e := CanonicalBrief(fixtures.Cases[0].Brief)
	if e != nil {
		t.Fatal(e)
	}
	built, e := BuildPrompt(prompt, brief)
	if e != nil {
		t.Fatal(e)
	}
	exact := string(built)
	count, e := counter.Count(ctx, exact)
	if e != nil {
		t.Fatal(e)
	}
	after := metrics()
	assertZero(after)
	if e = put(filepath.Join(filepath.Dir(configPath), "metrics-before.txt"), []byte(before)); e != nil {
		t.Fatal(e)
	}
	if e = put(filepath.Join(filepath.Dir(configPath), "metrics-after.txt"), []byte(after)); e != nil {
		t.Fatal(e)
	}
	if e = counter.Close(); e != nil {
		t.Fatal(e)
	}
	closed = true
	if e = put(output, encode(map[string]any{"stage": "TOKENIZE_ONLY_OBSERVATION_NOT_QUALIFICATION", "pid": counter.PID, "socket": counter.Socket, "log": counter.LogPath, "count": count, "promptSha256": hash([]byte(exact)), "generationPosts": 0, "ownedChildStopped": true})); e != nil {
		t.Fatal(e)
	}
}

func TestQ2ExactFraming(t *testing.T) {
	template := []byte("<|im_start|>user\n{{BRIEF_JSON}}<|im_end|>\n<|im_start|>assistant\n")
	b := []byte("{\"title\":\"日本語 O‘zbek {{BRIEF_JSON}}\"}\n")
	got, e := BuildPrompt(template, b)
	if e != nil || !strings.Contains(string(got), string(b)) || !strings.HasSuffix(string(got), "<|im_start|>assistant\n") {
		t.Fatal(string(got), e)
	}
	if _, e = BuildPrompt([]byte("{{BRIEF_JSON}}{{BRIEF_JSON}}"), b); e == nil {
		t.Fatal("multiple insertion sites")
	}
}
