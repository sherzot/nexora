package r1pilot

import (
	"github.com/sherzot/nexora/internal/inference"
	"os"
	"path/filepath"
	"testing"
)

func TestCatalogAndFailureIsolation(t *testing.T) {
	for code := range catalog {
		for _, locale := range []string{"uz", "en", "ja", "ru"} {
			if Message(code, locale) == "" {
				t.Fatal(code, locale)
			}
		}
	}
	if ValidLocale("de") || Message("OK", "de") != "" {
		t.Fatal("unadmitted locale")
	}
	if FailureCode(inference.ErrUnknown) != "UNKNOWN" || FailureCode(inference.ErrDenied) != "DENIED" {
		t.Fatal("unknown conflated")
	}
}
func TestSocketDirectoryRejectsSymlinkAndPublicMode(t *testing.T) {
	d, e := os.MkdirTemp("", "r1-transport-")
	if e != nil {
		t.Fatal(e)
	}
	d, e = filepath.EvalSymlinks(d)
	if e != nil {
		t.Fatal(e)
	}
	if e = os.Chmod(d, 0700); e != nil {
		t.Fatal(e)
	}
	if !safeDirectory(d, uint32(os.Geteuid())) {
		t.Fatal("private directory refused")
	}
	link := filepath.Join(d, "alias")
	if e = os.Symlink(d, link); e != nil {
		t.Fatal(e)
	}
	if safeDirectory(link, uint32(os.Geteuid())) {
		t.Fatal("symlink accepted")
	}
	os.Chmod(d, 0755)
	if safeDirectory(d, uint32(os.Geteuid())) {
		t.Fatal("public directory accepted")
	}
}
