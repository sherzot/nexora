package r1pilot

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"github.com/sherzot/nexora/internal/inference"
	"github.com/sherzot/nexora/internal/platform/r1ollama"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// No reset/recreate/cleanup: this harness consumes a previously unused R1 fixture
// in the existing test DB. The provider is explicitly injected, not a real model.
func r1Observe(t *testing.T, sql string) string {
	t.Helper()
	c := exec.Command("docker", "exec", "-i", "--user", "999:999", "nexora-postgres-r0-pilot-1", "psql", "-X", "-h", "/tmp", "-U", "postgres", "-d", "nexora_r0_pilot_test", "-v", "ON_ERROR_STOP=1", "-At")
	c.Stdin = strings.NewReader(sql)
	b, e := c.CombinedOutput()
	if e != nil {
		t.Fatalf("test-only observer failed: %v %s", e, b)
	}
	return strings.TrimSpace(string(b))
}

type countedModel struct{ calls atomic.Int64 }

func (m *countedModel) Generate(context.Context, string) (r1ollama.Result, error) {
	m.calls.Add(1)
	a, b := int64(12), int64(5)
	return r1ollama.Result{Text: "NEXORA_R1_READY", Model: r1ollama.Model, InputTokens: &a, OutputTokens: &b, Effect: "response_observed", Attempted: true}, nil
}

type cutCommit struct {
	net.Conn
	mu               sync.Mutex
	commit, observed bool
}

func (c *cutCommit) Write(b []byte) (int, error) {
	c.mu.Lock()
	if len(b) > 5 && b[0] == 'Q' && bytes.Contains(b, []byte("COMMIT")) {
		c.commit = true
	}
	c.mu.Unlock()
	return c.Conn.Write(b)
}
func (c *cutCommit) Read(b []byte) (int, error) {
	n, e := c.Conn.Read(b)
	c.mu.Lock()
	cut := c.commit && bytes.Contains(b[:n], []byte("COMMIT\x00"))
	if cut {
		c.observed = true
	}
	c.mu.Unlock()
	if cut {
		c.Conn.Close()
		return 0, io.EOF
	}
	return n, e
}
func TestLiveR1Boundaries(t *testing.T) {
	root := os.Getenv("NEXORA_R1_LIVE_ROOT")
	if root == "" {
		t.Skip("explicit fresh R1 test root required")
	}
	if !filepath.IsAbs(root) {
		t.Fatal("absolute reviewed root required")
	}
	ctx := context.Background()
	s, e := LoadSettings(filepath.Join(root, "test.json"))
	if e != nil {
		t.Fatal(e)
	}
	s.test = true
	admin, e := LoadAdminSettings(filepath.Join(root, "admin-test.json"))
	if e != nil {
		t.Fatal(e)
	}
	admin.test = true
	if s.Database != "nexora_r0_pilot_test" || admin.Database != s.Database || s.StateRoot != admin.StateRoot {
		t.Fatal("exact isolated test settings required")
	}
	if r1Observe(t, "SELECT count(*) FROM r1_runtime.requests;") != "0" {
		t.Fatal("R1 fixture already consumed; preserve it")
	}
	// Bootstrap supplies immutable configuration/binding and initially disabled grant.
	var identity struct {
		Parent string `json:"parent_run"`
		Config string `json:"execution_config"`
	}
	b, e := os.ReadFile(filepath.Join(root, "test-parent.json"))
	if e != nil || json.Unmarshal(b, &identity) != nil || identity.Parent == "" || identity.Config == "" {
		t.Fatal("reviewed test-parent.json required")
	}
	a := Account{UID: s.UID, GID: s.GID}
	base := accountArgs(a)
	_, e = transact(ctx, s, `SELECT r1_runtime.issue($1::bigint,$2::bigint,$3,$4::bytea,$5,$6,$7,$8::bytea,$9::bytea,$10::bytea,$11::bytea)::text`, append(base, bytesArg(strings.TrimPrefix(identity.Parent, "run_")), []byte(identity.Config), []byte("marker"), []byte("Reply with exactly: NEXORA_R1_READY"), bytesArg(strings.Repeat("1", 64)), bytesArg(strings.Repeat("2", 32)), bytesArg(strings.Repeat("3", 64)), bytesArg(strings.Repeat("4", 64))))
	if !errors.Is(e, inference.ErrDenied) {
		t.Fatal("disabled/R0-only grant did not deny", e)
	}
	r1Observe(t, "BEGIN;UPDATE r1_security.policies SET revision=revision+1,can_execute=true,can_read=true,can_cancel=true,can_admin=true,approval_required=false,independent_required=false;UPDATE r1_security.bindings SET revision=revision+1,enabled=true;UPDATE r1_definition.admission SET revision=revision+1,enabled=true;COMMIT;")
	if e = InitializeAdmin(ctx, admin); e != nil {
		t.Fatal("fresh admin initialization", e)
	}
	runR1OneShot(t, root, s, admin, identity.Parent, identity.Config)
}

