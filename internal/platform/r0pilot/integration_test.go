package r0pilot

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"github.com/sherzot/nexora/internal/admission"
	"github.com/sherzot/nexora/internal/r0security"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

const testDB = "nexora_r0_pilot_test"
const restoreDB = "nexora_r0_pilot_restore_test_20261217"

func requireLiveManifest(t *testing.T, root string) {
	t.Helper()
	if privateDirectory(root) != nil {
		t.Fatal("canonical private live root required")
	}
	f, e := privateFile(filepath.Join(root, "resource-manifest.json"))
	if e != nil {
		t.Fatal(e)
	}
	b, e := io.ReadAll(io.LimitReader(f, 32769))
	f.Close()
	if e != nil || len(b) > 32768 {
		t.Fatal("bounded manifest required")
	}
	var manifest struct {
		Image     string `json:"image"`
		Container string `json:"container"`
	}
	if json.Unmarshal(b, &manifest) != nil || manifest.Image != "postgres@sha256:1d6abd16ad973dafeeb84abca29efe4eb195656139832eb2b968452a092c9d71" || manifest.Container != "nexora-postgres-r0-pilot-1" {
		t.Fatal("exact C38 resource manifest required")
	}
}

func observe(t *testing.T, db, sql string) string {
	t.Helper()
	if db != testDB && db != restoreDB && db != "postgres" {
		t.Fatal("test observer target rejected")
	}
	cmd := exec.Command("docker", "exec", "-i", "--user", "999:999", "nexora-postgres-r0-pilot-1", "psql", "-X", "-h", "/tmp", "-v", "ON_ERROR_STOP=1", "-At", "-U", "postgres", "-d", db)
	cmd.Stdin = strings.NewReader(sql)
	b, e := cmd.CombinedOutput()
	if e != nil {
		t.Fatal("test observer SQL failed", e, string(b))
	}
	return strings.TrimSpace(string(b))
}

type cutAcknowledgement struct {
	net.Conn
	mu               sync.Mutex
	commit, observed bool
}

