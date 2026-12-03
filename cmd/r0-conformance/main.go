// Command r0-conformance runs a synthetic, non-operational protocol fixture only.
package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"github.com/sherzot/nexora/internal/platform/r0conformance"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"syscall"
	"time"
)

type privateSettings struct {
	Transport   r0conformance.Settings
	WitnessRoot string
}

func main() { os.Exit(run()) }
func run() int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return execute(ctx, os.Args[1:], os.Stdout, os.Stderr, load, check)
}
func execute(ctx context.Context, args []string, out, diagnostic io.Writer, read func(string) (privateSettings, error), verify func(context.Context, privateSettings) error) int {
	if len(args) == 1 && args[0] == "--help" {
		_, e := fmt.Fprintln(out, "Usage: r0-conformance /absolute/private-test-settings.json\nSynthetic fixture ONLY: fresh C34 test DB and private witness. No NEXORA Run/model/Tool execution.")
		if e != nil {
			return 1
		}
		return 0
	}
	if len(args) != 1 || !filepath.IsAbs(args[0]) || runtime.GOOS != "darwin" || runtime.GOARCH != "arm64" {
		fmt.Fprintln(diagnostic, "r0-conformance: private Darwin ARM64 test settings required")
		return 2
	}
	if ctx == nil || ctx.Err() != nil {
		fmt.Fprintln(diagnostic, "r0-conformance: canceled")
		return 1
	}
	settings, e := read(args[0])
	if e != nil {
		fmt.Fprintln(diagnostic, "r0-conformance: settings rejected")
		return 2
	}
	bounded, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	if e = verify(bounded, settings); e != nil {
		fmt.Fprintln(diagnostic, "r0-conformance: synthetic verification failed; preserve evidence")
		return 1
	}
	_, e = fmt.Fprintln(out, "PASS: synthetic Created fixture and durable local witness. Not operational admission or independent custody.")
	if e != nil {
		return 1
	}
	return 0
}
func check(ctx context.Context, s privateSettings) (err error) {
	conn, e := r0conformance.Connect(ctx, s.Transport)
	if e != nil {
		return e
	}
	defer func() {
		c, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		err = errors.Join(err, conn.Close(c))
	}()
	var gen r0conformance.ID
	if _, e = rand.Read(gen[:]); e != nil {
		return e
	}
	w, e := r0conformance.NewWitness(s.WitnessRoot, gen, true)
	if e != nil {
		return e
	}
	defer func() { err = errors.Join(err, w.Close()) }()
	session, e := r0conformance.NewSession(conn, w, "actor-a", "project-a")
	if e != nil {
		return e
	}
	if e = session.EnableConformance(ctx); e != nil {
		return e
	}
	token, e := session.Issue(ctx)
	if e != nil {
		return e
	}
	result, e := session.Admit(ctx, token, r0conformance.Intent{Project: "project-a", Instance: "instance-a", Configuration: "config/1", Task: "task-a", Assignment: "assignment/1"})
	if e != nil || result.Disposition != 1 {
		return r0conformance.ErrUnavailable
	}
	return nil
}

func load(name string) (privateSettings, error) {
	bad := privateSettings{}
	canonical, e := filepath.EvalSymlinks(name)
	if e != nil || canonical != name || filepath.Clean(name) != name {
		return bad, r0conformance.ErrFormat
	}
	before, e := os.Lstat(name)
	if e != nil || !before.Mode().IsRegular() || before.Mode().Perm() != 0600 || before.Size() > 16384 {
		return bad, r0conformance.ErrFormat
	}
	owner, ok := before.Sys().(*syscall.Stat_t)
	if !ok || owner.Uid != uint32(os.Geteuid()) {
		return bad, r0conformance.ErrFormat
	}
	file, e := os.Open(name)
	if e != nil {
		return bad, r0conformance.ErrFormat
	}
	defer file.Close()
	after, e := file.Stat()
	if e != nil || !os.SameFile(before, after) || after.Mode().Perm() != 0600 {
		return bad, r0conformance.ErrFormat
	}
	body, e := io.ReadAll(io.LimitReader(file, 16385))
	if e != nil || len(body) > 16384 {
		return bad, r0conformance.ErrFormat
	}
	decoder := json.NewDecoder(bytes.NewReader(body))
	start, e := decoder.Token()
	if e != nil || start != json.Delim('{') {
		return bad, r0conformance.ErrFormat
	}
	var s privateSettings
	seen := map[string]bool{}
	for decoder.More() {
		token, e := decoder.Token()
		key, ok := token.(string)
		if e != nil || !ok || seen[key] {
			return bad, r0conformance.ErrFormat
		}
		seen[key] = true
		switch key {
		case "witness_root":
			e = decoder.Decode(&s.WitnessRoot)
		case "port":
			e = decoder.Decode(&s.Transport.Port)
		case "password":
			e = decoder.Decode(&s.Transport.Password)
		case "ca_pem":
			var value string
			e = decoder.Decode(&value)
			s.Transport.CAPEM = []byte(value)
		case "ca_sha256":
			e = decoder.Decode(&s.Transport.CASHA256)
		default:
			return bad, r0conformance.ErrFormat
		}
		if e != nil {
			return bad, r0conformance.ErrFormat
		}
	}
	end, e := decoder.Token()
	if e != nil || end != json.Delim('}') || len(seen) != 5 {
		return bad, r0conformance.ErrFormat
	}
	var extra any
	if e = decoder.Decode(&extra); !errors.Is(e, io.EOF) {
		return bad, r0conformance.ErrFormat
	}
	return s, nil
}
