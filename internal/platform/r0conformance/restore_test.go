package r0conformance

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"github.com/jackc/pgx/v5/pgconn"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

const c35Container = "nexora-postgres-r0-1"

func c35Admin(t *testing.T, target c35Target, sql string) string {
	t.Helper()
	db, e := target.database()
	if e != nil {
		t.Fatal("invalid C35 target")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "docker", "exec", "-i", "--user", "postgres", c35Container, "psql", "-XqAt", "-v", "ON_ERROR_STOP=1", "-h", "/tmp", "-U", "postgres", "-d", db)
	cmd.Stdin = strings.NewReader(sql)
	out, e := cmd.CombinedOutput()
	if e != nil {
		t.Fatal("fixed-target C35 administration failed")
	}
	return strings.TrimSpace(string(out))
}

type c35BoundedWriter struct {
	w         io.Writer
	remaining int64
}

func (w *c35BoundedWriter) Write(b []byte) (int, error) {
	if int64(len(b)) > w.remaining {
		return 0, ErrFormat
	}
	n, e := w.w.Write(b)
	w.remaining -= int64(n)
	return n, e
}
func c35Dump(t *testing.T, root string) (string, ID) {
	t.Helper()
	path := filepath.Join(root, "checkpoint.dump")
	f, e := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if e != nil {
		t.Fatal("fresh archive collision")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, "docker", "exec", "--user", "postgres", c35Container, "pg_dump", "--format=custom", "--no-password", "--schema=c34_tenant", "--schema=c34_runtime", "--host=/tmp", "--username=postgres", "--dbname=nexora_c35_conformance")
	var diagnostic bytes.Buffer
	cmd.Stdout = &c35BoundedWriter{f, 64 * 1024 * 1024}
	cmd.Stderr = &c35BoundedWriter{&diagnostic, 65536}
	runErr := cmd.Run()
	syncErr := f.Sync()
	closeErr := f.Close()
	if runErr != nil || syncErr != nil || closeErr != nil {
		t.Fatal("bounded C35 dump failed; preserve bytes")
	}
	if e = syncDirectory(root); e != nil {
		t.Fatal("archive directory sync failed")
	}
	b, e := os.ReadFile(path)
	if e != nil || len(b) == 0 || len(b) > 64*1024*1024 {
		t.Fatal("archive size rejected")
	}
	hash := sha256.Sum256(b)
	if e = c35PrivateWrite(filepath.Join(root, "checkpoint.sha256"), []byte(hex.EncodeToString(hash[:])+"\n")); e != nil {
		t.Fatal(e)
	}
	return path, hash
}