func (c *cutAcknowledgement) Write(b []byte) (int, error) {
	c.mu.Lock()
	if len(b) > 5 && b[0] == 'Q' && bytes.Contains(b, []byte("COMMIT")) {
		c.commit = true
	}
	c.mu.Unlock()
	return c.Conn.Write(b)
}
func (c *cutAcknowledgement) Read(b []byte) (int, error) {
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

// Explicit live gate: this test mutates only the NEW test DB and creates one NEW
// restore target. It never deletes/recreates/repairs a fixture or uses the actual
// pilot DB for injected failures. Default go test does not run it.
func TestLiveC38Boundary(t *testing.T) {
	root := os.Getenv("NEXORA_C38_LIVE_ROOT")
	if root == "" {
		t.Skip("explicit C38 live root required")
	}
	requireLiveManifest(t, root)
	ctx := context.Background()
	s, e := LoadSettings(filepath.Join(root, "test.json"))
	if e != nil {
		t.Fatal(e)
	}
	s.test = true
	admin, e := LoadAdminSettings(filepath.Join(root, "test-admin.json"))
	if e != nil {
		t.Fatal(e)
	}
	admin.test = true
	// A first attempt failed before any source update committed (record-shape
	// validation in the inherited trigger). Preserve that journal and use a NEW
	// explicit attempt directory; no reset, deletion or fixture repair fallback.
	if os.Getenv("NEXORA_C38_TEST_ATTEMPT") == "2" {
		s.StateRoot = filepath.Join(root, "test-state-r2")
		if e = os.Mkdir(s.StateRoot, 0700); e != nil {
			t.Fatal(e)
		}
		admin.StateRoot = s.StateRoot
	}
	// One-shot fixture: refuse a previously exercised database/store.
	if observe(t, testDB, "SELECT count(*) FROM r0_runtime.requests;") != "0" {
		t.Fatal("test fixture already used; preserve it")
	}
	if e = InitializeState(s.StateRoot); e != nil {
		t.Fatal(e)
	}
	observe(t, testDB, `BEGIN;UPDATE r0_security.bindings SET enabled=true,revision=2;UPDATE r0_security.policies SET revision=2,can_issue=true,can_create=true,can_read=true,can_admin=true,approval_required=false,independent_required=false;UPDATE r0_scope.memberships SET revision=2,enabled=true;UPDATE r0_definition.instances SET revision=2,enabled=true;UPDATE r0_assignment.assignments SET revision=2,enabled=true;COMMIT;`)
	account, e := localAdminAccount(admin)
	if e != nil {
		t.Fatal("actual kernel peer", e)
	}
	p, e := NewPilot(s)
	if e != nil {
		t.Fatal(e)
	}
	defer func() {
		if p != nil {
			p.Close()
		}
	}()
	intent := admission.Intent{Project: "project_r0_pilot_01", Instance: "instance_created_only_01", Configuration: "configuration/r0-pilot/1", Task: "task_record_created_only_01", Assignment: "assignment/r0-pilot/1"}
	request := func(op, token string) Request {
		return Request{Version: 1, Operation: op, Token: token, Intent: intent}
	}
	if _, e = p.Handle(ctx, account, request("issue", "")); e == nil {
		t.Fatal("opened automatically")
	}
	if _, e = OpenAdmin(ctx, admin, p.Generation()); e != nil {
		t.Fatal("actual scoped admin opening", e)
	}
	if _, e = OpenAdmin(ctx, admin, p.Generation()); e == nil {
		t.Fatal("generation/decision replay accepted")
	}
	forged := account
	forged.UID++
	if _, e = p.Handle(ctx, forged, request("issue", "")); !errors.Is(e, admission.ErrDenied) {
		t.Fatal("foreign peer admitted", e)
	}
	wrong := s
	wrong.Password = strings.Repeat("0", 64)
	if c, e := connect(ctx, wrong); e == nil {
		closeConnection(c)
		t.Fatal("wrong password accepted")
	}
	foreignCA := testSettings(t)
	wrong = s
	wrong.CA, wrong.CAHash = foreignCA.CA, foreignCA.CAHash
	if c, e := connect(ctx, wrong); e == nil {
		closeConnection(c)
		t.Fatal("wrong CA accepted")
	}
	c, e := connect(ctx, s)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = query(ctx, c, "SELECT * FROM r0_runtime.runs"); e == nil {
		t.Fatal("direct table read admitted")
	}
	if _, e = query(ctx, c, "SELECT r0_security.set_policy(2,true,true,true,true,false,false)"); e == nil {
		t.Fatal("admission role mutated authority")
	}
	closeConnection(c)
	issued, e := p.Handle(ctx, account, request("issue", ""))
	if e != nil {
		t.Fatal("issue", e)
	}
	var outcomes [2]admission.Result
	var errs [2]error
	var wg sync.WaitGroup
	for index := range outcomes {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			outcomes[index], errs[index] = p.Handle(ctx, account, request("create", issued.Token))
		}(index)
	}
	wg.Wait()
	if errs[0] != nil || errs[1] != nil || outcomes[0].Record.ID() != outcomes[1].Record.ID() || outcomes[0].Record.IsZero() || outcomes[0].Replay == outcomes[1].Replay {
		t.Fatal("duplicate arbitration", errs)
	}
	if observe(t, testDB, "SELECT count(*) FROM r0_runtime.runs;") != "1" {
		t.Fatal("duplicate durable Run")
	}
	conflict := request("create", issued.Token)
	conflict.Intent.Configuration = "configuration/r0-pilot/2"
	if _, e = p.Handle(ctx, account, conflict); !errors.Is(e, admission.ErrConflict) {
		t.Fatal("conflicting bytes", e)
	}
	// Mandatory evidence failure: server statement aborts; old Issued association
	// remains and no Run/evidence may leak from the rolled-back owner transaction.
	failed, e := p.Handle(ctx, account, request("issue", ""))
	if e != nil {
		t.Fatal(e)
	}
	observe(t, testDB, `CREATE FUNCTION r0_runtime.c38_test_evidence_failure() RETURNS trigger LANGUAGE plpgsql SET search_path=pg_catalog AS $$BEGIN RAISE EXCEPTION 'injected C38 test evidence failure';END$$;REVOKE ALL ON FUNCTION r0_runtime.c38_test_evidence_failure() FROM PUBLIC;CREATE TRIGGER c38_test_evidence_failure BEFORE INSERT ON r0_runtime.evidence FOR EACH ROW WHEN(encode(NEW.token,'hex')='`+failed.Token+`') EXECUTE FUNCTION r0_runtime.c38_test_evidence_failure();`)
	if _, e = p.Handle(ctx, account, request("create", failed.Token)); e == nil {
		t.Fatal("evidence failure confirmed Created")
	}
	state, e := p.Handle(ctx, account, request("lookup", failed.Token))
	if e != nil || state.Disposition != "Issued" {
		t.Fatal("failed evidence changed disposition", state.Disposition, e)
	}
	if observe(t, testDB, "SELECT count(*) FROM r0_runtime.runs;") != "1" {
		t.Fatal("evidence failure leaked Run")
	}
	// Actual DB locks, not a sleep-only simulated ordering.
	lock, e := connect(ctx, s)
	if e != nil {
		t.Fatal(e)
	}
	defer closeConnection(lock)
	if _, e = lock.Exec(ctx, "BEGIN").ReadAll(); e != nil {
		t.Fatal(e)
	}
	if _, e = contextFacts(ctx, lock, account, intent, true, true); e != nil {
		t.Fatal(e)
	}
	revoker, e := connect(ctx, admin)
	if e != nil {
		t.Fatal(e)
	}
	defer closeConnection(revoker)
	pid, e := query(ctx, revoker, "SELECT pg_backend_pid()::text")
	if e != nil {
		t.Fatal(e)
	}
	pidText := string(pid[0][0])
	if _, e = strconv.Atoi(pidText); e != nil {
		t.Fatal(e)
	}
	revoked := make(chan error, 1)
	go func() {
		_, e := query(ctx, revoker, "SELECT r0_security.set_policy(2,false,false,true,true,false,false)")
		revoked <- e
	}()
	deadline := time.Now().Add(time.Second)
	blocked := false
	for time.Now().Before(deadline) {
		if observe(t, testDB, "SELECT EXISTS(SELECT 1 FROM pg_stat_activity WHERE pid="+pidText+" AND wait_event_type='Lock');") == "t" {
			blocked = true
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if !blocked {
		t.Fatal("revocation did not wait on actual source lock")
	}
	if _, e = lock.Exec(ctx, "COMMIT").ReadAll(); e != nil {
		t.Fatal(e)
	}
	if e = <-revoked; e != nil {
		t.Fatal(e)
	}
	if _, e = p.Handle(ctx, account, request("issue", "")); e == nil {
		t.Fatal("precommitted revocation admitted")
	}
	historical, e := p.Handle(ctx, account, request("create", issued.Token))
	if e != nil || historical.Record.ID() != outcomes[0].Record.ID() {
		t.Fatal("historical replay incorrectly required CREATE", e)
	}
	if _, e = query(ctx, revoker, "SELECT r0_security.set_policy(3,true,true,true,true,false,false)"); e != nil {
		t.Fatal(e)
	}
	p.Close()
	p = nil
	p, e = NewPilot(s)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = p.Handle(ctx, account, request("issue", "")); e == nil {
		t.Fatal("restart opened automatically")
	}
	if _, e = OpenAdmin(ctx, admin, p.Generation()); e != nil {
		t.Fatal(e)
	}
	uncertain, e := p.Handle(ctx, account, request("issue", ""))
	if e != nil {
		t.Fatal(e)
	}
	// Snapshot Issued before the actual commit; later restore into NEW target only.
	archive := exec.Command("docker", "exec", "--user", "999:999", "nexora-postgres-r0-pilot-1", "pg_dump", "-h", "/tmp", "-U", "postgres", "-Fc", "--schema=r0_security", "--schema=r0_scope", "--schema=r0_definition", "--schema=r0_assignment", "--schema=r0_runtime", testDB)
	archiveBytes, e := archive.Output()
	if e != nil || len(archiveBytes) > 64<<20 {
		t.Fatal("bounded logical archive", e)
	}
	archivePath := filepath.Join(root, "c38-test-issued.dump")
	if e = exclusive(archivePath, archiveBytes); e != nil {
		t.Fatal(e)
	}
	finishLiveRecovery(t, root, s, p, account, intent, uncertain, archiveBytes)
	p = nil
}

func finishLiveRecovery(t *testing.T, root string, s Settings, p *Pilot, account r0security.Account, intent admission.Intent, uncertain admission.Result, archiveBytes []byte) {
	t.Helper()
	var e error
	ctx := context.Background()
	request := func(op, token string) Request {
		return Request{Version: 1, Operation: op, Token: token, Intent: intent}
	}
	defer func() {
		if p != nil {
			p.Close()
		}
	}()
	var cut *cutAcknowledgement
	p.settings.wrap = func(c net.Conn) net.Conn { cut = &cutAcknowledgement{Conn: c}; return cut }
	if _, e = p.Handle(ctx, account, request("create", uncertain.Token)); !errors.Is(e, admission.ErrUnknown) {
		t.Fatal("lost COMMIT ack not Unknown", e)
	}
	if cut == nil {
		t.Fatal("fault wrapper not used")
	}
	cut.mu.Lock()
	observed := cut.observed
	cut.mu.Unlock()
	if !observed {
		t.Fatal("real server COMMIT acknowledgement not observed")
	}
	p.settings.wrap = nil
	resolved, e := p.Handle(ctx, account, request("lookup", uncertain.Token))
	if e != nil || resolved.Record.IsZero() {
		t.Fatal("same-token reconciliation", e)
	}
	if _, e = p.Handle(ctx, account, request("issue", "")); !errors.Is(e, admission.ErrUnknown) {
		t.Fatal("uncertain writer auto-reenabled", e)
	}
	// The clone is a named NEW test resource; collision stops without replacement.
	if observe(t, "postgres", "SELECT count(*) FROM pg_database WHERE datname='"+restoreDB+"';") != "0" {
		t.Fatal("restore target collision")
	}
	observe(t, "postgres", "CREATE DATABASE "+restoreDB+";REVOKE ALL ON DATABASE "+restoreDB+" FROM PUBLIC;GRANT CONNECT ON DATABASE "+restoreDB+" TO nexora_r0p_test,nexora_r0p_admin;")
	restore := exec.Command("docker", "exec", "-i", "--user", "999:999", "nexora-postgres-r0-pilot-1", "pg_restore", "-h", "/tmp", "-U", "postgres", "--exit-on-error", "--single-transaction", "-d", restoreDB)
	restore.Stdin = bytes.NewReader(archiveBytes)
	if b, e := restore.CombinedOutput(); e != nil {
		t.Fatal("NEW target logical restore", e, string(b))
	}
	// Permit only the named NEW test clone through the existing exact-peer SCRAM
	// HBA line. Preserve the original bytes; actual-pilot access is unchanged.
	hbaCommand := exec.Command("docker", "exec", "--user", "999:999", "nexora-postgres-r0-pilot-1", "cat", "/var/lib/postgresql/data/pg_hba.conf")
	hba, e := hbaCommand.Output()
	if e != nil || bytes.Contains(hba, []byte(restoreDB)) {
		t.Fatal("unexpected test HBA", e)
	}
	if e = exclusive(filepath.Join(root, "hba-before-restore.conf"), hba); e != nil {
		t.Fatal(e)
	}
	updated := bytes.Replace(hba, []byte("hostssl "+testDB+" "), []byte("hostssl "+testDB+","+restoreDB+" "), 1)
	if bytes.Equal(updated, hba) {
		t.Fatal("exact test HBA rule missing")
	}
	install := exec.Command("docker", "exec", "-i", "--user", "999:999", "nexora-postgres-r0-pilot-1", "sh", "-c", "cat > /var/lib/postgresql/data/pg_hba.conf")
	install.Stdin = bytes.NewReader(updated)
	if b, e := install.CombinedOutput(); e != nil {
		t.Fatal("test HBA update", e, string(b))
	}
	if b, e := exec.Command("docker", "kill", "--signal", "HUP", "nexora-postgres-r0-pilot-1").CombinedOutput(); e != nil {
		t.Fatal("test HBA reload", e, string(b))
	}
	p.Close()
	p = nil
	restored := s
	restored.restore = true
	p, e = NewPilot(restored)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = p.Handle(ctx, account, request("issue", "")); !errors.Is(e, admission.ErrContinuity) {
		t.Fatal("older real DB restore admitted against latest witness", e)
	}
	if observe(t, restoreDB, "SELECT count(*) FROM r0_runtime.runs;") != "1" || observe(t, testDB, "SELECT count(*) FROM r0_runtime.runs;") != "2" {
		t.Fatal("restore/source preservation")
	}
	p.Close()
	p = nil
	summary := map[string]any{"actual_kernel_peer": true, "restricted_acl": true, "duplicate_one_run": true, "evidence_failure_rollback": true, "revocation_actual_lock": true, "lost_commit_ack": true, "same_token_reconciliation": true, "new_target_logical_restore_blocked": true, "runs": 2}
	body, _ := json.MarshalIndent(summary, "", "  ")
	if e = exclusive(filepath.Join(root, "test-boundary-results.json"), body); e != nil {
		t.Fatal(e)
	}
}

// Continue the preserved r2 fixture after the fault wrapper failed BEFORE any
// request mutation. This is explicit continuation, never fixture reset/retry.
func TestLiveC38RecoveryContinuation(t *testing.T) {
	root := os.Getenv("NEXORA_C38_LIVE_ROOT")
	if root == "" || os.Getenv("NEXORA_C38_RECOVERY_CONTINUE") != "1" {
		t.Skip("explicit preserved C38 continuation required")
	}
	requireLiveManifest(t, root)
	s, e := LoadSettings(filepath.Join(root, "test.json"))
	if e != nil {
		t.Fatal(e)
	}
	s.test = true
	s.StateRoot = filepath.Join(root, "test-state-r2")
	admin, e := LoadAdminSettings(filepath.Join(root, "test-admin.json"))
	if e != nil {
		t.Fatal(e)
	}
	admin.test = true
	admin.StateRoot = s.StateRoot
	account, e := localAdminAccount(admin)
	if e != nil {
		t.Fatal(e)
	}
	p, e := NewPilot(s)
	if e != nil {
		t.Fatal(e)
	}
	intent := admission.Intent{Project: "project_r0_pilot_01", Instance: "instance_created_only_01", Configuration: "configuration/r0-pilot/1", Task: "task_record_created_only_01", Assignment: "assignment/r0-pilot/1"}
	var token string
	for _, v := range p.j.entries {
		if v.Kind == "outcome" && v.Disposition == "Issued" {
			token = v.Token
		}
	}
	if token == "" {
		p.Close()
		t.Fatal("preserved issued token missing")
	}
	checked, e := p.Handle(context.Background(), account, Request{Version: 1, Operation: "lookup", Token: token, Intent: intent})
	if e != nil || checked.Disposition != "Issued" || observe(t, testDB, "SELECT count(*) FROM r0_runtime.runs;") != "1" {
		p.Close()
		t.Fatal("preserved token not proven Issued", e)
	}
	if _, e = OpenAdmin(context.Background(), admin, p.Generation()); e != nil {
		p.Close()
		t.Fatal(e)
	}
	b, e := os.ReadFile(filepath.Join(root, "c38-test-issued.dump"))
	if e != nil || len(b) > 64<<20 {
		p.Close()
		t.Fatal(e)
	}
	finishLiveRecovery(t, root, s, p, account, intent, checked, b)
}
