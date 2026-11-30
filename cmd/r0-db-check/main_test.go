package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/sherzot/nexora/internal/platform/postgrescheck"
)

func TestCommandArgumentsAndSanitizedOutcomes(t *testing.T) {
	for _, test := range []struct {
		args             []string
		loadError, error error
		exit             int
	}{{[]string{"--help"}, nil, nil, 0}, {nil, nil, nil, 2}, {[]string{"relative.json"}, nil, nil, 2}, {[]string{"/private/config", "extra"}, nil, nil, 2}, {[]string{"/private/config"}, errors.New("private secret"), nil, 2}, {[]string{"/private/config"}, nil, errors.New("private password"), 1}, {[]string{"/private/config"}, nil, nil, 0}} {
		var out, diagnostic bytes.Buffer
		status := execute(context.Background(), test.args, &out, &diagnostic, func(string) (postgrescheck.TLSSettings, error) { return postgrescheck.TLSSettings{}, test.loadError }, func(context.Context, postgrescheck.TLSSettings) error { return test.error })
		want := test.exit
		if len(test.args) == 1 && filepath.IsAbs(test.args[0]) && (runtime.GOOS != "darwin" || runtime.GOARCH != "arm64") {
			want = 2
		}
		if status != want || strings.Contains(out.String()+diagnostic.String(), "private password") || strings.Contains(out.String()+diagnostic.String(), "private secret") {
			t.Fatal(status, out.String(), diagnostic.String())
		}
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
		if _, e = load(config); !errors.Is(e, postgrescheck.ErrSettings) {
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
	if _, e = load(config); !errors.Is(e, postgrescheck.ErrSettings) {
		t.Fatal("public credentials accepted", e)
	}
	if e = os.Chmod(config, 0600); e != nil {
		t.Fatal(e)
	}
	alias := filepath.Join(root, "alias.json")
	if e = os.Symlink(config, alias); e != nil {
		t.Fatal(e)
	}
	if _, e = load(alias); !errors.Is(e, postgrescheck.ErrSettings) {
		t.Fatal("symlink accepted", e)
	}
}