// Reviewed identities from the pinned PostgreSQL17 C35 schema. Dump IDs and
// catalog/object OIDs vary between fresh databases; descriptors must not vary.
// This gates object identity, not SQL bodies or ACL contents: the separately
// reviewed source and pinned archive bytes remain required before restore.
const c35TOCDescriptors = `SCHEMA - c34_runtime nexora_c35_runtime_owner
ACL - SCHEMA c34_runtime nexora_c35_runtime_owner
SCHEMA - c34_tenant nexora_c35_tenant_owner
ACL - SCHEMA c34_tenant nexora_c35_tenant_owner
FUNCTION c34_runtime finish(text, text, bytea, bytea, bytea, bytea, bytea, bigint, bytea) nexora_c35_runtime_owner
ACL c34_runtime FUNCTION finish(a text, p text, t bytea, i bytea, g bytea, rid bytea, eid bytea, seq bigint, prep bytea) nexora_c35_runtime_owner
FUNCTION c34_runtime guard_request() nexora_c35_runtime_owner
ACL c34_runtime FUNCTION guard_request() nexora_c35_runtime_owner
FUNCTION c34_runtime inspect(text, text, bytea, bytea, bytea) nexora_c35_runtime_owner
ACL c34_runtime FUNCTION inspect(a text, p text, t bytea, i bytea, g bytea) nexora_c35_runtime_owner
FUNCTION c34_runtime issue(text, text, bytea, bytea) nexora_c35_runtime_owner
ACL c34_runtime FUNCTION issue(a text, p text, t bytea, g bytea) nexora_c35_runtime_owner
FUNCTION c34_runtime reject_history_change() nexora_c35_runtime_owner
ACL c34_runtime FUNCTION reject_history_change() nexora_c35_runtime_owner
FUNCTION c34_runtime scope_namespace(text, text) nexora_c35_runtime_owner
ACL c34_runtime FUNCTION scope_namespace(a text, p text) nexora_c35_runtime_owner
FUNCTION c34_runtime snapshot(text, text) nexora_c35_runtime_owner
ACL c34_runtime FUNCTION snapshot(a text, p text) nexora_c35_runtime_owner
FUNCTION c34_tenant guard_binding() nexora_c35_tenant_owner
ACL c34_tenant FUNCTION guard_binding() nexora_c35_tenant_owner
FUNCTION c34_tenant lock_scope(text, text) nexora_c35_tenant_owner
ACL c34_tenant FUNCTION lock_scope(a text, p text) nexora_c35_tenant_owner
TABLE c34_tenant sources nexora_c35_tenant_owner
FUNCTION c34_tenant lock_sources(text) nexora_c35_tenant_owner
ACL c34_tenant FUNCTION lock_sources(p text) nexora_c35_tenant_owner
FUNCTION c34_tenant lp(text) nexora_c35_tenant_owner
ACL c34_tenant FUNCTION lp(v text) nexora_c35_tenant_owner
FUNCTION c34_tenant set_actor_enabled(text, bigint, boolean) nexora_c35_tenant_owner
ACL c34_tenant FUNCTION set_actor_enabled(a text, expected bigint, value boolean) nexora_c35_tenant_owner
FUNCTION c34_tenant set_policy(text, bigint, boolean, boolean, boolean, boolean, boolean) nexora_c35_tenant_owner
ACL c34_tenant FUNCTION set_policy(a text, expected bigint, r boolean, c boolean, reject_allowed boolean, approval_required boolean, independent_required boolean) nexora_c35_tenant_owner
FUNCTION c34_tenant set_project_enabled(text, text, bigint, boolean) nexora_c35_tenant_owner
ACL c34_tenant FUNCTION set_project_enabled(org text, p text, expected bigint, value boolean) nexora_c35_tenant_owner
FUNCTION c34_tenant set_source_state(text, text, text, boolean, boolean) nexora_c35_tenant_owner
ACL c34_tenant FUNCTION set_source_state(p text, expected_config text, expected_assignment text, value boolean, evidence_failure boolean) nexora_c35_tenant_owner
TABLE c34_runtime capacity nexora_c35_runtime_owner
TABLE c34_runtime evidence nexora_c35_runtime_owner
TABLE c34_runtime requests nexora_c35_runtime_owner
TABLE c34_runtime runs nexora_c35_runtime_owner
TABLE c34_tenant actors nexora_c35_tenant_owner
TABLE c34_tenant policy nexora_c35_tenant_owner
TABLE c34_tenant project_tenants nexora_c35_tenant_owner
TABLE DATA c34_runtime capacity nexora_c35_runtime_owner
TABLE DATA c34_runtime evidence nexora_c35_runtime_owner
TABLE DATA c34_runtime requests nexora_c35_runtime_owner
TABLE DATA c34_runtime runs nexora_c35_runtime_owner
TABLE DATA c34_tenant actors nexora_c35_tenant_owner
TABLE DATA c34_tenant policy nexora_c35_tenant_owner
TABLE DATA c34_tenant project_tenants nexora_c35_tenant_owner
TABLE DATA c34_tenant sources nexora_c35_tenant_owner
CONSTRAINT c34_runtime capacity capacity_pkey nexora_c35_runtime_owner
CONSTRAINT c34_runtime evidence evidence_namespace_token_evidence_id_key nexora_c35_runtime_owner
CONSTRAINT c34_runtime evidence evidence_namespace_token_key nexora_c35_runtime_owner
CONSTRAINT c34_runtime evidence evidence_pkey nexora_c35_runtime_owner
CONSTRAINT c34_runtime requests requests_pkey nexora_c35_runtime_owner
CONSTRAINT c34_runtime runs runs_namespace_token_key nexora_c35_runtime_owner
CONSTRAINT c34_runtime runs runs_namespace_token_run_id_key nexora_c35_runtime_owner
CONSTRAINT c34_runtime runs runs_pkey nexora_c35_runtime_owner
CONSTRAINT c34_tenant actors actors_pkey nexora_c35_tenant_owner
CONSTRAINT c34_tenant policy policy_pkey nexora_c35_tenant_owner
CONSTRAINT c34_tenant project_tenants project_tenants_pkey nexora_c35_tenant_owner
CONSTRAINT c34_tenant sources sources_pkey nexora_c35_tenant_owner
TRIGGER c34_runtime evidence immutable_evidence nexora_c35_runtime_owner
TRIGGER c34_runtime requests immutable_request nexora_c35_runtime_owner
TRIGGER c34_runtime runs immutable_run nexora_c35_runtime_owner
TRIGGER c34_tenant project_tenants immutable_binding nexora_c35_tenant_owner
FK CONSTRAINT c34_runtime requests accepted_run_binding nexora_c35_runtime_owner
FK CONSTRAINT c34_runtime evidence evidence_namespace_token_fkey nexora_c35_runtime_owner
FK CONSTRAINT c34_runtime evidence evidence_namespace_token_run_id_fkey nexora_c35_runtime_owner
FK CONSTRAINT c34_runtime requests final_evidence_binding nexora_c35_runtime_owner
FK CONSTRAINT c34_runtime runs run_evidence_binding nexora_c35_runtime_owner
FK CONSTRAINT c34_runtime runs runs_namespace_token_fkey nexora_c35_runtime_owner
FK CONSTRAINT c34_tenant policy policy_actor_fkey nexora_c35_tenant_owner`

