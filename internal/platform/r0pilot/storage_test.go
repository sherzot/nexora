package r0pilot

import (
	"bytes"
	"context"
	"github.com/sherzot/nexora/internal/admission"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

func TestLiveC38RoleReadAfterPrivilegeCorrection(t *testing.T) {
	root := os.Getenv("NEXORA_C38_LIVE_ROOT")
	if root == "" || os.Getenv("NEXORA_C38_ROLE_READCHECK") != "1" {
		t.Skip("explicit current-role check required")
	}
	requireLiveManifest(t, root)
	public := observe(t, testDB, `SELECT count(*) FROM pg_proc p JOIN pg_namespace n ON n.oid=p.pronamespace CROSS JOIN LATERAL aclexplode(COALESCE(p.proacl,acldefault('f',p.proowner))) a WHERE n.nspname LIKE 'r0_%' AND a.grantee=0 AND a.privilege_type='EXECUTE';`)
	if public != "0" {
		t.Fatal("PUBLIC execute remains", public)
	}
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
	defer p.Close()
	var token string
	for _, v := range p.j.entries {
		if v.Kind == "outcome" && v.Disposition == "Accepted" {
			token = v.Token
		}
	}
	intent := admission.Intent{Project: "project_r0_pilot_01", Instance: "instance_created_only_01", Configuration: "configuration/r0-pilot/1", Task: "task_record_created_only_01", Assignment: "assignment/r0-pilot/1"}
	result, e := p.Handle(context.Background(), account, Request{Version: 1, Operation: "lookup", Token: token, Intent: intent})
	if e != nil || result.Record.IsZero() {
		t.Fatal("current restricted READ failed", e)
	}
	c, e := connect(context.Background(), s)
	if e != nil {
		t.Fatal(e)
	}
	defer closeConnection(c)
	if _, e = query(context.Background(), c, "SELECT * FROM r0_runtime.runs"); e == nil {
		t.Fatal("direct table READ allowed")
	}
	if _, e = query(context.Background(), c, "UPDATE r0_runtime.capacity SET slots=0,reserved_bytes=0"); e == nil {
		t.Fatal("direct DML allowed")
	}
}

// Additional checks continue the preserved test fixture; no old rows, journals,
// failed outcomes, containers or databases are deleted or reset.
func TestLiveC38StoreCapacityAndReadRevocation(t *testing.T) {
	root := os.Getenv("NEXORA_C38_LIVE_ROOT")
	if root == "" || os.Getenv("NEXORA_C38_ADDITIONAL_CHECKS") != "1" {
		t.Skip("explicit preserved fixture checks required")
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
	// Explicit TEST-ONLY enrollment of the legacy fixture created before store-ID
	// enforcement: prove all retained request outcomes first, preserve its bytes,
	// and bind the exact existing store. Production cannot enroll nonempty history.
	j, e := openJournal(s.StateRoot)
	if e != nil {
		t.Fatal(e)
	}
	if j.store != "" {
		j.close()
		t.Fatal("fixture already enrolled; no retry/reset")
	}
	c, e := connect(context.Background(), s)
	if e != nil {
		j.close()
		t.Fatal(e)
	}
	if e = (&Pilot{j: j}).continuity(context.Background(), c, account, "project_r0_pilot_01", ""); e != nil {
		closeConnection(c)
		j.close()
		t.Fatal(e)
	}
	closeConnection(c)
	j.close()
	id, e := entropy(32)
	if e != nil {
		t.Fatal(e)
	}
	if e = exclusive(filepath.Join(s.StateRoot, "store-id"), []byte(id)); e != nil {
		t.Fatal(e)
	}
	observe(t, testDB, "INSERT INTO r0_runtime.custody_binding VALUES(true,'"+id+"');")
	p, e := NewPilot(s)
	if e != nil {
		t.Fatal(e)
	}
	defer p.Close()
	intent := admission.Intent{Project: "project_r0_pilot_01", Instance: "instance_created_only_01", Configuration: "configuration/r0-pilot/1", Task: "task_record_created_only_01", Assignment: "assignment/r0-pilot/1"}
	var accepted string
	for _, v := range p.j.entries {
		if v.Kind == "outcome" && v.Disposition == "Accepted" {
			accepted = v.Token
		}
	}
	request := func(op, token string) Request {
		return Request{Version: 1, Operation: op, Token: token, Intent: intent}
	}
	if _, e = p.Handle(context.Background(), account, request("lookup", accepted)); e != nil {
		t.Fatal("bound history unreadable", e)
	}
	foreign := s
	foreign.StateRoot = filepath.Join(root, "foreign-store")
	if e = os.Mkdir(foreign.StateRoot, 0700); e != nil {
		t.Fatal(e)
	}
	if e = InitializeState(foreign.StateRoot); e != nil {
		t.Fatal(e)
	}
	q, e := NewPilot(foreign)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = q.Handle(context.Background(), account, request("issue", "")); e != admission.ErrContinuity {
		q.Close()
		t.Fatal("foreign store admitted", e)
	}
	foreignAdmin := admin
	foreignAdmin.StateRoot = foreign.StateRoot
	if _, e = OpenAdmin(context.Background(), foreignAdmin, q.Generation()); e != admission.ErrContinuity {
		q.Close()
		t.Fatal("foreign store rebound nonempty history", e)
	}
	q.Close()
	// Valid older local journal/checkpoint prefix, SAME store identity, current DB:
	// the scoped request inventory must detect an entirely missing later token.
	prefixRoot := filepath.Join(root, "older-prefix-store")
	if e = os.Mkdir(prefixRoot, 0700); e != nil {
		t.Fatal(e)
	}
	if e = os.Mkdir(filepath.Join(prefixRoot, "checkpoints"), 0700); e != nil {
		t.Fatal(e)
	}
	b, e := os.ReadFile(filepath.Join(s.StateRoot, "journal"))
	if e != nil {
		t.Fatal(e)
	}
	lines := bytes.Split(bytes.TrimSuffix(b, []byte("\n")), []byte("\n"))
	n := 0
	for index, v := range p.j.entries {
		if v.Kind == "outcome" && v.Disposition == "Accepted" {
			n = index + 1
			break
		}
	}
	if n == 0 {
		t.Fatal("older prefix unavailable")
	}
	if e = exclusive(filepath.Join(prefixRoot, "journal"), append(bytes.Join(lines[:n], []byte("\n")), '\n')); e != nil {
		t.Fatal(e)
	}
	if e = exclusive(filepath.Join(prefixRoot, "store-id"), []byte(id)); e != nil {
		t.Fatal(e)
	}
	for sequence := 0; sequence <= n; sequence++ {
		name := checkpointName(uint64(sequence))
		data, e := os.ReadFile(filepath.Join(s.StateRoot, "checkpoints", name))
		if e != nil {
			t.Fatal(e)
		}
		if e = exclusive(filepath.Join(prefixRoot, "checkpoints", name), data); e != nil {
			t.Fatal(e)
		}
	}
	old := s
	old.StateRoot = prefixRoot
	q, e = NewPilot(old)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = q.Handle(context.Background(), account, request("issue", "")); e != admission.ErrContinuity {
		q.Close()
		t.Fatal("valid older journal prefix admitted", e)
	}
	q.Close()
	if _, e = OpenAdmin(context.Background(), admin, p.Generation()); e != nil {
		t.Fatal(e)
	}
	before := len(p.j.entries)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, e = p.Handle(ctx, account, request("issue", "")); e != context.Canceled || len(p.j.entries) != before {
		t.Fatal("canceled operation mutated owner/witness", e)
	}
	slots := observe(t, testDB, "SELECT slots FROM r0_runtime.capacity;")
	count, e := strconv.Atoi(slots)
	if e != nil || count != 3 {
		t.Fatal("unexpected preserved request count", slots, e)
	}
	observe(t, testDB, "UPDATE r0_runtime.capacity SET slots=1000,reserved_bytes=65536000;")
	if _, e = p.Handle(context.Background(), account, request("issue", "")); e == nil {
		t.Fatal("capacity limit bypassed")
	}
	if observe(t, testDB, "SELECT count(*) FROM r0_runtime.requests;") != "3" {
		t.Fatal("capacity overrun")
	}
	// This prescribed test-counter transition retains every real request/outcome.
	observe(t, testDB, "UPDATE r0_runtime.capacity SET slots="+slots+",reserved_bytes="+strconv.Itoa(count*65536)+";")
	observe(t, testDB, "SELECT r0_security.set_policy(4,false,false,false,true,false,false);")
	if _, e = p.Handle(context.Background(), account, request("lookup", accepted)); e != admission.ErrDenied {
		t.Fatal("revoked READ exposed history", e)
	}
	observe(t, testDB, "SELECT r0_security.set_policy(5,true,true,true,true,false,false);")
	if _, e = p.Handle(context.Background(), account, request("issue", "")); e == nil {
		t.Fatal("policy revision change silently reopened session")
	}
	result := "store binding, foreign store, valid-prefix rollback, canceled-before-port, capacity refusal, READ revocation and policy-currentness: PASS\n"
	if e = exclusive(filepath.Join(root, "additional-boundary-results.txt"), []byte(strings.TrimSpace(result)+"\n")); e != nil {
		t.Fatal(e)
	}
}
