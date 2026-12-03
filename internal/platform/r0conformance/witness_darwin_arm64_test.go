package r0conformance

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func privateRoot(t *testing.T) string {
	t.Helper()
	p, e := os.MkdirTemp("/private/tmp", "nxc34-")
	if e != nil {
		t.Fatal(e)
	}
	t.Log("retained witness", p)
	return p
}
func TestWitnessDurableLifecycleAndMissingDBFailsClosed(t *testing.T) {
	root := privateRoot(t)
	gen := testID(1)
	w, e := NewWitness(root, gen, true)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = NewWitness(root, gen, false); e == nil {
		t.Fatal("second writer admitted")
	}
	ns, _ := Namespace("tenant-a", "work-a")
	token := testID(2)
	r, d, e := w.ReserveIssue(ns, token)
	if e != nil || d != Durable {
		t.Fatal(e)
	}
	if _, _, e = w.RecordIssue(ns, token, r); e != nil {
		t.Fatal(e)
	}
	intent, _ := EncodeIntent(fixtureIntent())
	p, _, e := w.PrepareIntent(ns, token, intent)
	if e != nil {
		t.Fatal(e)
	}
	o := Outcome{1, testID(3), testID(4), testID(5)}
	if _, _, e = w.RecordOutcome(ns, token, o, p); e != nil {
		t.Fatal(e)
	}
	rows := []Snapshot{{ns, token, intent, 1, o, p.Digest}}
	if e = w.VerifyContinuity(rows); e != nil {
		t.Fatal(e)
	}
	if e = w.VerifyContinuity(nil); e == nil {
		t.Fatal("DB-only rollback not detected")
	}
	w.Close()
	w, e = NewWitness(root, gen, false)
	if e != nil {
		t.Fatal(e)
	}
	defer w.Close()
	if e = w.VerifyContinuity(rows); e != nil {
		t.Fatal(e)
	}
	before, _ := os.ReadFile(filepath.Join(root, "journal.bin"))
	if _, _, e = w.RecordOutcome(ns, token, o, p); e != nil {
		t.Fatal(e)
	}
	after, _ := os.ReadFile(filepath.Join(root, "journal.bin"))
	if !bytes.Equal(before, after) {
		t.Fatal("duplicate appended bytes")
	}
}
func TestWitnessPartialWriteAndFsyncFailureFreeze(t *testing.T) {
	for _, mode := range []string{"short-write", "write-error", "fsync"} {
		t.Run(mode, func(t *testing.T) {
			w, e := NewWitness(privateRoot(t), testID(1), true)
			if e != nil {
				t.Fatal(e)
			}
			defer w.Close()
			original := w.write
			if mode == "short-write" {
				w.write = func(b []byte) (int, error) {
					if len(b) > 3 {
						b = b[:3]
					}
					return original(b)
				}
			}
			if mode == "write-error" {
				w.write = func(b []byte) (int, error) { n, _ := original(b[:1]); return n, errors.New("injected") }
			}
			if mode == "fsync" {
				w.sync = func() error { return errors.New("injected") }
			}
			ns, _ := Namespace("tenant-a", "work-a")
			_, d, e := w.ReserveIssue(ns, testID(2))
			if mode == "short-write" {
				if e != nil || d != Durable {
					t.Fatal(e)
				}
				return
			}
			if e == nil || d != UnknownAfterPossibleWrite {
				t.Fatal("ambiguous write accepted")
			}
			if _, _, e = w.ReserveIssue(ns, testID(3)); e == nil {
				t.Fatal("frozen witness reused")
			}
		})
	}
}
func TestWitnessRejectsSymlinkTailAndReplacement(t *testing.T) {
	root := privateRoot(t)
	aliasRoot := privateRoot(t)
	alias := filepath.Join(aliasRoot, "alias")
	if e := os.Symlink(root, alias); e != nil {
		t.Fatal(e)
	}
	if _, e := NewWitness(alias, testID(1), true); e == nil {
		t.Fatal("symlink root")
	}
	w, e := NewWitness(root, testID(1), true)
	if e != nil {
		t.Fatal(e)
	}
	w.Close()
	f, e := os.OpenFile(filepath.Join(root, "journal.bin"), os.O_WRONLY|os.O_APPEND, 0600)
	if e != nil {
		t.Fatal(e)
	}
	f.Write([]byte{0, 1})
	f.Close()
	if _, e = NewWitness(root, testID(1), false); e == nil {
		t.Fatal("torn tail accepted")
	}
	root = privateRoot(t)
	w, e = NewWitness(root, testID(1), true)
	if e != nil {
		t.Fatal(e)
	}
	defer w.Close()
	if e = os.Rename(filepath.Join(root, "journal.bin"), filepath.Join(root, "preserved-original.bin")); e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile(filepath.Join(root, "journal.bin"), []byte("replacement"), 0600); e != nil {
		t.Fatal(e)
	}
	ns, _ := Namespace("tenant-a", "work-a")
	if _, d, e := w.ReserveIssue(ns, testID(2)); e == nil || d != FailedBeforeWrite {
		t.Fatal("file replacement accepted")
	}
}

