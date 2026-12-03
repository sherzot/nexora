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
func c35TOCAllowed(text string) error {
	count := 0
	functions := map[string]bool{"c34_tenant.guard_binding": true, "c34_tenant.lp": true, "c34_tenant.lock_scope": true, "c34_tenant.lock_sources": true, "c34_tenant.set_actor_enabled": true, "c34_tenant.set_project_enabled": true, "c34_tenant.set_policy": true, "c34_tenant.set_source_state": true, "c34_runtime.guard_request": true, "c34_runtime.reject_history_change": true, "c34_runtime.scope_namespace": true, "c34_runtime.issue": true, "c34_runtime.inspect": true, "c34_runtime.finish": true, "c34_runtime.snapshot": true}
	tables := map[string]bool{"c34_tenant.project_tenants": true, "c34_tenant.actors": true, "c34_tenant.policy": true, "c34_tenant.sources": true, "c34_runtime.capacity": true, "c34_runtime.requests": true, "c34_runtime.runs": true, "c34_runtime.evidence": true}
	seenFunctions := map[string]bool{}
	seenTables := map[string]bool{}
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
		kind := fields[3]
		if (kind == "ACL" || kind == "COMMENT") && len(fields) > 6 && fields[4] == "-" && fields[5] == "SCHEMA" {
			if fields[6] != "c34_tenant" && fields[6] != "c34_runtime" {
				return ErrFormat
			}
			continue
		}
		if kind == "ENCODING" || kind == "STDSTRINGS" || kind == "SEARCHPATH" {
			continue
		}
		if kind == "SCHEMA" {
			if fields[4] != "-" || fields[5] != "c34_tenant" && fields[5] != "c34_runtime" {
				return ErrFormat
			}
			continue
		}
		if kind != "FUNCTION" && kind != "TABLE" && kind != "CONSTRAINT" && kind != "FK" && kind != "TRIGGER" && kind != "ACL" && kind != "DEFAULT" && kind != "COMMENT" {
			return ErrFormat
		}
		schemaIndex := 4
		if kind == "FK" || kind == "DEFAULT" || kind == "TABLE" && fields[4] == "DATA" {
			schemaIndex = 5
		}
		if len(fields) <= schemaIndex+1 || fields[schemaIndex] != "c34_tenant" && fields[schemaIndex] != "c34_runtime" {
			return ErrFormat
		}
		schema := fields[schemaIndex]
		name := fields[schemaIndex+1]
		if kind == "FUNCTION" {
			fn := schema + "." + strings.SplitN(name, "(", 2)[0]
			if !functions[fn] || seenFunctions[fn] {
				return ErrFormat
			}
			seenFunctions[fn] = true
		}
		if kind == "TABLE" && fields[4] != "DATA" {
			key := schema + "." + name
			if !tables[key] || seenTables[key] {
				return ErrFormat
			}
			seenTables[key] = true
		}
	}
	if len(seenFunctions) != len(functions) || len(seenTables) != len(tables) {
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
	for _, s := range []string{"1; 0 0 EXTENSION - unapproved postgres\n", "1; 0 0 TABLE public unsafe postgres\n", "1; 0 0 FUNCTION c34_runtime unexpected() postgres\n", strings.Repeat("1; 0 0 ENCODING - ENCODING -\n", 1001)} {
		if c35TOCAllowed(s) == nil {
			t.Fatal("unapproved archive accepted")
		}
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
