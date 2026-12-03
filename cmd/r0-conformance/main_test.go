package main

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestCommandNeverClaimsSuccessForFailedFixture(t *testing.T) {
	for _, args := range [][]string{nil, {"relative"}, {"/private/test"}, {"/private/test", "extra"}, {"--help"}} {
		var out, diag bytes.Buffer
		code := execute(context.Background(), args, &out, &diag, func(string) (privateSettings, error) { return privateSettings{}, nil }, func(context.Context, privateSettings) error { return errors.New("secret fixture password") })
		if len(args) == 1 && args[0] == "--help" {
			if code != 0 {
				t.Fatal(code)
			}
		} else if code == 0 {
			t.Fatal("false success")
		}
		if bytes.Contains(diag.Bytes(), []byte("secret fixture password")) {
			t.Fatal("secret disclosure")
		}
	}
}

func TestSettingsRejectDuplicateOrUnknownKeys(t *testing.T) {
	root, e := os.MkdirTemp("/private/tmp", "nxc34-config-")
	if e != nil {
		t.Fatal(e)
	}
	t.Log("retained config fixtures", root)
	name := filepath.Join(root, "settings.json")
	for _, body := range []string{`{}`, `{"port":1,"port":2}`, `{"host":"remote"}`, `[]`, `{"witness_root":"/private/path"} {}`} {
		if e = os.WriteFile(name, []byte(body), 0600); e != nil {
			t.Fatal(e)
		}
		if _, e = load(name); e == nil {
			t.Fatal("invalid config accepted")
		}
	}
}
