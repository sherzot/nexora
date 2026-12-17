package r0pilot

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestCustodyRejectsNoncanonicalFrameBytes(t *testing.T) {
	root := journalFixture(t)
	j, e := openJournal(root)
	if e != nil {
		t.Fatal(e)
	}
	defer j.close()
	generation, _ := entropy(32)
	if e = j.append(journalEntry{Kind: "generation", Generation: generation}); e != nil {
		t.Fatal(e)
	}
	path := filepath.Join(root, "journal")
	original, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	if e = exclusive(filepath.Join(root, "original-frame.retained"), original); e != nil {
		t.Fatal(e)
	}
	changed := bytes.Replace(original, []byte(`"Sequence":`), []byte(`"sequence":`), 1)
	if bytes.Equal(changed, original) {
		t.Fatal("fixture not changed")
	}
	if e = os.WriteFile(path, changed, 0600); e != nil {
		t.Fatal(e)
	}
	if e = j.verify(); e == nil {
		t.Fatal("alternate bytes with identical decoded fields admitted")
	}
}

func journalFixture(t *testing.T) string {
	t.Helper()
	root, e := os.MkdirTemp("", "nexora-c38-custody-")
	if e != nil {
		t.Fatal(e)
	}
	root, e = filepath.EvalSymlinks(root)
	if e != nil {
		t.Fatal(e)
	}
	t.Log("retained fixture", root)
	if e = InitializeState(root); e != nil {
		t.Fatal(e)
	}
	return root
}
func TestCustodyRestartCheckpointAndSingleWriter(t *testing.T) {
	root := journalFixture(t)
	j, e := openJournal(root)
	if e != nil {
		t.Fatal(e)
	}
	generation, _ := entropy(32)
	if e = j.append(journalEntry{Kind: "generation", Generation: generation}); e != nil {
		t.Fatal(e)
	}
	if _, e = openJournal(root); e == nil {
		t.Fatal("second writer admitted")
	}
	if e = j.close(); e != nil {
		t.Fatal(e)
	}
	j, e = openJournal(root)
	if e != nil || len(j.entries) != 1 {
		t.Fatal("restart lost continuity", e)
	}
	j.close()
	if e = InitializeState(root); e == nil {
		t.Fatal("occupied store reinitialized")
	}
	path := filepath.Join(root, "checkpoints", checkpointName(1))
	if e = os.Rename(path, path+".retained"); e != nil {
		t.Fatal(e)
	}
	if _, e = openJournal(root); e == nil {
		t.Fatal("missing checkpoint admitted")
	}
}
func TestCustodyPartialFrameAndInodeReplacement(t *testing.T) {
	for _, kind := range []string{"partial", "replacement"} {
		t.Run(kind, func(t *testing.T) {
			root := journalFixture(t)
			j, e := openJournal(root)
			if e != nil {
				t.Fatal(e)
			}
			defer j.close()
			generation, _ := entropy(32)
			if e = j.append(journalEntry{Kind: "generation", Generation: generation}); e != nil {
				t.Fatal(e)
			}
			path := filepath.Join(root, "journal")
			if kind == "partial" {
				f, e := os.OpenFile(path, os.O_WRONLY|os.O_APPEND, 0)
				if e != nil {
					t.Fatal(e)
				}
				f.Write([]byte(`{"Sequence":`))
				f.Close()
			} else {
				original, e := os.ReadFile(path)
				if e != nil {
					t.Fatal(e)
				}
				if e = os.Rename(path, path+".retained"); e != nil {
					t.Fatal(e)
				}
				if e = os.WriteFile(path, original, 0600); e != nil {
					t.Fatal(e)
				}
			}
			if e = j.verify(); e == nil {
				t.Fatal("damaged/replaced journal admitted")
			}
		})
	}
}
