package r1pilot

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"github.com/sherzot/nexora/internal/inference"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"syscall"
)

// Separate local checkpoint files provide bounded continuity checking, not
// independent custody against a same-UID/host administrator rolling back both.
type journalEntry struct {
	Sequence                                                   uint64
	Previous, Kind, Generation, Token, Operation, Data, Digest string
}
type journal struct {
	root    string
	store   string
	file    *os.File
	entries []journalEntry
	frozen  bool
}

func entropy(n int) (string, error) {
	b := make([]byte, n)
	if _, e := rand.Read(b); e != nil {
		return "", e
	}
	nonzero := false
	for _, v := range b {
		nonzero = nonzero || v != 0
	}
	if !nonzero {
		return "", ErrSettings
	}
	return hex.EncodeToString(b), nil
}
func checkpointName(n uint64) string { return "head-" + strconv.FormatUint(n, 10) }
func digestEntry(v journalEntry) string {
	v.Digest = ""
	b, _ := json.Marshal(v)
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:])
}
func syncDir(path string) error {
	f, e := os.Open(path)
	if e != nil {
		return e
	}
	defer f.Close()
	return f.Sync()
}
func exclusive(path string, b []byte) error {
	f, e := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY|syscall.O_NOFOLLOW, 0600)
	if e != nil {
		return e
	}
	n, e := f.Write(b)
	if e == nil && n != len(b) {
		e = io.ErrShortWrite
	}
	if e == nil {
		e = f.Sync()
	}
	ce := f.Close()
	if e != nil {
		return e
	}
	if ce != nil {
		return ce
	}
	return syncDir(filepath.Dir(path))
}

// InitializeState is explicit bootstrap only. Occupied roots are never repaired
// or repurposed. No missing-file fallback is available to resume/openJournal.
func InitializeState(root string) error {
	if privateDirectory(root) != nil {
		return ErrSettings
	}
	names, e := os.ReadDir(root)
	if e != nil || len(names) != 0 {
		return inference.ErrContinuity
	}
	if e = os.Mkdir(filepath.Join(root, "checkpoints"), 0700); e != nil {
		return e
	}
	if e = exclusive(filepath.Join(root, "journal"), nil); e != nil {
		return e
	}
	if e = exclusive(filepath.Join(root, "checkpoints", checkpointName(0)), []byte("NXR1-JOURNAL-1\n")); e != nil {
		return e
	}
	id, e := entropy(32)
	if e != nil {
		return e
	}
	if e = exclusive(filepath.Join(root, "store-id"), []byte(id)); e != nil {
		return e
	}
	return syncDir(root)
}

