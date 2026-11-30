// Command r0-identity-check observes explicit owner bindings; it grants no authority.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	binding "github.com/sherzot/nexora/internal/localidentity"
	resolver "github.com/sherzot/nexora/internal/platform/localidentity"
	"github.com/sherzot/nexora/internal/platform/localregistry"
	"io"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"syscall"
	"time"
)

func main() { os.Exit(run()) }
func run() int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return execute(ctx, os.Args[1:], os.Stdout, os.Stderr, load, observe)
}
func execute(ctx context.Context, args []string, out, diagnostic io.Writer, read func(string) (localregistry.Settings, error), check func(context.Context, localregistry.Settings) (binding.Observation, error)) int {
	if len(args) == 1 && args[0] == "--help" {
		if _, e := fmt.Fprintln(out, "Usage: r0-identity-check /absolute/private-settings.json\nRead-only Unix-peer/registry observation. No permission, Run or model execution."); e != nil {
			return 1
		}
		return 0
	}
	if len(args) != 1 || !filepath.IsAbs(args[0]) || runtime.GOOS != "darwin" || runtime.GOARCH != "arm64" {
		fmt.Fprintln(diagnostic, "r0-identity-check: canonical private settings on Darwin ARM64 required")
		return 2
	}
	if ctx == nil || ctx.Err() != nil {
		fmt.Fprintln(diagnostic, "r0-identity-check: invalid or canceled context")
		return 1
	}
	s, e := read(args[0])
	if e != nil {
		fmt.Fprintln(diagnostic, "r0-identity-check: private settings rejected")
		return 2
	}
	observation, e := check(ctx, s)
	if e != nil {
		fmt.Fprintln(diagnostic, "r0-identity-check: owner binding unavailable")
		return 1
	}
	if observation.IdentityRevision() == 0 || observation.ScopeRevision() == 0 {
		fmt.Fprintln(diagnostic, "r0-identity-check: empty observation rejected")
		return 1
	}
	_, e = fmt.Fprintf(out, "OBSERVED operator=%q workload=%q organization=%q project=%q identity_revision=%d scope_revision=%d. Not permission or Run admission.\n", observation.OperatorID(), observation.WorkloadID(), observation.OrganizationID(), observation.ProjectID(), observation.IdentityRevision(), observation.ScopeRevision())
	if e != nil {
		return 1
	}
	return 0
}
func observe(ctx context.Context, s localregistry.Settings) (binding.Observation, error) {
	reader, e := localregistry.New(s)
	if e != nil {
		return binding.Observation{}, e
	}
	owner, e := resolver.New(reader.Identity, reader.Scope)
	if e != nil {
		return binding.Observation{}, e
	}
	return observePeer(ctx, owner)
}
func observePeer(ctx context.Context, owner *resolver.Resolver) (binding.Observation, error) {
	// A fresh private directory avoids stale socket replacement or cleanup deletion.
	root, e := os.MkdirTemp("/private/tmp", "nxr0-")
	if e != nil {
		return binding.Observation{}, binding.ErrUnavailable
	}
	address := &net.UnixAddr{Name: filepath.Join(root, "peer.sock"), Net: "unix"}
	listener, e := net.ListenUnix("unix", address)
	if e != nil {
		return binding.Observation{}, binding.ErrUnavailable
	}
	listener.SetUnlinkOnClose(false)
	defer listener.Close()
	if e = os.Chmod(address.Name, 0600); e != nil {
		return binding.Observation{}, binding.ErrUnavailable
	}
	deadline := time.Now().Add(12 * time.Second)
	if d, ok := ctx.Deadline(); ok && d.Before(deadline) {
		deadline = d
	}
	if e = listener.SetDeadline(deadline); e != nil {
		return binding.Observation{}, binding.ErrUnavailable
	}
	client, e := net.DialUnix("unix", nil, address)
	if e != nil {
		return binding.Observation{}, binding.ErrUnavailable
	}
	defer client.Close()
	peer, e := listener.AcceptUnix()
	if e != nil {
		return binding.Observation{}, binding.ErrUnavailable
	}
	defer peer.Close()
	bounded, cancel := context.WithDeadline(ctx, deadline)
	defer cancel()
	return owner.Observe(bounded, peer)
}
func load(name string) (localregistry.Settings, error) {
	bad := localregistry.Settings{}
	canonical, e := filepath.EvalSymlinks(name)
	if e != nil || canonical != name || filepath.Clean(name) != name {
		return bad, localregistry.ErrSettings
	}
	before, e := os.Lstat(name)
	if e != nil || !before.Mode().IsRegular() || before.Mode().Perm() != 0600 || before.Size() > 16384 {
		return bad, localregistry.ErrSettings
	}
	owner, ok := before.Sys().(*syscall.Stat_t)
	if !ok || owner.Uid != uint32(os.Geteuid()) {
		return bad, localregistry.ErrSettings
	}
	file, e := os.Open(name)
	if e != nil {
		return bad, localregistry.ErrSettings
	}
	defer file.Close()
	after, e := file.Stat()
	if e != nil || !os.SameFile(before, after) || after.Mode().Perm() != 0600 {
		return bad, localregistry.ErrSettings
	}
	body, e := io.ReadAll(io.LimitReader(file, 16385))
	if e != nil || len(body) > 16384 {
		return bad, localregistry.ErrSettings
	}
	decoder := json.NewDecoder(bytes.NewReader(body))
	start, e := decoder.Token()
	if e != nil || start != json.Delim('{') {
		return bad, localregistry.ErrSettings
	}
	var s localregistry.Settings
	seen := map[string]bool{}
	for decoder.More() {
		token, e := decoder.Token()
		key, ok := token.(string)
		if e != nil || !ok || seen[key] {
			return bad, localregistry.ErrSettings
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
			return bad, localregistry.ErrSettings
		}
		if e != nil {
			return bad, localregistry.ErrSettings
		}
	}
	end, e := decoder.Token()
	if e != nil || end != json.Delim('}') || len(seen) != 4 {
		return bad, localregistry.ErrSettings
	}
	var extra any
	if e = decoder.Decode(&extra); !errors.Is(e, io.EOF) {
		return bad, localregistry.ErrSettings
	}
	return s, nil
}