// Explicitly continue the retained zero-request fixture after the deferred guard
// aborted session initialization. No policy/DB/state reset is performed.
func TestLiveR1Continuation(t *testing.T) {
	root := os.Getenv("NEXORA_R1_LIVE_ROOT")
	if root == "" || os.Getenv("NEXORA_R1_CONTINUE") != "1" {
		t.Skip("explicit retained R1 continuation required")
	}
	s, e := LoadSettings(filepath.Join(root, "test.json"))
	if e != nil {
		t.Fatal(e)
	}
	admin, e := LoadAdminSettings(filepath.Join(root, "admin-test.json"))
	if e != nil {
		t.Fatal(e)
	}
	if s.Database != "nexora_r0_pilot_test" || admin.Database != s.Database || r1Observe(t, "SELECT count(*) FROM r1_runtime.requests;") != "0" {
		t.Fatal("retained zero-request test fixture required")
	}
	journal, e := os.ReadFile(filepath.Join(s.StateRoot, "journal"))
	if e != nil || len(journal) == 0 {
		t.Fatal("prior failed fixture required")
	}
	var identity struct {
		Parent string `json:"parent_run"`
		Config string `json:"execution_config"`
	}
	b, e := os.ReadFile(filepath.Join(root, "test-parent.json"))
	if e != nil || json.Unmarshal(b, &identity) != nil {
		t.Fatal("retained identity required")
	}
	runR1OneShot(t, root, s, admin, identity.Parent, identity.Config)
}
func runR1OneShot(t *testing.T, root string, s, admin Settings, parent, config string) {
	t.Helper()
	ctx := context.Background()
	a := Account{UID: s.UID, GID: s.GID}
	p, e := NewPilot(s)
	if e != nil {
		t.Fatal(e)
	}
	defer p.Close()
	m := &countedModel{}
	p.provider = m
	req := Request{Version: 1, Operation: "issue", ParentRun: parent, ExecutionConfig: config, FixtureID: "marker", Prompt: "Reply with exactly: NEXORA_R1_READY"}
	if _, e = p.Handle(ctx, a, req); e == nil {
		t.Fatal("startup automatically opened")
	}
	if _, e = OpenAdmin(ctx, admin, p.Generation()); e != nil {
		t.Fatal(e)
	}
	if _, e = OpenAdmin(ctx, admin, p.Generation()); e == nil {
		t.Fatal("replayed generation opened")
	}
	conn, e := connect(ctx, s)
	if e != nil {
		t.Fatal(e)
	}
	for _, sql := range []string{"SELECT * FROM r1_runtime.requests", "UPDATE r1_runtime.gate SET frozen=false"} {
		if _, e = conn.Exec(ctx, sql).ReadAll(); e == nil {
			t.Fatal("restricted login obtained direct table access")
		}
	}
	closeConnection(conn)
	issued, e := p.Handle(ctx, a, req)
	if e != nil {
		t.Fatal(e)
	}
	req.Operation = "execute"
	req.Token = issued.Token
	var wg sync.WaitGroup
	results := make([]inference.Result, 2)
	errs := make([]error, 2)
	for i := range results {
		wg.Add(1)
		go func(i int) { defer wg.Done(); results[i], errs[i] = p.Handle(ctx, a, req) }(i)
	}
	wg.Wait()
	if errs[0] != nil || errs[1] != nil || m.calls.Load() != 1 {
		t.Fatal("one-shot arbitration", errs, m.calls.Load())
	}
	lookup := Request{Version: 1, Operation: "lookup", Token: issued.Token}
	r, e := p.Handle(ctx, a, lookup)
	if e != nil || r.State != "Finished" || r.Outcome != "Succeeded" || r.Text != "NEXORA_R1_READY" {
		t.Fatal(r, e)
	}
	changed := req
	changed.FixtureID = "copy"
	changed.Prompt = "Copy exactly this word, with no other text: orchard"
	if _, e = p.Handle(ctx, a, changed); !errors.Is(e, inference.ErrConflict) {
		t.Fatal("changed material did not conflict", e)
	}
	// Cut a real read-transaction COMMIT reply; this proves Unknown transport
	// semantics, not the stronger claim-COMMIT fault scenario (reported NOT RUN).
	lost := s
	var cut *cutCommit
	lost.wrap = func(c net.Conn) net.Conn { cut = &cutCommit{Conn: c}; return cut }
	_, e = transact(ctx, lost, `SELECT r1_runtime.lookup($1::bigint,$2::bigint,$3,$4::bytea)::text`, append(accountArgs(a), bytesArg(issued.Token)))
	if !errors.Is(e, inference.ErrUnknown) || cut == nil || !cut.observed {
		t.Fatal("lost COMMIT reply not Unknown", e)
	}
	if _, e = p.Handle(ctx, a, Request{Version: 1, Operation: "cancel", Token: issued.Token}); e != nil {
		t.Fatal("late stop", e)
	}
	r, e = p.Handle(ctx, a, lookup)
	if e != nil || r.Outcome != "Succeeded" || m.calls.Load() != 1 {
		t.Fatal("late stop rewrote success", r, e)
	}
	summary := map[string]any{"status": "PARTIAL_BOUNDARY_PASS", "actual_database": true, "provider": "injected counted model; no real inference", "one_dispatch": true, "disabled_grant_denied": true, "restricted_tables_denied": true, "same_token_concurrency": true, "conflict": true, "lost_read_commit_ack_unknown": true, "late_stop_preserved_success": true, "not_run": []string{"claim-COMMIT loss", "process crash", "actual kernel peer in this test", "revocation SQL barrier", "midflight cancellation", "capacity overflow", "mandatory event rollback", "restore gap", "current READ revoke"}}
	body, _ := json.MarshalIndent(summary, "", "  ")
	if e = exclusive(filepath.Join(root, "boundary-results.json"), body); e != nil {
		t.Fatal(e)
	}
}

