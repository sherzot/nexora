// Command r0-db-check verifies an explicitly provisioned local TLS transport.
// It cannot start infrastructure, provision an operator or create a Run.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"syscall"

	"github.com/sherzot/nexora/internal/platform/postgrescheck"
)

func main() { os.Exit(run()) }
func run() int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return execute(ctx, os.Args[1:], os.Stdout, os.Stderr, load, postgrescheck.CheckTLS)
}

func execute(ctx context.Context, args []string, out, diagnostic io.Writer, read func(string) (postgrescheck.TLSSettings, error), check func(context.Context, postgrescheck.TLSSettings) error) int {
	if len(args) == 1 && args[0] == "--help" {
		if _, e := fmt.Fprintln(out, "Usage: r0-db-check /absolute/private-settings.json\nRead-only loopback TLS diagnostic; no Run, model or infrastructure changes."); e != nil {
			return 1
		}
		return 0
	}
	if len(args) != 1 || !filepath.IsAbs(args[0]) || runtime.GOOS != "darwin" || runtime.GOARCH != "arm64" {
		fmt.Fprintln(diagnostic, "r0-db-check: provide one canonical private settings file on Darwin ARM64")
		return 2
	}
	if ctx == nil || ctx.Err() != nil {
		fmt.Fprintln(diagnostic, "r0-db-check: canceled or invalid context")
		return 1
	}
	s, e := read(args[0])
	if e != nil {
		fmt.Fprintln(diagnostic, "r0-db-check: private settings rejected")
		return 2
	}
	if e = check(ctx, s); e != nil {
		fmt.Fprintln(diagnostic, "r0-db-check: TLS transport verification failed")
		return 1
	}
	if _, e = fmt.Fprintln(out, "PASS: verified loopback PostgreSQL TLS 1.3, SCRAM channel binding and restricted technical role. No operational authority."); e != nil {
		return 1
	}
	return 0
}

func load(name string) (postgrescheck.TLSSettings, error) {
	bad := postgrescheck.TLSSettings{}
	canonical, e := filepath.EvalSymlinks(name)
	if e != nil || canonical != name || filepath.Clean(name) != name {
		return bad, postgrescheck.ErrSettings
	}
	before, e := os.Lstat(name)
	if e != nil || !before.Mode().IsRegular() || before.Mode().Perm() != 0600 || before.Size() > 16384 {
		return bad, postgrescheck.ErrSettings
	}
	owner, ok := before.Sys().(*syscall.Stat_t)
	if !ok || owner.Uid != uint32(os.Geteuid()) {
		return bad, postgrescheck.ErrSettings
	}
	file, e := os.Open(name)
	if e != nil {
		return bad, postgrescheck.ErrSettings
	}
	defer file.Close()
	after, e := file.Stat()
	if e != nil || !os.SameFile(before, after) || after.Mode().Perm() != 0600 {
		return bad, postgrescheck.ErrSettings
	}
	body, e := io.ReadAll(io.LimitReader(file, 16385))
	if e != nil || len(body) > 16384 {
		return bad, postgrescheck.ErrSettings
	}
	decoder := json.NewDecoder(bytes.NewReader(body))
	start, e := decoder.Token()
	if e != nil || start != json.Delim('{') {
		return bad, postgrescheck.ErrSettings
	}
	var s postgrescheck.TLSSettings
	seen := map[string]bool{}
	for decoder.More() {
		token, e := decoder.Token()
		key, ok := token.(string)
		if e != nil || !ok || seen[key] {
			return bad, postgrescheck.ErrSettings
		}
		seen[key] = true
		switch key {
		case "port":
			e = decoder.Decode(&s.Port)
		case "password":
			e = decoder.Decode(&s.Password)
		case "ca_pem":
			var value string
			e = decoder.Decode(&value)
			s.CAPEM = []byte(value)
		case "ca_sha256":
			e = decoder.Decode(&s.CASHA256)
		default:
			return bad, postgrescheck.ErrSettings
		}
		if e != nil {
			return bad, postgrescheck.ErrSettings
		}
	}
	end, e := decoder.Token()
	if e != nil || end != json.Delim('}') || len(seen) != 4 {
		return bad, postgrescheck.ErrSettings
	}
	var extra any
	if e = decoder.Decode(&extra); !errors.Is(e, io.EOF) {
		return bad, postgrescheck.ErrSettings
	}
	return s, nil
}