func c35TOCAllowed(text string) error {
	if len(text) > 4*1024*1024 {
		return ErrFormat
	}
	expected := map[string]bool{}
	for _, descriptor := range strings.Split(c35TOCDescriptors, "\n") {
		expected[descriptor] = false
	}
	ids := map[uint64]bool{}
	count := 0
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, ";") {
			continue
		}
		count++
		if count > 1000 {
			return ErrFormat
		}
		fields := strings.Fields(line)
		if len(fields) < 6 || !strings.HasSuffix(fields[0], ";") {
			return ErrFormat
		}
		id, e := strconv.ParseUint(strings.TrimSuffix(fields[0], ";"), 10, 32)
		if e != nil || id == 0 || ids[id] {
			return ErrFormat
		}
		ids[id] = true
		for _, value := range fields[1:3] {
			if _, e := strconv.ParseUint(value, 10, 32); e != nil {
				return ErrFormat
			}
		}
		descriptor := strings.Join(fields[3:], " ")
		seen, approved := expected[descriptor]
		if !approved || seen {
			return ErrFormat
		}
		expected[descriptor] = true
	}
	if count != len(expected) {
		return ErrFormat
	}
	return nil
}
func c35InspectArchive(t *testing.T, path, root string, expected ID) {
	t.Helper()
	b, e := os.ReadFile(path)
	if e != nil || sha256.Sum256(b) != expected {
		t.Fatal("archive integrity mismatch")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	f, e := os.Open(path)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	cmd := exec.CommandContext(ctx, "docker", "exec", "-i", "--user", "postgres", c35Container, "pg_restore", "--list")
	cmd.Stdin = f
	var output, diagnostic bytes.Buffer
	cmd.Stdout = &c35BoundedWriter{&output, 4 * 1024 * 1024}
	cmd.Stderr = &c35BoundedWriter{&diagnostic, 65536}
	if e = cmd.Run(); e != nil {
		t.Fatal("archive TOC unavailable")
	}
	if e = c35PrivateWrite(filepath.Join(root, "checkpoint.toc"), output.Bytes()); e != nil {
		t.Fatal(e)
	}
	if e = c35TOCAllowed(output.String()); e != nil {
		t.Fatal("archive TOC rejected; do not restore")
	}
}
func c35Restore(t *testing.T, path string, expected ID) {
	t.Helper()
	if c35Admin(t, c35Restored, "SELECT count(*) FROM pg_namespace WHERE nspname IN ('c34_tenant','c34_runtime');") != "0" {
		t.Fatal("restore target not fresh")
	}
	b, e := os.ReadFile(path)
	if e != nil || sha256.Sum256(b) != expected {
		t.Fatal("archive bytes changed")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	f, e := os.Open(path)
	if e != nil {
		t.Fatal(e)
	}
	defer f.Close()
	cmd := exec.CommandContext(ctx, "docker", "exec", "-i", "--user", "postgres", c35Container, "pg_restore", "--exit-on-error", "--single-transaction", "--no-password", "--host=/tmp", "--username=postgres", "--dbname=nexora_c35_restored")
	cmd.Stdin = f
	var diagnostic bytes.Buffer
	cmd.Stdout = &c35BoundedWriter{&diagnostic, 65536}
	cmd.Stderr = &c35BoundedWriter{&diagnostic, 65536}
	if e = cmd.Run(); e != nil {
		t.Fatal("fixed-target logical restore failed; preserve target and archive")
	}
}
func c35ObjectIdentity(t *testing.T, target c35Target) string {
	return c35Admin(t, target, `SELECT n.nspname||'.'||p.proname||'|'||pg_get_userbyid(p.proowner)||'|'||encode(sha256(convert_to(p.prosrc,'UTF8')),'hex')||'|'||coalesce(p.proacl::text,'') FROM pg_proc p JOIN pg_namespace n ON n.oid=p.pronamespace WHERE n.nspname IN ('c34_tenant','c34_runtime') ORDER BY n.nspname,p.proname;`)
}
func TestC35ArchiveRejectsUnexpectedObjects(t *testing.T) {
	// Start from a COMPLETE valid TOC: rejection must be caused by the mutation,
	// never by missing unrelated required objects.
	lines := strings.Split(c35TOCDescriptors, "\n")
	valid := "; synthetic numeric IDs; reviewed object descriptors\n"
	for i, line := range lines {
		valid += strconv.Itoa(i+1) + "; 0 100 " + line + "\n"
	}
	if e := c35TOCAllowed(valid); e != nil {
		t.Fatal("complete approved TOC rejected", e)
	}
	cases := map[string]string{
		"extension":           valid + "9000; 0 0 EXTENSION - unapproved postgres\n",
		"unknown-trigger":     valid + "9000; 2620 123 TRIGGER c34_runtime requests unexpected_trigger nexora_c35_runtime_owner\n",
		"unknown-data-target": valid + "9000; 0 123 TABLE DATA c34_runtime not_reviewed nexora_c35_runtime_owner\n",
		"function-signature":  strings.Replace(valid, "guard_request() nexora_c35_runtime_owner", "guard_request(integer) nexora_c35_runtime_owner", 1),
		"wrong-owner":         strings.Replace(valid, "SCHEMA - c34_runtime nexora_c35_runtime_owner", "SCHEMA - c34_runtime postgres", 1),
		"wrong-trigger-table": strings.Replace(valid, "TRIGGER c34_runtime evidence immutable_evidence", "TRIGGER c34_runtime requests immutable_evidence", 1),
		"wrong-fk-table":      strings.Replace(valid, "FK CONSTRAINT c34_runtime requests accepted_run_binding", "FK CONSTRAINT c34_runtime runs accepted_run_binding", 1),
		"unknown-acl":         valid + "9000; 0 0 ACL c34_runtime TABLE not_reviewed nexora_c35_runtime_owner\n",
		"unknown-default":     valid + "9000; 0 0 DEFAULT ACL c34_runtime postgres postgres\n",
		"unknown-comment":     valid + "9000; 0 0 COMMENT c34_runtime TABLE requests nexora_c35_runtime_owner\n",
		"missing-object":      strings.Replace(valid, "1; 0 100 "+lines[0]+"\n", "", 1),
		"duplicate-object":    valid + "9000; 0 100 " + lines[0] + "\n",
		"duplicate-id":        strings.Replace(valid, "2; 0 100 ", "1; 0 100 ", 1),
		"invalid-id":          strings.Replace(valid, "1; 0 100 ", "bad; 0 100 ", 1),
		"invalid-oid":         strings.Replace(valid, "1; 0 100 ", "1; x 100 ", 1),
		"wrong-schema":        strings.Replace(valid, "SCHEMA - c34_runtime", "SCHEMA - public", 1),
		"entry-limit":         valid + strings.Repeat("9000; 0 0 ENCODING - ENCODING -\n", 1001),
	}
	for name, changed := range cases {
		t.Run(name, func(t *testing.T) {
			if c35TOCAllowed(changed) == nil {
				t.Fatal("unapproved TOC accepted")
			}
		})
	}
	// Ordering and fresh database OIDs are not part of the object contract.
	reordered := ""
	for i := len(lines) - 1; i >= 0; i-- {
		reordered += strconv.Itoa(i+200) + "; 1255 99999 " + lines[i] + "\n"
	}
	if e := c35TOCAllowed(reordered); e != nil {
		t.Fatal("new numeric IDs/order rejected", e)
	}
	var b bytes.Buffer
	w := c35BoundedWriter{&b, 3}
	if _, e := w.Write([]byte("four")); e == nil || b.Len() != 0 {
		t.Fatal("size cap bypassed")
	}
	if _, e := c35Target(99).database(); e == nil {
		t.Fatal("arbitrary restore target")
	}
}
func TestC35LiveLogicalRestoreContinuity(t *testing.T) {
	settings := c35Config(t)
	ctx := context.Background()
	root := filepath.Join(settings.EvidenceRoot, "restore-check")
	if e := os.Mkdir(root, 0700); e != nil {
		t.Fatal("fresh restore witness collision")
	}
	gen, e := randomID()
	if e != nil {
		t.Fatal(e)
	}
	w, e := NewWitness(root, gen, true)
	if e != nil {
		t.Fatal(e)
	}
	defer w.Close()
	conn, e := c35Connect(ctx, settings.Transport, c35Source)
	if e != nil {
		t.Fatal("source TLS connect failed")
	}
	session, _ := NewSession(conn, w, "restore-check", "project-a")
	defer session.Close()
	if e = session.EnableConformance(ctx); e != nil {
		t.Fatal(e)
	}
	token, e := session.Issue(ctx)
	if e != nil {
		t.Fatal(e)
	}
	rows, e := session.snapshots(ctx)
	if e != nil || len(rows) != 1 || rows[0].Disposition != 0 {
		t.Fatal("pre-accept checkpoint not established")
	}
	checkpoint := c35Admin(t, c35Source, "SELECT current_database()||'|'||oid::text FROM pg_database WHERE datname=current_database();")
	sourceObjects := c35ObjectIdentity(t, c35Source)
	checkpointRuns := c35Admin(t, c35Source, "SELECT count(*) FROM c34_runtime.runs;")
	path, digest := c35Dump(t, root)
	c35InspectArchive(t, path, root, digest)
	accepted, e := session.Admit(ctx, token, fixtureIntent())
	if e != nil || accepted.Disposition != 1 {
		t.Fatal("source acceptance failed")
	}
	journal, e := os.ReadFile(filepath.Join(root, "journal.bin"))
	if e != nil {
		t.Fatal(e)
	}
	wHash := sha256.Sum256(journal)
	c35Restore(t, path, digest)
	if restoredObjects := c35ObjectIdentity(t, c35Restored); restoredObjects != sourceObjects {
		t.Fatal("restored function ownership/body/ACL mismatch")
	}
	restoredConn, e := c35Connect(ctx, settings.Transport, c35Restored)
	if e != nil {
		t.Fatal("restored restricted TLS connect failed")
	}
	restored, _ := NewSession(restoredConn, w, "restore-check", "project-a")
	defer restored.Close()
	older, e := restored.snapshots(ctx)
	if e != nil || len(older) != 1 || older[0].Token != token || older[0].Disposition != 0 || older[0].Outcome.Run != (ID{}) {
		t.Fatal("archive did not restore the older actual DB state")
	}
	if e = restored.EnableConformance(ctx); !errors.Is(e, ErrContinuity) || restored.open {
		t.Fatal("older DB auto-enabled")
	}
	if _, e = restored.Issue(ctx); e == nil {
		t.Fatal("restored session issued a replacement")
	}
	if _, e = restored.Admit(ctx, token, fixtureIntent()); e == nil {
		t.Fatal("restored session replayed creation")
	}
	after, e := os.ReadFile(filepath.Join(root, "journal.bin"))
	if e != nil || sha256.Sum256(after) != wHash {
		t.Fatal("witness rolled back or reconstructed")
	}
	latest, e := session.snapshots(ctx)
	if e != nil || len(latest) != 1 || latest[0].Outcome.Run != accepted.Run || latest[0].Disposition != 1 {
		t.Fatal("restore changed source DB")
	}
	result := struct {
		SourceCheckpoint                                                                    string
		ArchiveSHA256                                                                       string
		WitnessSHA256                                                                       string
		SourceAccepted, RestoreIssued, ContinuityBlocked, WitnessUnchanged, SourceUnchanged bool
		RestoredRows                                                                        int
	}{checkpoint, hex.EncodeToString(digest[:]), hex.EncodeToString(wHash[:]), true, true, true, true, true, len(older)}
	data, e := json.MarshalIndent(result, "", "  ")
	if e != nil {
		t.Fatal(e)
	}
	if e = c35PrivateWrite(filepath.Join(root, "restore-result.json"), data); e != nil {
		t.Fatal(e)
	}
	t.Log("actual logical restore detected; source accepted, restored Issued, latest witness unchanged")
	if c35Admin(t, c35Restored, "SELECT count(*) FROM c34_runtime.runs;") != checkpointRuns {
		t.Fatal("restored row count differs from real checkpoint")
	}
	for _, connection := range []*pgconn.PgConn{conn, restoredConn} {
		for _, sql := range []string{"SELECT * FROM c34_runtime.requests", "UPDATE c34_tenant.project_tenants SET enabled=true", "SET ROLE nexora_c35_runtime_owner"} {
			r := connection.ExecParams(ctx, sql, nil, nil, nil, nil).Read()
			if r.Err == nil {
				t.Fatal("restored/source role boundary weakened")
			}
		}
	}
}