func TestWitnessRejectsPermissionsCorruptionAndContradiction(t *testing.T) {
	root := privateRoot(t)
	if e := os.Chmod(root, 0755); e != nil {
		t.Fatal(e)
	}
	if _, e := NewWitness(root, testID(1), true); e == nil {
		t.Fatal("nonprivate root accepted")
	}
	root = privateRoot(t)
	if _, e := NewWitness(root, testID(1), false); e == nil {
		t.Fatal("missing witness reconstructed")
	}
	root = privateRoot(t)
	w, e := NewWitness(root, testID(1), true)
	if e != nil {
		t.Fatal(e)
	}
	ns, _ := Namespace("tenant-a", "work-a")
	token := testID(2)
	ref, _, e := w.ReserveIssue(ns, token)
	if e != nil {
		t.Fatal(e)
	}
	w.Close()
	raw, e := os.ReadFile(filepath.Join(root, "journal.bin"))
	if e != nil {
		t.Fatal(e)
	}
	for _, offset := range []int{0, 8, 40, 48, len(raw) - 1} {
		copyRoot := privateRoot(t)
		bad := append([]byte(nil), raw...)
		bad[offset] ^= 0xff
		if e = os.WriteFile(filepath.Join(copyRoot, "journal.bin"), bad, 0600); e != nil {
			t.Fatal(e)
		}
		if _, e = NewWitness(copyRoot, testID(1), false); e == nil {
			t.Fatal("corrupt/reordered journal accepted", offset)
		}
	}
	w, e = NewWitness(root, testID(1), false)
	if e != nil {
		t.Fatal(e)
	}
	defer w.Close()
	if _, _, e = w.RecordIssue(ns, token, ref); e != nil {
		t.Fatal(e)
	}
	intent, _ := EncodeIntent(fixtureIntent())
	if _, _, e = w.PrepareIntent(ns, token, intent); e != nil {
		t.Fatal(e)
	}
	changed := fixtureIntent()
	changed.Task = "different"
	other, _ := EncodeIntent(changed)
	if _, _, e = w.PrepareIntent(ns, token, other); e == nil {
		t.Fatal("conflicting prepare overwritten")
	}
}

func TestCachedDurabilityCannotHideJournalMutation(t *testing.T) {
	root := privateRoot(t)
	w, e := NewWitness(root, testID(1), true)
	if e != nil {
		t.Fatal(e)
	}
	defer w.Close()
	ns, _ := Namespace("tenant-a", "work-a")
	token := testID(2)
	if _, _, e = w.ReserveIssue(ns, token); e != nil {
		t.Fatal(e)
	}
	f, e := os.OpenFile(filepath.Join(root, "journal.bin"), os.O_WRONLY, 0600)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = f.WriteAt([]byte{255}, 50); e != nil {
		t.Fatal(e)
	}
	f.Close()
	if _, d, e := w.ReserveIssue(ns, token); e == nil || d != FailedBeforeWrite {
		t.Fatal("cached durable receipt hid corrupted bytes")
	}
}

func TestConcurrentWitnessCallsShareOneDurableWriter(t *testing.T) {
	w, e := NewWitness(privateRoot(t), testID(1), true)
	if e != nil {
		t.Fatal(e)
	}
	defer w.Close()
	ns, _ := Namespace("tenant-a", "work-a")
	done := make(chan error, 16)
	rows := make([]Snapshot, 16)
	for n := 0; n < 16; n++ {
		token := testID(byte(n + 1))
		rows[n] = Snapshot{Namespace: ns, Token: token}
		go func(token ID) {
			r, d, e := w.ReserveIssue(ns, token)
			if e != nil || d != Durable {
				done <- ErrContinuity
				return
			}
			_, d, e = w.RecordIssue(ns, token, r)
			if e != nil || d != Durable {
				done <- ErrContinuity
				return
			}
			done <- nil
		}(token)
	}
	for n := 0; n < 16; n++ {
		if e := <-done; e != nil {
			t.Fatal(e)
		}
	}
	if e = w.VerifyContinuity(rows); e != nil {
		t.Fatal(e)
	}
}