func storeID(root string) (string, error) {
	path := filepath.Join(root, "store-id")

	f, e := privateFile(path)
	if e != nil {
		return "", inference.ErrContinuity
	}
	defer f.Close()
	b, e := io.ReadAll(io.LimitReader(f, 65))
	if e != nil || !validToken(string(b)) {
		return "", inference.ErrContinuity
	}
	return string(b), nil
}
func openJournal(root string) (*journal, error) {
	if privateDirectory(root) != nil || privateDirectory(filepath.Join(root, "checkpoints")) != nil {
		return nil, inference.ErrContinuity
	}
	path := filepath.Join(root, "journal")
	verified, e := privateFile(path)
	if e != nil {
		return nil, inference.ErrContinuity
	}
	verified.Close()
	r, e := os.OpenRoot(root)
	if e != nil {
		return nil, e
	}
	defer r.Close()
	f, e := r.OpenFile("journal", os.O_RDWR|os.O_APPEND|syscall.O_NOFOLLOW, 0)
	if e != nil {
		return nil, e
	}
	if e = syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); e != nil {
		f.Close()
		return nil, inference.ErrContinuity
	}
	id, e := storeID(root)
	if e != nil {
		f.Close()
		return nil, e
	}
	j := &journal{root: root, file: f, store: id}
	if e = j.verify(); e != nil {
		f.Close()
		return nil, e
	}
	return j, nil
}
func (j *journal) close() error { return j.file.Close() }
func (j *journal) verify() error {
	if j.frozen {
		return inference.ErrContinuity
	}
	id, e := storeID(j.root)
	if e != nil || id != j.store {
		return inference.ErrContinuity
	}
	if privateDirectory(j.root) != nil || privateDirectory(filepath.Join(j.root, "checkpoints")) != nil {
		return inference.ErrContinuity
	}
	current, e := privateFile(filepath.Join(j.root, "journal"))
	if e != nil {
		return inference.ErrContinuity
	}
	defer current.Close()
	a, e := current.Stat()
	if e != nil {
		return e
	}
	b, e := j.file.Stat()
	if e != nil || !os.SameFile(a, b) || a.Size() > 8<<20 {
		return inference.ErrContinuity
	}
	data, e := io.ReadAll(io.LimitReader(current, 8<<20+1))
	if e != nil {
		return e
	}
	initial, e := privateFile(filepath.Join(j.root, "checkpoints", checkpointName(0)))
	if e != nil {
		return inference.ErrContinuity
	}
	initBytes, e := io.ReadAll(io.LimitReader(initial, 64))
	initial.Close()
	if e != nil || string(initBytes) != "NXR1-JOURNAL-1\n" {
		return inference.ErrContinuity
	}
	if len(data) > 0 && data[len(data)-1] != '\n' {
		return inference.ErrContinuity
	}
	var entries []journalEntry
	prev := "NXR1-JOURNAL-1"
	generation := map[string]bool{}
	for _, line := range bytes.Split(bytes.TrimSuffix(data, []byte("\n")), []byte("\n")) {
		if len(line) == 0 {
			continue
		}
		if len(line) > 65536 || len(entries) >= 4096 {
			return inference.ErrContinuity
		}
		var v journalEntry
		if json.Unmarshal(line, &v) != nil || v.Sequence != uint64(len(entries)+1) || v.Previous != prev || v.Digest != digestEntry(v) {
			return inference.ErrContinuity
		}
		canonical, e := json.Marshal(v)
		if e != nil || !bytes.Equal(canonical, line) {
			return inference.ErrContinuity
		}
		if v.Kind == "generation" {
			if !validToken(v.Generation) || generation[v.Generation] {
				return inference.ErrContinuity
			}
			generation[v.Generation] = true
		} else if v.Kind != "prepare" && v.Kind != "outcome" && v.Kind != "abort" {
			return inference.ErrContinuity
		}
		checkpoint, e := privateFile(filepath.Join(j.root, "checkpoints", checkpointName(v.Sequence)))
		if e != nil {
			return inference.ErrContinuity
		}
		h, e := io.ReadAll(io.LimitReader(checkpoint, 65))
		checkpoint.Close()
		if e != nil || string(h) != v.Digest {
			return inference.ErrContinuity
		}
		entries = append(entries, v)
		prev = v.Digest
	}
	names, e := os.ReadDir(filepath.Join(j.root, "checkpoints"))
	if e != nil || len(names) != len(entries)+1 {
		return inference.ErrContinuity
	}
	// An already-open process must not accept a valid older prefix in its place.
	if len(j.entries) > len(entries) {
		return inference.ErrContinuity
	}
	for i := range j.entries {
		if j.entries[i] != entries[i] {
			return inference.ErrContinuity
		}
	}
	j.entries = entries
	return nil
}
func (j *journal) append(v journalEntry) error {
	if v.Kind != "generation" && v.Kind != "prepare" && v.Kind != "outcome" && v.Kind != "abort" {
		return inference.ErrContinuity
	}
	if v.Kind == "generation" && !validToken(v.Generation) {
		return inference.ErrContinuity
	}
	if e := j.verify(); e != nil {
		j.frozen = true
		return e
	}
	v.Sequence = uint64(len(j.entries) + 1)
	v.Previous = "NXR1-JOURNAL-1"
	if len(j.entries) > 0 {
		v.Previous = j.entries[len(j.entries)-1].Digest
	}
	v.Digest = digestEntry(v)
	b, e := json.Marshal(v)
	if e != nil || len(b) > 65535 || v.Sequence > 4096 {
		return inference.ErrContinuity
	}
	b = append(b, '\n')
	st, err := j.file.Stat()
	if err != nil || st.Size()+int64(len(b)) > 8<<20 {
		return inference.ErrCapacity
	}
	n, e := j.file.Write(b)
	if e == nil && n != len(b) {
		e = io.ErrShortWrite
	}
	if e == nil {
		e = j.file.Sync()
	}
	if e == nil {
		e = exclusive(filepath.Join(j.root, "checkpoints", checkpointName(v.Sequence)), []byte(v.Digest))
	}
	if e != nil {
		j.frozen = true
		return inference.ErrUnknown
	}
	j.entries = append(j.entries, v)
	return nil
}
