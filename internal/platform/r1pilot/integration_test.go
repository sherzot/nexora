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
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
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

// Isolated fixtures below are exact NEW databases in the SAME retained container.
// A recorded Go overlay changes only fixed test-database selectors; production
// sources and all historical fixture state remain unchanged.
type isolatedManifest struct {
	Case        string `json:"case"`
	Database    string `json:"database"`
	ParentCount int    `json:"parent_count"`
}
type isolatedParent struct {
	Parent string `json:"parent_run"`
	Config string `json:"execution_config"`
}

func isolatedFixture(t *testing.T) (string, isolatedManifest, Settings, Settings, []isolatedParent) {
	t.Helper()
	root := os.Getenv("NEXORA_R1_CASE_ROOT")
	if root == "" {
		t.Skip("explicit new isolated fixture required")
	}
	var manifest isolatedManifest
	body, e := os.ReadFile(filepath.Join(root, "manifest.json"))
	if e != nil || json.Unmarshal(body, &manifest) != nil {
		t.Fatal("manifest", e)
	}
	allowed := map[string]string{"protocol": "nexora_r1_m1_protocol_20261218", "checks": "nexora_r1_m1_checks_20261218", "lostack": "nexora_r1_m1_lostack_20261218", "presend": "nexora_r1_m1_presend_20261218", "postsend": "nexora_r1_m1_postsend_20261218", "cancel": "nexora_r1_m1_cancel_20261218", "restore": "nexora_r1_m1_restore_20261218"}
	if allowed[manifest.Case] != manifest.Database || !filepath.IsAbs(root) {
		t.Fatal("exact approved isolated database required")
	}
	s, e := LoadSettings(filepath.Join(root, "test.json"))
	if e != nil {
		t.Fatal(e)
	}
	admin, e := LoadAdminSettings(filepath.Join(root, "admin-test.json"))
	if e != nil {
		t.Fatal(e)
	}
	if s.Database != manifest.Database || admin.Database != manifest.Database || !s.test || !admin.test || s.StateRoot != admin.StateRoot {
		t.Fatal("target-only overlay/settings mismatch")
	}
	var parents []isolatedParent
	body, e = os.ReadFile(filepath.Join(root, "parents.json"))
	if e != nil || json.Unmarshal(body, &parents) != nil || len(parents) != manifest.ParentCount {
		t.Fatal("authentic factory parents required", e)
	}
	return root, manifest, s, admin, parents
}
func isolatedObserve(t *testing.T, db, statement string) string {
	t.Helper()
	if !strings.HasPrefix(db, "nexora_r1_m1_") || !strings.HasSuffix(db, "_20261218") {
		t.Fatal("isolated target rejected")
	}
	c := exec.Command("docker", "exec", "-i", "--user", "999:999", "nexora-postgres-r0-pilot-1", "psql", "-X", "-h", "/tmp", "-U", "postgres", "-d", db, "-v", "ON_ERROR_STOP=1", "-At")
	c.Stdin = strings.NewReader(statement)
	body, e := c.CombinedOutput()
	if e != nil {
		t.Fatal("isolated observer", e, string(body))
	}
	return strings.TrimSpace(string(body))
}
func isolatedOpen(t *testing.T, s, admin Settings) *Pilot {
	t.Helper()
	if os.Getenv("NEXORA_R1_RESUME_EMPTY_CUSTODY") != "1" {
		if e := InitializeAdmin(context.Background(), admin); e != nil {
			t.Fatal(e)
		}
	}
	p, e := NewPilot(s)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = OpenAdmin(context.Background(), admin, p.Generation()); e != nil {
		p.Close()
		t.Fatal(e)
	}
	return p
}
func isolatedIssue(t *testing.T, p *Pilot, s Settings, parent isolatedParent) Request {
	t.Helper()
	r := Request{Version: 1, Operation: "issue", ParentRun: parent.Parent, ExecutionConfig: parent.Config, FixtureID: "marker", Prompt: "Reply with exactly: NEXORA_R1_READY"}
	got, e := p.Handle(context.Background(), Account{s.UID, s.GID}, r)
	if e != nil {
		t.Fatal(e)
	}
	r.Operation = "execute"
	r.Token = got.Token
	return r
}
func TestLiveR1IsolatedChecks(t *testing.T) {
	root, m, s, admin, parents := isolatedFixture(t)
	if m.Case != "checks" {
		t.Skip("checks fixture only")
	}
	if isolatedObserve(t, m.Database, "SELECT count(*) FROM r1_runtime.requests;") != "0" {
		t.Fatal("consumed fixture preserved")
	}
	p := isolatedOpen(t, s, admin)
	defer p.Close()
	a := Account{s.UID, s.GID}
	model := &countedModel{}
	p.provider = model
	// Actual SQL current-source denials use transaction-local mutations only.
	if _, e := p.Handle(context.Background(), Account{s.UID + 1, s.GID}, Request{Version: 1, Operation: "issue", ParentRun: parents[0].Parent, ExecutionConfig: parents[0].Config, FixtureID: "marker", Prompt: "Reply with exactly: NEXORA_R1_READY"}); !errors.Is(e, inference.ErrDenied) {
		t.Fatal("foreign account", e)
	}
	preview := "PERFORM r1_runtime.preview(501,20,'project_r0_pilot_01',decode('" + strings.TrimPrefix(parents[0].Parent, "run_") + "','hex'),'r1-local-text/1','marker','Reply with exactly: NEXORA_R1_READY',decode('" + p.Generation() + "','hex'));"
	for name, mutation := range map[string]string{
		"r0-only":    "UPDATE r1_security.policies SET revision=revision+1,can_execute=false;",
		"binding":    "UPDATE r1_security.bindings SET revision=revision+1,enabled=false;",
		"instance":   "UPDATE r0_definition.instances SET revision=revision+1,enabled=false;",
		"assignment": "UPDATE r0_assignment.assignments SET revision=revision+1,enabled=false;",
		"definition": "UPDATE r1_definition.admission SET revision=revision+1,enabled=false;",
		"approval":   "UPDATE r1_security.policies SET revision=revision+1,approval_required=true;",
	} {
		statement := "BEGIN;" + mutation + "SET LOCAL ROLE nexora_r1m_test;DO $$BEGIN BEGIN " + preview + " RAISE EXCEPTION 'denial unexpectedly allowed';EXCEPTION WHEN SQLSTATE 'P0001' THEN IF SQLERRM<>'DENIED' THEN RAISE;END IF;END;END$$;ROLLBACK;"
		if !strings.Contains(isolatedObserve(t, m.Database, statement), "ROLLBACK") {
			t.Fatal("denial transaction", name)
		}
	}
	args := append(accountArgs(a), bytesArg(strings.TrimPrefix(parents[0].Parent, "run_")), []byte(parents[0].Config), []byte("marker"), []byte("Reply with exactly: NEXORA_R1_READY"), bytesArg(p.Generation()))
	args[2] = []byte("foreign_project")
	if _, e := transact(context.Background(), s, `SELECT r1_runtime.preview($1::bigint,$2::bigint,$3,$4::bytea,$5,$6,$7,$8::bytea)::text`, args); !errors.Is(e, inference.ErrDenied) && !errors.Is(e, inference.ErrUnavailable) {
		t.Fatal("foreign scope", e)
	}
	before := isolatedIssue(t, p, s, parents[0])
	if _, e := p.Handle(context.Background(), a, Request{Version: 1, Operation: "cancel", Token: before.Token}); e != nil {
		t.Fatal(e)
	}
	if got, e := p.Handle(context.Background(), a, before); e != nil || got.Outcome != "Cancelled" || model.calls.Load() != 0 {
		t.Fatal("preclaim cancellation", got, e)
	}
	for i := 1; i <= 10; i++ {
		req := isolatedIssue(t, p, s, parents[i])
		got, e := p.Handle(context.Background(), a, req)
		if e != nil || got.Outcome != "Succeeded" {
			t.Fatal("known claim", i, got, e)
		}
	}
	overflow := isolatedIssue(t, p, s, parents[11])
	if _, e := p.Handle(context.Background(), a, overflow); !errors.Is(e, inference.ErrCapacity) {
		t.Fatal("11th claim not denied", e)
	}
	if model.calls.Load() != 10 || isolatedObserve(t, m.Database, "SELECT claims FROM r1_runtime.gate;") != "10" {
		t.Fatal("claim overflow")
	}
	// Explicit transaction-local counter injection, rolled back before COMMIT.
	// This is NOT 100 successfully issued requests or a physical payload load.
	c, e := connect(context.Background(), s)
	if e != nil {
		t.Fatal(e)
	}
	defer closeConnection(c)
	// Restricted role cannot inject; a superuser observer holds the entire fault
	// transaction and sets role back to restricted login before invoking issue.
	statement := "BEGIN;UPDATE r1_runtime.gate SET issued=100,payload_reserved=1048576+100*65536;SET LOCAL ROLE nexora_r1m_test;DO $$BEGIN BEGIN PERFORM r1_runtime.issue(" + strconv.FormatUint(uint64(s.UID), 10) + "," + strconv.FormatUint(uint64(s.GID), 10) + ",'" + project + "',decode('" + strings.TrimPrefix(parents[0].Parent, "run_") + "','hex'),'r1-local-text/1','marker','Reply with exactly: NEXORA_R1_READY',decode(repeat('a1',32),'hex'),decode(repeat('b1',16),'hex'),decode('" + p.j.store + "','hex'),decode('" + p.Generation() + "','hex'));RAISE EXCEPTION 'capacity unexpectedly allowed';EXCEPTION WHEN SQLSTATE 'P0001' THEN IF SQLERRM<>'CAPACITY' THEN RAISE;END IF;END;END$$;ROLLBACK;"
	isolatedObserve(t, m.Database, statement)
	if isolatedObserve(t, m.Database, "SELECT issued FROM r1_runtime.gate;") != "12" {
		t.Fatal("rolled-back counter not preserved")
	}
	report, _ := json.MarshalIndent(map[string]any{"status": "PASS", "case": "checks", "cancel_before_claim": true, "known_claims": 10, "eleventh_denied": true, "issue_capacity": "transaction-local counter injection rolled back; not 100 actual issues", "old_fixtures_reset": false}, "", "  ")
	if e = exclusive(filepath.Join(root, "isolated-results.json"), report); e != nil {
		t.Fatal(e)
	}
}