// A fresh association on the second authentic retained R0 parent. The first R1
// association and all failures remain intact; no fixture is reset or deleted.
func TestLiveR1RevocationAndEvidence(t *testing.T) {
	root := os.Getenv("NEXORA_R1_LIVE_ROOT")
	if root == "" || os.Getenv("NEXORA_R1_ADDITIONAL") != "1" {
		t.Skip("explicit additional R1 boundary approval required")
	}
	if _, e := os.Stat(filepath.Join(root, "boundary-results.json")); e != nil {
		t.Fatal("prior successful continuation evidence required")
	}
	s, e := LoadSettings(filepath.Join(root, "test.json"))
	if e != nil {
		t.Fatal(e)
	}
	admin, e := LoadAdminSettings(filepath.Join(root, "admin-test.json"))
	if e != nil {
		t.Fatal(e)
	}
	ctx := context.Background()
	a := Account{s.UID, s.GID}
	if r1Observe(t, "SELECT count(*) FROM r1_runtime.requests;") != "1" {
		t.Fatal("exact one retained R1 association required")
	}
	// Parent comes from existing accepted R0 records; only R1 binding rows are added.
	parent := r1Observe(t, `SELECT encode(ru.run_id,'hex') FROM r0_runtime.runs ru WHERE NOT EXISTS(SELECT 1 FROM r1_runtime.requests q WHERE q.parent_run=ru.run_id) ORDER BY ru.run_id LIMIT 1;`)
	if len(parent) != 32 {
		t.Fatal("second authentic parent absent")
	}
	projection := r1Observe(t, `SELECT encode(projection,'hex') FROM r0_runtime.runs WHERE run_id=decode('`+parent+`','hex');`)
	r1Observe(t, `BEGIN;SET LOCAL ROLE nexora_r1m_security_owner;INSERT INTO r1_security.bindings SELECT b.operator_id,b.workload,b.tenant_id,b.project_id,decode('`+parent+`','hex'),b.execution_config,decode('`+projection+`','hex'),1,false FROM r1_security.bindings b LIMIT 1;COMMIT;`)
	// The fixture administrator, not the runtime login, enables the exact new binding.
	r1Observe(t, `BEGIN;UPDATE r1_security.bindings SET revision=revision+1,enabled=true WHERE parent_run=decode('`+parent+`','hex');COMMIT;`)
	p, e := NewPilot(s)
	if e != nil {
		t.Fatal(e)
	}
	defer func() {
		if p != nil {
			p.Close()
		}
	}()
	token := r1Observe(t, "SELECT encode(token,'hex') FROM r1_runtime.requests LIMIT 1;")
	policy := func(execute, read bool) error {
		rev := r1Observe(t, "SELECT revision FROM r1_security.policies;")
		args := append(accountArgs(a), []byte(rev), []byte(strconv.FormatBool(execute)), []byte(strconv.FormatBool(read)))
		_, e := transact(ctx, admin, `SELECT r1_security.set_policy($1::bigint,$2::bigint,$3,$4::bigint,$5::boolean,$6::boolean,true,true,false,false)::text`, args)
		return e
	}
	if e = policy(true, false); e != nil {
		t.Fatal(e)
	}
	if _, e = p.Handle(ctx, a, Request{Version: 1, Operation: "lookup", Token: token}); !errors.Is(e, inference.ErrDenied) {
		t.Fatal("READ revoke disclosed result", e)
	}
	if e = policy(true, true); e != nil {
		t.Fatal(e)
	}
	p.Close()
	p, e = NewPilot(s)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = OpenAdmin(ctx, admin, p.Generation()); e != nil {
		t.Fatal(e)
	}
	req := Request{Version: 1, Operation: "issue", ParentRun: "run_" + parent, ExecutionConfig: "r1-local-text/1", FixtureID: "copy", Prompt: "Copy exactly this word, with no other text: orchard"}
	issued, e := p.Handle(ctx, a, req)
	if e != nil {
		t.Fatal(e)
	}
	// Injected trigger applies only to an explicit transaction-local test setting;
	// no production condition or trigger is relaxed and the trigger is retained.
	r1Observe(t, `BEGIN;SET LOCAL ROLE nexora_r1m_runtime_owner;CREATE FUNCTION r1_runtime.r1_test_evidence_fault() RETURNS trigger LANGUAGE plpgsql SET search_path=pg_catalog AS $$BEGIN RAISE EXCEPTION 'R1 injected mandatory event failure';END$$;REVOKE ALL ON FUNCTION r1_runtime.r1_test_evidence_fault() FROM PUBLIC;CREATE TRIGGER r1_test_evidence_fault BEFORE INSERT ON r1_runtime.events FOR EACH ROW WHEN(NEW.kind='queued' AND current_setting('nexora.r1_evidence_fault',true)='on') EXECUTE FUNCTION r1_runtime.r1_test_evidence_fault();COMMIT;`)
	c, e := connect(ctx, s)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = c.Exec(ctx, "BEGIN;SET LOCAL nexora.r1_evidence_fault='on'").ReadAll(); e != nil {
		t.Fatal(e)
	}
	stateArgs := append(accountArgs(a), bytesArg(issued.Token), bytesArg(p.j.store), bytesArg(p.Generation()))
	_, e = readJSON(ctx, c, `SELECT r1_runtime.admit($1::bigint,$2::bigint,$3,$4::bytea,$5::bytea,$6::bytea)::text`, stateArgs)
	if e == nil {
		t.Fatal("mandatory event failure accepted")
	}
	if _, e = c.Exec(ctx, "ROLLBACK").ReadAll(); e != nil {
		t.Fatal(e)
	}
	if r1Observe(t, `SELECT lifecycle||':'||event_count FROM r1_runtime.requests WHERE token=decode('`+issued.Token+`','hex');`) != "Created:1" {
		t.Fatal("event failure changed durable request")
	}
	// Hold a real current-policy SHARE lock in uncommitted admission. Observe the
	// concurrent owner revocation waiting, roll admission back, then prove denial.
	if _, e = c.Exec(ctx, "BEGIN").ReadAll(); e != nil {
		t.Fatal(e)
	}
	if _, e = readJSON(ctx, c, `SELECT r1_runtime.admit($1::bigint,$2::bigint,$3,$4::bytea,$5::bytea,$6::bytea)::text`, stateArgs); e != nil {
		t.Fatal(e)
	}
	revoked := make(chan error, 1)
	go func() { revoked <- policy(false, true) }()
	locked := false
	until := time.Now().Add(3 * time.Second)
	for time.Now().Before(until) {
		if r1Observe(t, `SELECT count(*) FROM pg_stat_activity WHERE datname='nexora_r0_pilot_test' AND wait_event_type='Lock' AND query LIKE '%r1_security.set_policy%';`) != "0" {
			locked = true
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if !locked {
		t.Fatal("actual revocation lock wait not observed")
	}
	if _, e = c.Exec(ctx, "ROLLBACK").ReadAll(); e != nil {
		t.Fatal(e)
	}
	closeConnection(c)
	if e = <-revoked; e != nil {
		t.Fatal(e)
	}
	req.Operation = "execute"
	req.Token = issued.Token
	m := &blockingModel{entered: make(chan struct{})}
	p.provider = m
	if _, e = p.Handle(ctx, a, req); !errors.Is(e, inference.ErrDenied) || m.calls.Load() != 0 {
		t.Fatal("committed revocation did not prevent dispatch", e, m.calls.Load())
	}
	if e = policy(true, true); e != nil {
		t.Fatal(e)
	}
	p.Close()
	p, e = NewPilot(s)
	if e != nil {
		t.Fatal(e)
	}
	p.provider = m
	if _, e = OpenAdmin(ctx, admin, p.Generation()); e != nil {
		t.Fatal(e)
	}
	done := make(chan error, 1)
	go func() { _, e := p.Handle(ctx, a, req); done <- e }()
	select {
	case <-m.entered:
	case <-time.After(5 * time.Second):
		t.Fatal("claimed model invocation not reached")
	}
	if e = policy(false, true); e != nil {
		t.Fatal(e)
	}
	select {
	case e = <-done:
		if e != nil {
			t.Fatal(e)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("current execute revoke did not cancel provider wait")
	}
	got, e := p.Handle(ctx, a, Request{Version: 1, Operation: "lookup", Token: issued.Token})
	if e != nil || got.Outcome != "Cancelled" || got.Effect != "may_have_run" || m.calls.Load() != 1 {
		t.Fatal(got, e, m.calls.Load())
	}
	if r1Observe(t, `SELECT frozen FROM r1_runtime.gate;`) != "t" {
		t.Fatal("unknown provider effect did not retain closed gate")
	}
	peer, e := localAdminAccount(admin)
	if e != nil || peer != a {
		t.Fatal("actual admin kernel peer", e)
	}
	b, _ := json.MarshalIndent(map[string]any{"status": "PASS", "actual_postgresql": true, "actual_admin_kernel_peer": true, "model": "injected cancellable model, not real Ollama", "read_revocation_denies": true, "mandatory_evidence_rollback": true, "actual_policy_lock_wait": true, "revocation_before_claim_denies": true, "revocation_after_claim_cancels_local_wait": true, "stop_cause": "revocation", "unknown_effect_keeps_gate_frozen": true, "historical_data_reset": false}, "", "  ")
	if e = exclusive(filepath.Join(root, "additional-boundary-results.json"), b); e != nil {
		t.Fatal(e)
	}
}

type blockingModel struct {
	calls   atomic.Int64
	entered chan struct{}
}

func (m *blockingModel) Generate(ctx context.Context, _ string) (r1ollama.Result, error) {
	m.calls.Add(1)
	close(m.entered)
	<-ctx.Done()
	return r1ollama.Result{Attempted: true, Effect: "may_have_run"}, ctx.Err()
}
