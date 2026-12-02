package main

import (
	"bytes"
	"context"
	"errors"
	binding "github.com/sherzot/nexora/internal/localidentity"
	resolver "github.com/sherzot/nexora/internal/platform/localidentity"
	"github.com/sherzot/nexora/internal/platform/localregistry"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestCommandDeniesUnverifiedObservationAndSanitizesFailures(t *testing.T) {
	for _, args := range [][]string{nil, {"relative.json"}, {"/private/settings"}, {"/private/settings", "extra"}, {"--help"}} {
		var out, diagnostic bytes.Buffer
		code := execute(context.Background(), args, &out, &diagnostic, func(string) (localregistry.Settings, error) { return localregistry.Settings{}, nil }, func(context.Context, localregistry.Settings) (binding.Observation, error) {
			return binding.Observation{}, errors.New("secret-password")
		})
		if len(args) == 1 && args[0] == "--help" {
			if code != 0 {
				t.Fatal(code)
			}
		} else if code == 0 {
			t.Fatal("unexpected success")
		}
		if strings.Contains(out.String()+diagnostic.String(), "secret-password") {
			t.Fatal("secret disclosed")
		}
	}
	var out, diagnostic bytes.Buffer
	if execute(context.Background(), []string{"/private/settings"}, &out, &diagnostic, func(string) (localregistry.Settings, error) { return localregistry.Settings{}, nil }, func(context.Context, localregistry.Settings) (binding.Observation, error) {
		return binding.Observation{}, nil
	}) == 0 {
		t.Fatal("empty observation accepted")
	}
}
func TestRealDarwinPeerUsesExplicitOwnerBindings(t *testing.T) {
	if runtime.GOOS != "darwin" || runtime.GOARCH != "arm64" {
		t.Skip("admitted Darwin ARM64 only")
	}
	called := false
	owner, e := resolver.New(func(ctx context.Context, a binding.Account) (binding.IdentityRecord, error) {
		called = true
		if a.UID != uint32(os.Geteuid()) || a.GID != uint32(os.Getegid()) {
			t.Fatal("wrong kernel account", a)
		}
		return binding.IdentityRecord{Account: a, OperatorID: "fixture-op", WorkloadID: "fixture-work", Revision: 1, Enabled: true}, nil
	}, func(context.Context, string, string) (binding.ScopeRecord, error) {
		return binding.ScopeRecord{OperatorID: "fixture-op", WorkloadID: "fixture-work", OrganizationID: "fixture-org", ProjectID: "fixture-project", Revision: 2, Enabled: true}, nil
	})
	if e != nil {
		t.Fatal(e)
	}
	o, e := observePeer(context.Background(), owner)
	if e != nil || !called || o.OperatorID() != "fixture-op" {
		t.Fatal(o, e)
	}
	denied, e := resolver.New(func(context.Context, binding.Account) (binding.IdentityRecord, error) {
		return binding.IdentityRecord{}, binding.ErrNoBinding
	}, func(context.Context, string, string) (binding.ScopeRecord, error) {
		t.Fatal("scope reached without binding")
		return binding.ScopeRecord{}, nil
	})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = observePeer(context.Background(), denied); !errors.Is(e, binding.ErrDenied) {
		t.Fatal(e)
	}
}
func TestPrivateConfigRejectsDuplicateKeysPermissionsAndSymlinks(t *testing.T) {
	root, e := os.MkdirTemp("", "nexora-r0-cli-")
	if e != nil {
		t.Fatal(e)
	}
	root, e = filepath.EvalSymlinks(root)
	if e != nil {
		t.Fatal(e)
	}
	t.Log("retained config fixtures", root)
	config := filepath.Join(root, "config.json")
	good := `{"port":5432,"password":"fixture","ca_pem":"public fixture","ca_sha256":"fixture"}`
	for _, body := range []string{`{}`, good + ` {}`, `{"port":1,"port":2}`, `{"host":"remote"}`, `[]`} {
		if e = os.WriteFile(config, []byte(body), 0600); e != nil {
			t.Fatal(e)
		}
		if _, e = load(config); !errors.Is(e, localregistry.ErrSettings) {
			t.Fatal("malformed configuration accepted", body, e)
		}
	}
	if e = os.WriteFile(config, []byte(good), 0600); e != nil {
		t.Fatal(e)
	}
	if _, e = load(config); e != nil {
		t.Fatal(e)
	}
	if e = os.Chmod(config, 0644); e != nil {
		t.Fatal(e)
	}
	if _, e = load(config); !errors.Is(e, localregistry.ErrSettings) {
		t.Fatal("public credentials accepted", e)
	}
	if e = os.Chmod(config, 0600); e != nil {
		t.Fatal(e)
	}
	alias := filepath.Join(root, "alias.json")
	if e = os.Symlink(config, alias); e != nil {
		t.Fatal(e)
	}
	if _, e = load(alias); !errors.Is(e, localregistry.ErrSettings) {
		t.Fatal("symlink accepted", e)
	}
}