type claimOnlyCut struct {
	net.Conn
	mu                      sync.Mutex
	claim, commit, observed bool
}

func (c *claimOnlyCut) Write(b []byte) (int, error) {
	c.mu.Lock()
	if bytes.Contains(b, []byte("r1_runtime.claim(")) {
		c.claim = true
	}
	if c.claim && len(b) > 5 && b[0] == 'Q' && bytes.Contains(b, []byte("COMMIT")) {
		c.commit = true
	}
	c.mu.Unlock()
	return c.Conn.Write(b)
}
func (c *claimOnlyCut) Read(b []byte) (int, error) {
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
func TestLiveR1IsolatedLostAck(t *testing.T) {
	root, m, s, admin, parents := isolatedFixture(t)
	if m.Case != "lostack" {
		t.Skip("lostack fixture only")
	}
	p := isolatedOpen(t, s, admin)
	model := &countedModel{}
	p.provider = model
	r := isolatedIssue(t, p, s, parents[0])
	// Retain a genuine older DB snapshot before admission/claim. It is restored
	// only into the separately approved EMPTY clone, never over existing data.
	dump := exec.Command("docker", "exec", "--user", "999:999", "nexora-postgres-r0-pilot-1", "pg_dump", "-h", "/tmp", "-U", "postgres", "-d", m.Database, "--format=custom")
	body, err := dump.Output()
	if err != nil {
		t.Fatal("bounded snapshot", err)
	}
	if err = exclusive(filepath.Join(root, "before-claim.dump"), body); err != nil {
		t.Fatal(err)
	}
	body, _ = json.Marshal(r)
	if err = exclusive(filepath.Join(root, "restore-request.json"), body); err != nil {
		t.Fatal(err)
	}
	var cutsMu sync.Mutex
	var cuts []*claimOnlyCut
	p.settings.wrap = func(c net.Conn) net.Conn {
		v := &claimOnlyCut{Conn: c}
		cutsMu.Lock()
		cuts = append(cuts, v)
		cutsMu.Unlock()
		return v
	}
	if _, e := p.Handle(context.Background(), Account{s.UID, s.GID}, r); !errors.Is(e, inference.ErrUnknown) {
		t.Fatal("claim ack not Unknown", e)
	}
	observed := false
	for _, c := range cuts {
		c.mu.Lock()
		observed = observed || c.observed
		c.mu.Unlock()
	}
	if !observed || model.calls.Load() != 0 {
		t.Fatal("claim COMMIT completion/call count", observed, model.calls.Load())
	}
	p.Close()
	p, e := NewPilot(s)
	if e != nil {
		t.Fatal(e)
	}
	defer p.Close()
	p.provider = model
	if _, e = p.Handle(context.Background(), Account{s.UID, s.GID}, r); !errors.Is(e, inference.ErrUnknown) || model.calls.Load() != 0 {
		t.Fatal("restart redispatched", e)
	}
	if isolatedObserve(t, m.Database, "SELECT claims::text||':'||count(*)::text FROM r1_runtime.gate CROSS JOIN r1_runtime.requests GROUP BY claims;") != "1:1" {
		t.Fatal("claim association lost")
	}
	report, _ := json.MarshalIndent(map[string]any{"status": "PASS", "claim_commit_ack_cut_after_server_completion": true, "provider_calls": 0, "restart_redispatch": false, "fixture_retained": true}, "", "  ")
	if e = exclusive(filepath.Join(root, "isolated-results.json"), report); e != nil {
		t.Fatal(e)
	}
}

type crashWindowModel struct{ root, mode, endpoint string }

func (m *crashWindowModel) Generate(ctx context.Context, _ string) (r1ollama.Result, error) {
	if m.mode == "postsend" {
		req, e := http.NewRequestWithContext(ctx, http.MethodPost, m.endpoint, strings.NewReader("synthetic R1 fault fixture"))
		if e != nil {
			return r1ollama.Result{}, e
		}
		client := &http.Client{Timeout: 5 * time.Second}
		response, e := client.Do(req)
		if e != nil {
			return r1ollama.Result{Attempted: true, Effect: "may_have_run"}, e
		}
		io.Copy(io.Discard, response.Body)
		response.Body.Close()
	}
	if e := exclusive(filepath.Join(m.root, "crash-barrier.json"), []byte(`{"window":"`+m.mode+`","claim_witness_acknowledged":true}`)); e != nil {
		return r1ollama.Result{}, e
	}
	<-ctx.Done()
	return r1ollama.Result{Attempted: m.mode == "postsend", Effect: "may_have_run"}, ctx.Err()
}
func TestLiveR1IsolatedCrashWorker(t *testing.T) {
	if os.Getenv("NEXORA_R1_CRASH_WORKER") != "1" {
		t.Skip("subprocess helper only")
	}
	root, m, s, admin, parents := isolatedFixture(t)
	if m.Case != "presend" && m.Case != "postsend" {
		t.Fatal("crash case required")
	}
	p := isolatedOpen(t, s, admin)
	defer p.Close()
	r := isolatedIssue(t, p, s, parents[0])
	body, _ := json.Marshal(r)
	if e := exclusive(filepath.Join(root, "crash-request.json"), body); e != nil {
		t.Fatal(e)
	}
	p.provider = &crashWindowModel{root: root, mode: m.Case, endpoint: os.Getenv("NEXORA_R1_CRASH_ENDPOINT")}
	_, e := p.Handle(context.Background(), Account{s.UID, s.GID}, r)
	t.Fatal("worker must be SIGKILLed at barrier", e)
}
func TestLiveR1IsolatedCrash(t *testing.T) {
	root, m, s, _, _ := isolatedFixture(t)
	if m.Case != "presend" && m.Case != "postsend" {
		t.Skip("crash fixture only")
	}
	if isolatedObserve(t, m.Database, "SELECT count(*) FROM r1_runtime.requests;") != "0" {
		t.Fatal("consumed fixture preserved")
	}
	var received atomic.Int64
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Error("unexpected method")
		}
		received.Add(1)
		io.Copy(io.Discard, r.Body)
		r.Body.Close()
		w.WriteHeader(200)
		w.Write([]byte("observed"))
	}))
	defer server.Close()
	binary, e := os.Executable()
	if e != nil {
		t.Fatal(e)
	}
	child := exec.Command(binary, "-test.run=^TestLiveR1IsolatedCrashWorker$", "-test.v")
	child.Env = append(os.Environ(), "NEXORA_R1_CRASH_WORKER=1", "NEXORA_R1_CRASH_ENDPOINT="+server.URL)
	log, e := os.OpenFile(filepath.Join(root, "crash-worker.log"), os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if e != nil {
		t.Fatal(e)
	}
	defer log.Close()
	child.Stdout = log
	child.Stderr = log
	if e = child.Start(); e != nil {
		t.Fatal(e)
	}
	killed := false
	defer func() {
		if !killed {
			child.Process.Kill()
			child.Wait()
		}
	}()
	until := time.Now().Add(20 * time.Second)
	for {
		if _, e = os.Stat(filepath.Join(root, "crash-barrier.json")); e == nil {
			break
		}
		if time.Now().After(until) {
			t.Fatal("subprocess claim barrier not reached; retained worker log")
		}
		time.Sleep(20 * time.Millisecond)
	}
	if isolatedObserve(t, m.Database, "SELECT claims FROM r1_runtime.gate;") != "1" {
		t.Fatal("durable claim absent")
	}
	if e = child.Process.Signal(syscall.SIGKILL); e != nil {
		t.Fatal(e)
	}
	e = child.Wait()
	killed = true
	exit, ok := e.(*exec.ExitError)
	if !ok || !exit.ProcessState.Sys().(syscall.WaitStatus).Signaled() {
		t.Fatal("actual SIGKILL not observed", e)
	}
	want := int64(0)
	if m.Case == "postsend" {
		want = 1
	}
	if received.Load() != want {
		t.Fatal("POST observation", received.Load(), want)
	}
	var req Request
	body, e := os.ReadFile(filepath.Join(root, "crash-request.json"))
	if e != nil || json.Unmarshal(body, &req) != nil {
		t.Fatal(e)
	}
	p, e := NewPilot(s)
	if e != nil {
		t.Fatal(e)
	}
	defer p.Close()
	model := &countedModel{}
	p.provider = model
	got, e := p.Handle(context.Background(), Account{s.UID, s.GID}, req)
	if e != nil && !errors.Is(e, inference.ErrUnknown) {
		t.Fatal(e)
	}
	if model.calls.Load() != 0 || received.Load() != want {
		t.Fatal("restart repeated dispatch")
	}
	if e == nil && got.State != "Running" {
		t.Fatal("unknown claim state rewritten", got)
	}
	report, _ := json.MarshalIndent(map[string]any{"status": "PASS", "window": m.Case, "actual_process_signal": "SIGKILL", "provider": "injected loopback HTTP receiver, not actual Ollama", "observed_posts": received.Load(), "restart_dispatches": model.calls.Load(), "claimed_attempt_retained": true}, "", "  ")
	if e = exclusive(filepath.Join(root, "isolated-results.json"), report); e != nil {
		t.Fatal(e)
	}
}

