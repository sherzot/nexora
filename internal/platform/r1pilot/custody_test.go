package r1pilot

import (
	"os"
	"path/filepath"
	"testing"
)

func custodyRoot(t *testing.T) string {
	t.Helper()
	r, e := filepath.EvalSymlinks(t.TempDir())
	if e != nil {
		t.Fatal(e)
	}
	if e = os.Chmod(r, 0700); e != nil {
		t.Fatal(e)
	}
	return r
}
func TestCustodyExclusiveAndPrefix(t *testing.T) {
	r := custodyRoot(t)
	if e := InitializeState(r); e != nil {
		t.Fatal(e)
	}
	if InitializeState(r) == nil {
		t.Fatal("reinitialized")
	}
	j, e := openJournal(r)
	if e != nil {
		t.Fatal(e)
	}
	defer j.close()
	if k, e := openJournal(r); e == nil {
		k.close()
		t.Fatal("second writer")
	}
	g, e := entropy(32)
	if e != nil {
		t.Fatal(e)
	}
	if e = j.append(journalEntry{Kind: "generation", Generation: g}); e != nil {
		t.Fatal(e)
	}
	if e = j.verify(); e != nil {
		t.Fatal(e)
	}
	if e = os.Truncate(filepath.Join(r, "journal"), 0); e != nil {
		t.Fatal(e)
	}
	if j.verify() == nil {
		t.Fatal("prefix rollback accepted")
	}
}
func TestCustodyMissingStoreAndSymlink(t *testing.T) {
	r := custodyRoot(t)
	if _, e := storeID(r); e == nil {
		t.Fatal("missing store accepted")
	}
	if e := InitializeState(r); e != nil {
		t.Fatal(e)
	}
	link := r + "-link"
	if e := os.Symlink(r, link); e != nil {
		t.Fatal(e)
	}
	if privateDirectory(link) == nil {
		t.Fatal("symlink accepted")
	}
	if e := os.Chmod(filepath.Join(r, "journal"), 0644); e != nil {
		t.Fatal(e)
	}
	if j, e := openJournal(r); e == nil {
		j.close()
		t.Fatal("unsafe journal accepted")
	}
}
