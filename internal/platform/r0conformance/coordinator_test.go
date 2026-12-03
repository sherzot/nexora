package r0conformance

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"github.com/jackc/pgx/v5/pgconn"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"
)

func TestSessionStartsClosed(t *testing.T) {
	s := &Session{conn: &pgconn.PgConn{}, w: &Witness{}}
	if _, e := s.Issue(context.Background()); !errors.Is(e, ErrUnavailable) {
		t.Fatal(e)
	}
}
func admin(t *testing.T, sql string) string {
	t.Helper()
	ctx, c := context.WithTimeout(context.Background(), 12*time.Second)
	defer c()
	cmd := exec.CommandContext(ctx, "docker", "exec", "-i", "--user", "postgres", "nexora-postgres-r0-1", "psql", "-XqAt", "-v", "ON_ERROR_STOP=1", "-h", "/tmp", "-U", "postgres", "-d", "nexora_c34_conformance")
	cmd.Stdin = strings.NewReader(sql)
	b, e := cmd.CombinedOutput()
	if e != nil {
		t.Fatal("fixture administration failed", e, string(b))
	}
	return strings.TrimSpace(string(b))
}
func liveConfig(t *testing.T) (Settings, string) {
	t.Helper()
	name := os.Getenv("NEXORA_C34_LIVE_SETTINGS")
	if name == "" {
		t.Skip("explicit private conformance settings required")
	}
	canonical, e := filepath.EvalSymlinks(name)
	if e != nil || canonical != name {
		t.Fatal("private test settings rejected")
	}
	info, e := os.Stat(name)
	if e != nil || info.Mode().Perm() != 0600 {
		t.Fatal("private test settings rejected")
	}
	b, e := os.ReadFile(name)
	if e != nil {
		t.Fatal(e)
	}
	var s struct {
		Port     uint16 `json:"port"`
		Password string `json:"password"`
		CA       string `json:"ca_pem"`
		Hash     string `json:"ca_sha256"`
		Root     string `json:"witness_root"`
	}
	if e = json.Unmarshal(b, &s); e != nil {
		t.Fatal("invalid settings")
	}
	return Settings{s.Port, s.Password, []byte(s.CA), s.Hash}, s.Root
}
func TestLiveSyntheticProtocol(t *testing.T) {
	settings, root := liveConfig(t)
	b, e := os.ReadFile(filepath.Join(root, "journal.bin"))
	if e != nil || len(b) < 44 {
		t.Fatal("CLI witness prerequisite")
	}
	var gen ID
	copy(gen[:], b[8:40])
	w, e := NewWitness(root, gen, false)
	if e != nil {
		t.Fatal(e)
	}
	defer w.Close()
	ctx := context.Background()
	conn, e := Connect(ctx, settings)
	if e != nil {
		t.Fatal(e)
	}
	s, e := NewSession(conn, w, "actor-a", "project-a")
	if e != nil {
		t.Fatal(e)
	}
	defer s.Close()
	if e = s.EnableConformance(ctx); e != nil {
		t.Fatal(e)
	}
	// Positive, replay, conflict and CREATE-vs-READ separation.
	token, e := s.Issue(ctx)
	if e != nil {
		t.Fatal(e)
	}
	r, e := s.Admit(ctx, token, fixtureIntent())
	if e != nil || r.Disposition != 1 {
		t.Fatal(r, e)
	}
	replay, e := s.Admit(ctx, token, fixtureIntent())
	if e != nil || !replay.Replay || replay.Run != r.Run {
		t.Fatal("replay", e)
	}
	changed := fixtureIntent()
	changed.Task = "other-task"
	if _, e = s.Admit(ctx, token, changed); e == nil {
		t.Fatal("conflict accepted")
	}
	admin(t, "SET ROLE nexora_c34_tenant_owner; UPDATE c34_tenant.policy SET can_create=false,revision=revision+1 WHERE actor='actor-a';")
	if r2, e := s.Admit(ctx, token, fixtureIntent()); e != nil || r2.Run != r.Run {
		t.Fatal("create revocation hid read", e)
	}
	admin(t, "SET ROLE nexora_c34_tenant_owner; UPDATE c34_tenant.policy SET can_create=true,revision=revision+1 WHERE actor='actor-a';")
	// Policy READ and project scope are checked before ledger disclosure.
	admin(t, "SET ROLE nexora_c34_tenant_owner; UPDATE c34_tenant.policy SET can_read=false,revision=revision+1 WHERE actor='actor-a';")
	if _, e = s.Admit(ctx, token, fixtureIntent()); e == nil {
		t.Fatal("read revocation ignored")
	}
	admin(t, "SET ROLE nexora_c34_tenant_owner; UPDATE c34_tenant.policy SET can_read=true,revision=revision+1 WHERE actor='actor-a';")
	if _, e = s.query(ctx, "SELECT c34_runtime.scope_namespace($1,$2)", []byte("actor-a"), []byte("other-project")); e == nil {
		t.Fatal("cross-project lookup allowed")
	}
	for _, sql := range []string{"SELECT * FROM c34_runtime.requests", "UPDATE c34_tenant.project_tenants SET enabled=true", "SET ROLE nexora_c34_runtime_owner"} {
		if _, e = s.query(ctx, sql); e == nil {
			t.Fatal("restricted client bypass", sql)
		}
	}
	rejected, e := s.Issue(ctx)
	if e != nil {
		t.Fatal(e)
	}
	admin(t, "SET ROLE nexora_c34_tenant_owner; UPDATE c34_tenant.sources SET enabled=false WHERE project_id='project-a';")
	if r, e := s.Admit(ctx, rejected, fixtureIntent()); e != nil || r.Disposition != 2 || r.Run != (ID{}) {
		t.Fatal("final rejection", e)
	}
	admin(t, "SET ROLE nexora_c34_tenant_owner; UPDATE c34_tenant.sources SET enabled=true WHERE project_id='project-a';")
	if r, e := s.Admit(ctx, rejected, fixtureIntent()); e != nil || !r.Replay || r.Disposition != 2 {
		t.Fatal("rejected history changed", e)
	}
	// Concurrent duplicate callers share one actual witness writer and distinct DB sessions.
	duplicate, e := s.Issue(ctx)
	if e != nil {
		t.Fatal(e)
	}
	otherConn, e := Connect(ctx, settings)
	if e != nil {
		t.Fatal(e)
	}
	other, _ := NewSession(otherConn, w, "actor-a", "project-a")
	defer other.Close()
	if e = other.EnableConformance(ctx); e != nil {
		t.Fatal(e)
	}
	var wg sync.WaitGroup
	results := make(chan Result, 2)
	failures := make(chan error, 2)
	for _, session := range []*Session{s, other} {
		wg.Add(1)
		go func(c *Session) {
			defer wg.Done()
			r, e := c.Admit(ctx, duplicate, fixtureIntent())
			results <- r
			failures <- e
		}(session)
	}
	wg.Wait()
	a, b2 := <-results, <-results
	if e = <-failures; e != nil {
		t.Fatal(e)
	}
	if e = <-failures; e != nil {
		t.Fatal(e)
	}
	if a.Run != b2.Run || a.Run == (ID{}) {
		t.Fatal("duplicate Run")
	}
	// Commit happened but acknowledgement was suppressed before witness final.
	lost, e := s.Issue(ctx)
	if e != nil {
		t.Fatal(e)
	}
	s.afterCommit = func() error { return errors.New("controlled lost acknowledgement") }
	if _, e = s.Admit(ctx, lost, fixtureIntent()); !errors.Is(e, ErrUnknown) {
		t.Fatal("lost ack", e)
	}
	s.afterCommit = nil
	if e = s.EnableConformance(ctx); e == nil {
		t.Fatal("missing witness outcome auto-opened")
	}
	if e = s.Reconcile(ctx); e != nil {
		t.Fatal("explicit same-prepare reconciliation", e)
	}
	if e = s.EnableConformance(ctx); e != nil {
		t.Fatal(e)
	}
	if v, e := s.Admit(ctx, lost, fixtureIntent()); e != nil || !v.Replay {
		t.Fatal(e)
	}
	// Actual PostgreSQL lock barrier: owner revocation waits behind held source lock.
	held, e := Connect(ctx, settings)
	if e != nil {
		t.Fatal(e)
	}
	defer held.Close(context.Background())
	held.Exec(ctx, "BEGIN").ReadAll()
	lockRows := held.ExecParams(ctx, "SELECT c34_runtime.scope_namespace($1,$2)", [][]byte{[]byte("actor-a"), []byte("project-a")}, nil, nil, nil).Read()
	if lockRows.Err != nil {
		t.Fatal(lockRows.Err)
	}
	done := make(chan string, 1)
	go func() {
		c, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		cmd := exec.CommandContext(c, "docker", "exec", "-i", "--user", "postgres", "nexora-postgres-r0-1", "psql", "-XqAt", "-v", "ON_ERROR_STOP=1", "-h", "/tmp", "-U", "postgres", "-d", "nexora_c34_conformance")
		cmd.Stdin = strings.NewReader("SET application_name='c34-revocation-barrier'; SET ROLE nexora_c34_tenant_owner; UPDATE c34_tenant.project_tenants SET enabled=false,revision=revision+1 WHERE organization_id='org-a' AND project_id='project-a';")
		out, e := cmd.CombinedOutput()
		if e != nil {
			done <- "failed" + string(out)
		} else {
			done <- "ok"
		}
	}()
	deadline := time.Now().Add(5 * time.Second)
	blocked := false
	for time.Now().Before(deadline) {
		if admin(t, "SELECT count(*) FROM pg_stat_activity WHERE application_name='c34-revocation-barrier' AND wait_event_type='Lock';") == "1" {
			blocked = true
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if !blocked {
		t.Fatal("no actual lock wait")
	}
	held.Exec(ctx, "COMMIT").ReadAll()
	if result := <-done; result != "ok" {
		t.Fatal(result)
	}
	if _, e = s.Admit(ctx, token, fixtureIntent()); e == nil {
		t.Fatal("disabled tenant accepted")
	}
	admin(t, "SET ROLE nexora_c34_tenant_owner; UPDATE c34_tenant.project_tenants SET enabled=true,revision=revision+1 WHERE organization_id='org-a' AND project_id='project-a';")
	// Exact per-slot accounting, all previously issued requests finalize at quota.
	existing, err := strconv.Atoi(admin(t, "SELECT retained_slots FROM c34_runtime.capacity;"))
	if err != nil {
		t.Fatal(err)
	}
	var spare ID
	for n := existing; n < 1000; n++ {
		id, e := s.Issue(ctx)
		if e != nil {
			t.Fatalf("slot %d: %v", n, e)
		}
		if spare == (ID{}) {
			spare = id
		}
		if n%100 == 0 {
			t.Log("reserved slots", n)
		}
	}
	if admin(t, "SELECT retained_slots::text||'|'||reserved_bytes::text FROM c34_runtime.capacity;") != "1000|65536000" {
		t.Fatal("quota accounting")
	}
	extra := testID(249)
	_, e = s.query(ctx, "SELECT c34_runtime.issue($1,$2,$3,$4)", []byte("actor-a"), []byte("project-a"), byteParam(extra[:]), byteParam(gen[:]))
	if e == nil {
		t.Fatal("server capacity overshoot")
	}
	if _, e = s.Admit(ctx, spare, fixtureIntent()); e != nil {
		t.Fatal("reserved token blocked at quota", e)
	}
	if _, e = s.Admit(ctx, token, fixtureIntent()); e != nil {
		t.Fatal("replay blocked at quota", e)
	}
	// Evidence failure AFTER an attempted Run insert must roll back both association and Run.
	freshRows, e := s.snapshots(ctx)
	if e != nil {
		t.Fatal(e)
	}
	var failureToken ID
	for _, row := range freshRows {
		if row.Disposition == 0 {
			failureToken = row.Token
			break
		}
	}
	if failureToken == (ID{}) {
		t.Fatal("missing preissued fixture")
	}
	before := admin(t, "SELECT count(*) FROM c34_runtime.runs;")
	admin(t, "SET ROLE nexora_c34_tenant_owner; UPDATE c34_tenant.sources SET fail_evidence=true WHERE project_id='project-a';")
	if _, e = s.Admit(ctx, failureToken, fixtureIntent()); !errors.Is(e, ErrUnknown) {
		t.Fatal("evidence rollback", e)
	}
	if admin(t, "SELECT count(*) FROM c34_runtime.runs;") != before {
		t.Fatal("partial Run survived")
	}
	// Deliberate fixture continuity gap remains blocked and retained, not repaired.
	if e = s.EnableConformance(ctx); e == nil {
		t.Fatal("orphan prepare auto-enabled")
	}
	t.Log("synthetic fixture retained: deliberate final evidence-failure prepare remains ContinuityBlocked")
	// A missing DB view cannot be turned into an empty witness success.
	if w.VerifyContinuity(nil) == nil {
		t.Fatal("missing DB state accepted")
	}
	if binary.BigEndian.Uint32(b[40:44]) != 44 {
		t.Fatal("witness header length")
	}
}

func TestLiveRevocationAndImmutableTenant(t *testing.T) {
	settings, root := liveConfig(t)
	body, e := os.ReadFile(filepath.Join(root, "journal.bin"))
	if e != nil || len(body) < 44 {
		t.Fatal("journal unavailable")
	}
	var gen ID
	copy(gen[:], body[8:40])
	ctx := context.Background()
	conn, e := Connect(ctx, settings)
	if e != nil {
		t.Fatal(e)
	}
	defer conn.Close(ctx)
	// A forbidden tenant move must be rejected even through the owner mutation boundary.
	c, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(c, "docker", "exec", "-i", "--user", "postgres", "nexora-postgres-r0-1", "psql", "-XqAt", "-v", "ON_ERROR_STOP=1", "-h", "/tmp", "-U", "postgres", "-d", "nexora_c34_conformance")
	cmd.Stdin = strings.NewReader("SET ROLE nexora_c34_tenant_owner; UPDATE c34_tenant.project_tenants SET tenant_id='other-tenant',revision=revision+1 WHERE organization_id='org-a' AND project_id='project-a';")
	out, e := cmd.CombinedOutput()
	if e == nil || !strings.Contains(string(out), "tenant reassignment denied") {
		t.Fatal("tenant move guard failed")
	}
	if admin(t, "SELECT tenant_id FROM c34_tenant.project_tenants;") != "tenant-a" {
		t.Fatal("tenant changed")
	}
	token, e := parseID([]byte(admin(t, "SELECT encode(token,'hex') FROM c34_runtime.requests WHERE disposition='Issued' ORDER BY token LIMIT 1;")))
	if e != nil || token == (ID{}) {
		t.Fatal("missing preissued fixture")
	}
	intent, _ := EncodeIntent(fixtureIntent())
	before := admin(t, "SELECT count(*) FROM c34_runtime.runs;")
	admin(t, "SET ROLE nexora_c34_tenant_owner; UPDATE c34_tenant.project_tenants SET enabled=false,revision=revision+1 WHERE organization_id='org-a' AND project_id='project-a';")
	result := conn.ExecParams(ctx, "SELECT * FROM c34_runtime.inspect($1,$2,$3,$4,$5)", [][]byte{[]byte("actor-a"), []byte("project-a"), byteParam(token[:]), byteParam(intent), byteParam(gen[:])}, nil, nil, nil).Read()
	admin(t, "SET ROLE nexora_c34_tenant_owner; UPDATE c34_tenant.project_tenants SET enabled=true,revision=revision+1 WHERE organization_id='org-a' AND project_id='project-a';")
	if result.Err == nil {
		t.Fatal("revocation committed before new acceptance was ignored")
	}
	if admin(t, "SELECT count(*) FROM c34_runtime.runs;") != before {
		t.Fatal("revoked acceptance wrote a Run")
	}
	wrong := fixtureIntent()
	wrong.Configuration = "config/other"
	bad, _ := EncodeIntent(wrong)
	result = conn.ExecParams(ctx, "SELECT * FROM c34_runtime.inspect($1,$2,$3,$4,$5)", [][]byte{[]byte("actor-a"), []byte("project-a"), byteParam(token[:]), byteParam(bad), byteParam(gen[:])}, nil, nil, nil).Read()
	if result.Err == nil {
		t.Fatal("pinned configuration silently substituted")
	}
}

// The terminal evidence-failure fixture must remain blocked on a fresh process;
// matching historical witness frames can still be validated without new writes.
func TestLiveRetainedContinuity(t *testing.T) {
	settings, root := liveConfig(t)
	b, e := os.ReadFile(filepath.Join(root, "journal.bin"))
	if e != nil || len(b) < 44 {
		t.Fatal("retained journal unavailable")
	}
	var gen ID
	copy(gen[:], b[8:40])
	w, e := NewWitness(root, gen, false)
	if e != nil {
		t.Fatal(e)
	}
	defer w.Close()
	conn, e := Connect(context.Background(), settings)
	if e != nil {
		t.Fatal(e)
	}
	s, _ := NewSession(conn, w, "actor-a", "project-a")
	defer s.Close()
	if e = s.EnableConformance(context.Background()); !errors.Is(e, ErrContinuity) {
		t.Fatal("expected retained deliberate gap to remain blocked", e)
	}
	rows, e := s.snapshots(context.Background())
	if e != nil {
		t.Fatal(e)
	}
	verified := false
	for _, r := range rows {
		if r.Disposition == 0 {
			continue
		}
		prep, ok := w.prepared(r.Namespace, r.Token)
		if !ok {
			t.Fatal("accepted fixture has no prepare")
		}
		if _, d, e := w.RecordOutcome(r.Namespace, r.Token, r.Outcome, prep.ref); e != nil || d != Durable {
			t.Fatal("historical witness mismatch", e)
		}
		verified = true
		break
	}
	if !verified {
		t.Fatal("no committed fixture")
	}
	after, e := os.ReadFile(filepath.Join(root, "journal.bin"))
	if e != nil || string(after) != string(b) {
		t.Fatal("verification changed retained journal")
	}
}

func TestLiveUnimplementedPolicyRequirementsDenyNewOnly(t *testing.T) {
	settings, root := liveConfig(t)
	b, e := os.ReadFile(filepath.Join(root, "journal.bin"))
	if e != nil || len(b) < 44 {
		t.Fatal("journal unavailable")
	}
	var gen ID
	copy(gen[:], b[8:40])
	ctx := context.Background()
	conn, e := Connect(ctx, settings)
	if e != nil {
		t.Fatal(e)
	}
	defer conn.Close(ctx)
	issued, e := parseID([]byte(admin(t, "SELECT encode(token,'hex') FROM c34_runtime.requests WHERE disposition='Issued' ORDER BY token LIMIT 1;")))
	if e != nil {
		t.Fatal("missing fixture")
	}
	accepted, e := parseID([]byte(admin(t, "SELECT encode(token,'hex') FROM c34_runtime.requests WHERE disposition='Accepted' ORDER BY token LIMIT 1;")))
	if e != nil {
		t.Fatal("missing history")
	}
	intent, _ := EncodeIntent(fixtureIntent())
	for _, field := range []string{"requires_approval", "requires_independent"} {
		admin(t, "SET ROLE nexora_c34_tenant_owner; UPDATE c34_tenant.policy SET "+field+"=true,revision=revision+1 WHERE actor='actor-a';")
		denied := conn.ExecParams(ctx, "SELECT state FROM c34_runtime.inspect($1,$2,$3,$4,$5)", [][]byte{[]byte("actor-a"), []byte("project-a"), byteParam(issued[:]), byteParam(intent), byteParam(gen[:])}, nil, nil, nil).Read()
		history := conn.ExecParams(ctx, "SELECT state FROM c34_runtime.inspect($1,$2,$3,$4,$5)", [][]byte{[]byte("actor-a"), []byte("project-a"), byteParam(accepted[:]), byteParam(intent), byteParam(gen[:])}, nil, nil, nil).Read()
		admin(t, "SET ROLE nexora_c34_tenant_owner; UPDATE c34_tenant.policy SET "+field+"=false,revision=revision+1 WHERE actor='actor-a';")
		if denied.Err == nil || history.Err != nil || len(history.Rows) != 1 || string(history.Rows[0][0]) != "Accepted" {
			t.Fatal("unsupported requirement did not preserve create/read separation", field)
		}
	}
	if admin(t, "SELECT count(*) FROM c34_runtime.requests;") != "1000" {
		t.Fatal("policy denial created extra requests")
	}
}

func TestLiveTransportFaultFreezesSession(t *testing.T) {
	settings, root := liveConfig(t)
	body, e := os.ReadFile(filepath.Join(root, "journal.bin"))
	if e != nil || len(body) < 44 {
		t.Fatal("journal unavailable")
	}
	var gen ID
	copy(gen[:], body[8:40])
	w, e := NewWitness(root, gen, false)
	if e != nil {
		t.Fatal(e)
	}
	defer w.Close()
	for _, fault := range []string{"closed-connection", "canceled-context"} {
		conn, e := Connect(context.Background(), settings)
		if e != nil {
			t.Fatal(e)
		}
		s, _ := NewSession(conn, w, "actor-a", "project-a")
		s.open = true // Controlled unit injection of the pre-fault state; not an authorization path.
		ctx, cancel := context.WithCancel(context.Background())
		if fault == "closed-connection" {
			conn.Close(ctx)
		} else {
			cancel()
		}
		if _, e = s.Issue(ctx); e == nil || s.open {
			t.Fatal("transport fault did not close gate", fault)
		}
		if _, e = s.Issue(context.Background()); e == nil {
			t.Fatal("session reconnected", fault)
		}
		cancel()
		s.Close()
	}
}

func TestLiveProjectIsolationWithinSameNamespace(t *testing.T) {
	settings, root := liveConfig(t)
	b, e := os.ReadFile(filepath.Join(root, "journal.bin"))
	if e != nil || len(b) < 44 {
		t.Fatal("journal unavailable")
	}
	var gen ID
	copy(gen[:], b[8:40])
	ctx := context.Background()
	conn, e := Connect(ctx, settings)
	if e != nil {
		t.Fatal(e)
	}
	defer conn.Close(ctx)
	admin(t, "BEGIN; SET LOCAL ROLE nexora_c34_tenant_owner; INSERT INTO c34_tenant.project_tenants VALUES('org-a','project-b','tenant-a',1,true); INSERT INTO c34_tenant.actors VALUES('actor-b','org-a','project-b','work-a',true,1); INSERT INTO c34_tenant.policy(actor,can_read,can_create,can_reject,revision) VALUES('actor-b',true,true,true,1); COMMIT;")
	result := conn.ExecParams(ctx, "SELECT * FROM c34_runtime.snapshot($1,$2)", [][]byte{[]byte("actor-b"), []byte("project-b")}, nil, nil, nil).Read()
	if result.Err != nil || len(result.Rows) != 0 {
		t.Fatal("other project history exposed")
	}
	token, e := parseID([]byte(admin(t, "SELECT encode(token,'hex') FROM c34_runtime.requests WHERE disposition='Accepted' LIMIT 1;")))
	if e != nil {
		t.Fatal("missing fixture")
	}
	intent, _ := EncodeIntent(Intent{"project-b", "instance-a", "config/1", "task-a", "assignment/1"})
	result = conn.ExecParams(ctx, "SELECT * FROM c34_runtime.inspect($1,$2,$3,$4,$5)", [][]byte{[]byte("actor-b"), []byte("project-b"), byteParam(token[:]), byteParam(intent), byteParam(gen[:])}, nil, nil, nil).Read()
	if result.Err == nil {
		t.Fatal("cross-project token resolved")
	}
	result = conn.ExecParams(ctx, "SELECT c34_runtime.issue($1,$2,$3,$4)", [][]byte{[]byte("actor-b"), []byte("project-b"), byteParam(token[:]), byteParam(gen[:])}, nil, nil, nil).Read()
	if result.Err == nil {
		t.Fatal("cross-project token reused")
	}
	if admin(t, "SELECT count(*) FROM c34_runtime.requests;") != "1000" {
		t.Fatal("isolation test changed ledger")
	}
}

func TestLiveOwnerMutationBoundary(t *testing.T) {
	settings, _ := liveConfig(t)
	ctx := context.Background()
	conn, e := Connect(ctx, settings)
	if e != nil {
		t.Fatal(e)
	}
	defer conn.Close(ctx)
	denied := conn.ExecParams(ctx, "SELECT c34_tenant.set_actor_enabled($1,$2,$3)", [][]byte{[]byte("actor-a"), []byte("1"), []byte("false")}, nil, nil, nil).Read()
	if denied.Err == nil {
		t.Fatal("client invoked owner mutation")
	}
	if admin(t, "SET ROLE nexora_c34_tenant_owner; SELECT c34_tenant.set_actor_enabled('actor-a',1,false);") != "2" {
		t.Fatal("expected actor revision")
	}
	result := conn.ExecParams(ctx, "SELECT c34_runtime.scope_namespace($1,$2)", [][]byte{[]byte("actor-a"), []byte("project-a")}, nil, nil, nil).Read()
	if admin(t, "SET ROLE nexora_c34_tenant_owner; SELECT c34_tenant.set_actor_enabled('actor-a',2,true);") != "3" {
		t.Fatal("expected next actor revision")
	}
	if result.Err == nil {
		t.Fatal("disabled actor was observed as allowed")
	}
}

func TestLiveTransportRejectsUntrustedSettings(t *testing.T) {
	settings, _ := liveConfig(t)
	ctx := context.Background()
	bad := settings
	bad.Password = strings.Repeat("0", 64)
	if conn, e := Connect(ctx, bad); e == nil {
		conn.Close(ctx)
		t.Fatal("wrong test-client password accepted")
	}
	bad = settings
	bad.CASHA256 = strings.Repeat("0", 64)
	if conn, e := Connect(ctx, bad); e == nil {
		conn.Close(ctx)
		t.Fatal("unapproved CA fingerprint accepted")
	}
	t.Setenv("PGSERVICE", "unapproved")
	if conn, e := Connect(ctx, settings); e == nil {
		conn.Close(ctx)
		t.Fatal("ambient service accepted")
	}
}

func TestLiveUnknownTokenDoesNotIssue(t *testing.T) {
	settings, root := liveConfig(t)
	body, e := os.ReadFile(filepath.Join(root, "journal.bin"))
	if e != nil || len(body) < 44 {
		t.Fatal("journal unavailable")
	}
	var gen ID
	copy(gen[:], body[8:40])
	token := testID(253)
	if admin(t, "SELECT count(*) FROM c34_runtime.requests WHERE token=decode('fd"+strings.Repeat("00", 31)+"','hex');") != "0" {
		t.Fatal("unknown-token fixture collision")
	}
	ctx := context.Background()
	conn, e := Connect(ctx, settings)
	if e != nil {
		t.Fatal(e)
	}
	defer conn.Close(ctx)
	intent, _ := EncodeIntent(fixtureIntent())
	r := conn.ExecParams(ctx, "SELECT * FROM c34_runtime.inspect($1,$2,$3,$4,$5)", [][]byte{[]byte("actor-a"), []byte("project-a"), byteParam(token[:]), byteParam(intent), byteParam(gen[:])}, nil, nil, nil).Read()
	if r.Err == nil {
		t.Fatal("unknown token admitted")
	}
	if admin(t, "SELECT count(*) FROM c34_runtime.requests;") != "1000" {
		t.Fatal("unknown token caused implicit issuance")
	}
}