// These providers are explicit fault fixtures; they never call Ollama.
type cancelWindowModel struct {
	entered chan struct{}
	known   bool
}

func (m *cancelWindowModel) Generate(ctx context.Context, _ string) (r1ollama.Result, error) {
	close(m.entered)
	<-ctx.Done()
	if m.known {
		a, b := int64(1), int64(1)
		return r1ollama.Result{Text: "NEXORA_R1_READY", Model: r1ollama.Model, InputTokens: &a, OutputTokens: &b, Effect: "response_observed", Attempted: true}, nil
	}
	return r1ollama.Result{Effect: "may_have_run", Attempted: true}, ctx.Err()
}
func TestLiveR1IsolatedCancelDeadline(t *testing.T) {
	root, m, s, admin, parents := isolatedFixture(t)
	if m.Case != "cancel" {
		t.Skip("cancel fixture only")
	}
	p := isolatedOpen(t, s, admin)
	defer p.Close()
	a := Account{s.UID, s.GID}
	first := isolatedIssue(t, p, s, parents[0])
	provider := &cancelWindowModel{entered: make(chan struct{}), known: true}
	p.provider = provider
	type answer struct {
		r inference.Result
		e error
	}
	done := make(chan answer, 1)
	go func() { r, e := p.Handle(context.Background(), a, first); done <- answer{r, e} }()
	select {
	case <-provider.entered:
	case <-time.After(5 * time.Second):
		t.Fatal("provider not reached")
	}
	start := time.Now()
	if _, e := p.Handle(context.Background(), a, Request{Version: 1, Operation: "cancel", Token: first.Token}); e != nil {
		t.Fatal(e)
	}
	select {
	case got := <-done:
		if got.e != nil || got.r.Outcome != "Cancelled" || got.r.Effect != "response_observed" {
			t.Fatal("cancel race", got)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("cancel unresponsive")
	}
	if time.Since(start) > 5*time.Second {
		t.Fatal("cancel control blocked")
	}
	if isolatedObserve(t, m.Database, "SELECT stop_cause FROM r1_runtime.requests WHERE token=decode('"+first.Token+"','hex');") != "operator" {
		t.Fatal("stop cause lost")
	}
	second := isolatedIssue(t, p, s, parents[1])
	p.provider = &cancelWindowModel{entered: make(chan struct{})}
	start = time.Now()
	got, e := p.Handle(context.Background(), a, second)
	if e != nil || got.Outcome != "TimedOut" || got.Effect != "may_have_run" || time.Since(start) < 59*time.Second || time.Since(start) > 70*time.Second {
		t.Fatal("actual fixed deadline", got, e, time.Since(start))
	}
	if isolatedObserve(t, m.Database, "SELECT stop_cause||':'||(SELECT frozen::text FROM r1_runtime.gate) FROM r1_runtime.requests WHERE token=decode('"+second.Token+"','hex');") != "deadline:true" {
		t.Fatal("deadline not retained/frozen")
	}
	report, _ := json.MarshalIndent(map[string]any{"status": "PASS", "cancel_during_call": true, "cancel_racing_known_response": "Cancelled/response_observed", "fixed_deadline_seconds": 60, "timeout_effect": "may_have_run", "gate_frozen": true, "provider": "injected fault fixture"}, "", "  ")
	if e = exclusive(filepath.Join(root, "isolated-results.json"), report); e != nil {
		t.Fatal(e)
	}
}
func TestLiveR1IsolatedRestore(t *testing.T) {
	root, m, s, _, _ := isolatedFixture(t)
	if m.Case != "restore" {
		t.Skip("restore fixture only")
	}
	_, e := NewPilot(s)
	if !errors.Is(e, inference.ErrContinuity) {
		t.Fatal("older database accepted against latest pending witness", e)
	}
	report, _ := json.MarshalIndent(map[string]any{"status": "PASS", "older_database_clone": true, "retained_latest_custody": true, "rollback_detected": true, "provider_calls": 0, "existing_database_overwritten": false}, "", "  ")
	if e = exclusive(filepath.Join(root, "isolated-results.json"), report); e != nil {
		t.Fatal(e)
	}
}

type negativeUsageModel struct{}

func (*negativeUsageModel) Generate(context.Context, string) (r1ollama.Result, error) {
	a, b := int64(-1), int64(1)
	return r1ollama.Result{Text: "NEXORA_R1_READY", Model: r1ollama.Model, InputTokens: &a, OutputTokens: &b, Effect: "response_observed", Attempted: true}, r1ollama.ErrProtocol
}
func TestLiveR1IsolatedProtocolCompletion(t *testing.T) {
	root, m, s, admin, parents := isolatedFixture(t)
	if m.Case != "protocol" {
		t.Skip("protocol regression fixture only")
	}
	p := isolatedOpen(t, s, admin)
	defer p.Close()
	a := Account{s.UID, s.GID}
	p.provider = &negativeUsageModel{}
	req := isolatedIssue(t, p, s, parents[0])
	got, e := p.Handle(context.Background(), a, req)
	if e != nil || got.State != "Finished" || got.Outcome != "Failed" || got.Text != "" || got.InputTokens != nil || got.OutputTokens != nil {
		t.Fatal("negative usage stranded or succeeded", got, e)
	}
	if isolatedObserve(t, m.Database, "SELECT claims::text||':'||coalesce(active_child IS NULL,false)::text FROM r1_runtime.gate;") != "1:true" {
		t.Fatal("known failed completion did not release serialization gate")
	}
	req = isolatedIssue(t, p, s, parents[1])
	model := &countedModel{}
	p.provider = model
	isolatedObserve(t, m.Database, `CREATE FUNCTION r1_runtime.test_finish_fault() RETURNS trigger LANGUAGE plpgsql SET search_path=pg_catalog AS $$BEGIN IF NEW.lifecycle='Finished' THEN RAISE EXCEPTION 'injected mandatory finish failure';END IF;RETURN NEW;END$$;REVOKE ALL ON FUNCTION r1_runtime.test_finish_fault() FROM PUBLIC;CREATE TRIGGER test_finish_fault BEFORE UPDATE ON r1_runtime.requests FOR EACH ROW EXECUTE FUNCTION r1_runtime.test_finish_fault();`)
	if _, e = p.Handle(context.Background(), a, req); !errors.Is(e, inference.ErrUnknown) || !p.frozen || model.calls.Load() != 1 {
		t.Fatal("failed final evidence not frozen Unknown", e, p.frozen, model.calls.Load())
	}
	if _, e = p.Handle(context.Background(), a, req); !errors.Is(e, inference.ErrUnknown) || model.calls.Load() != 1 {
		t.Fatal("failed final evidence replayed", e, model.calls.Load())
	}
	if isolatedObserve(t, m.Database, "SELECT lifecycle FROM r1_runtime.requests WHERE token=decode('"+req.Token+"','hex');") != "Running" {
		t.Fatal("unacknowledged terminal state invented")
	}
	report, _ := json.MarshalIndent(map[string]any{"status": "PASS", "negative_usage": "Finished/Failed, both usage unknown, no text", "mandatory_finish_failure": "Unknown and frozen, durable claim retained", "repeat_provider_calls": 0, "provider": "injected, no Ollama"}, "", "  ")
	if e = exclusive(filepath.Join(root, "isolated-results.json"), report); e != nil {
		t.Fatal(e)
	}
}
