package r0conformance

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"io"
	"os"
	"path/filepath"
	"sync"
)

const decisionByteLimit = 4 * 1024 * 1024
const decisionRecordLimit = 1000

// A checkpoint must come from a separately trusted source. This synthetic
// adapter neither authenticates it nor detects rollback of BOTH copies.
type decisionCheckpoint struct {
	store ID
	tail  Ref
}

// Store binding is explicit in every synthetic decision record; a record from
// another store must not be reinterpreted in this producer namespace.
type decisionRecord struct {
	store    ID
	decision gateDecision
}

type decisionState struct {
	checkpoint  decisionCheckpoint
	scope       gateScope // generation is the latest recorded process generation
	last        uint64    // decision revisions never reset across generations
	generations map[ID]bool
}

type decisionStore struct {
	mu       sync.Mutex
	file     *os.File
	root     string
	rootInfo os.FileInfo
	state    decisionState
	length   int64
	frozen   bool
	write    func([]byte) (int, error)
	sync     func() error
}

func decisionHeader(store ID, scope gateScope) []byte {
	e := encoder{}
	e.WriteString("NXSG0001")
	e.u32(0) // backfilled before hashing
	e.Write(store[:])
	for _, s := range []string{scope.operator, scope.workload, scope.organization, scope.project} {
		e.lp(s)
	}
	e.u64(scope.policyRevision)
	binary.BigEndian.PutUint32(e.Bytes()[8:12], uint32(e.Len()+32))
	h := sha256.Sum256(e.Bytes())
	e.Write(h[:])
	return e.Bytes()
}

func parseDecisionStore(b []byte) (decisionState, error) {
	var z decisionState
	if len(b) < 12 || len(b) > decisionByteLimit || string(b[:8]) != "NXSG0001" {
		return z, ErrContinuity
	}
	n := int(binary.BigEndian.Uint32(b[8:12]))
	if n < 92 || n > 2048 || n > len(b) {
		return z, ErrContinuity
	}
	d := decoder{b: b[12 : n-32]}
	s := decisionState{generations: map[ID]bool{}}
	s.checkpoint.store = d.id()
	s.scope = gateScope{operator: d.lp(), workload: d.lp(), organization: d.lp(), project: d.lp(), policyRevision: d.u64()}
	valid := s.scope
	valid.generation = ID{1} // header is store-scoped, not a process-generation claim
	if d.err != nil || d.off != len(d.b) || !valid.valid() || s.checkpoint.store == (ID{}) || !bytes.Equal(decisionHeader(s.checkpoint.store, s.scope), b[:n]) {
		return z, ErrContinuity
	}
	s.checkpoint.tail.Digest = sha256.Sum256(b[:n-32])
	for off := n; off < len(b); {
		if len(b)-off < 77 || s.checkpoint.tail.Sequence >= decisionRecordLimit {
			return z, ErrContinuity
		}
		size := int(binary.BigEndian.Uint32(b[off:]))
		if size < 77 || size > 4096 || size > len(b)-off {
			return z, ErrContinuity
		}
		f := b[off : off+size]
		hash := sha256.Sum256(f[:size-32])
		seq := binary.BigEndian.Uint64(f[4:12])
		if seq != s.checkpoint.tail.Sequence+1 || !bytes.Equal(f[13:45], s.checkpoint.tail.Digest[:]) || !bytes.Equal(f[size-32:], hash[:]) {
			return z, ErrContinuity
		}
		payload := decoder{b: f[45 : size-32]}
		generation := payload.id()
		if payload.err != nil || generation == (ID{}) {
			return z, ErrContinuity
		}
		switch f[12] {
		case 1:
			if s.generations[generation] {
				return z, ErrContinuity
			}
			s.generations[generation] = true
			s.scope.generation = generation
		case 2:
			revision := payload.u64()
			if generation != s.scope.generation || revision == 0 || revision <= s.last {
				return z, ErrContinuity
			}
			s.last = revision
		default:
			return z, ErrContinuity
		}
		if payload.err != nil || payload.off != len(payload.b) {
			return z, ErrContinuity
		}
		s.checkpoint.tail = Ref{seq, hash}
		off += size
	}
	return s, nil
}

func writeDecisionBytes(write func([]byte) (int, error), b []byte) error {
	for len(b) > 0 {
		n, e := write(b)
		if n < 0 || n > len(b) || n == 0 {
			return io.ErrShortWrite
		}
		b = b[n:]
		if e != nil {
			return e
		}
	}
	return nil
}

// create is an explicit bootstrap into a NEW dedicated directory, never a
// fallback after missing/corrupt evidence. Existing witness roots are invalid.
func openDecisionStore(root string, scope gateScope, create bool, expected decisionCheckpoint) (*decisionStore, error) {
	if !scope.valid() || create && expected != (decisionCheckpoint{}) || !create && (expected.store == (ID{}) || expected.tail.Digest == (ID{})) {
		return nil, ErrContinuity
	}
	if create {
		entries, e := os.ReadDir(root)
		if e != nil || len(entries) != 0 {
			return nil, ErrContinuity
		}
	}
	f, e := openJournal(root, create) // existing private0700/0600, nofollow, flock boundary
	if e != nil {
		return nil, ErrContinuity
	}
	ok := false
	defer func() {
		if !ok {
			f.Close()
		}
	}()
	st, e := os.Lstat(root)
	if e != nil {
		return nil, ErrContinuity
	}
	s := &decisionStore{file: f, root: root, rootInfo: st, write: f.Write, sync: f.Sync}
	if create {
		id, e := randomID()
		if e != nil || id == (ID{}) {
			return nil, ErrContinuity
		}
		if e = writeDecisionBytes(s.write, decisionHeader(id, scope)); e != nil {
			return nil, ErrContinuity
		}
		if f.Sync() != nil || syncDirectory(root) != nil {
			return nil, ErrContinuity
		}
	}
	if _, e = f.Seek(0, io.SeekStart); e != nil {
		return nil, ErrContinuity
	}
	b, e := io.ReadAll(io.LimitReader(f, decisionByteLimit+1))
	if e != nil {
		return nil, ErrContinuity
	}
	s.state, e = parseDecisionStore(b)
	if e != nil {
		return nil, e
	}
	want, actual := scope, s.state.scope
	want.generation, actual.generation = ID{}, ID{}
	if want != actual || !create && s.state.checkpoint != expected {
		return nil, ErrContinuity
	}
	s.length = int64(len(b))
	if _, e = f.Seek(0, io.SeekEnd); e != nil {
		return nil, ErrContinuity
	}
	ok = true
	return s, nil
}

func (s *decisionStore) verify() error {
	if s.frozen || s.file == nil {
		return ErrContinuity
	}
	canonical, e := filepath.EvalSymlinks(s.root)
	if e != nil || canonical != s.root {
		return ErrContinuity
	}
	dir, e := os.Lstat(s.root)
	if e != nil || !os.SameFile(dir, s.rootInfo) || !dir.IsDir() || dir.Mode().Perm() != 0700 {
		return ErrContinuity
	}
	path, e := os.Lstat(filepath.Join(s.root, "journal.bin"))
	if e != nil {
		return ErrContinuity
	}
	st, e := s.file.Stat()
	if e != nil || !path.Mode().IsRegular() || !os.SameFile(path, st) || st.Mode().Perm() != 0600 || st.Size() != s.length || s.length > decisionByteLimit {
		return ErrContinuity
	}
	b := make([]byte, int(s.length))
	if _, e = s.file.ReadAt(b, 0); e != nil {
		return ErrContinuity
	}
	state, e := parseDecisionStore(b)
	if e != nil || state.checkpoint != s.state.checkpoint {
		return ErrContinuity
	}
	return nil
}

// appendLocked only installs state AFTER acknowledged fsync. Any failure freezes
// this writer; retained bytes are never truncated, repaired or automatically retried.
func (s *decisionStore) appendLocked(kind byte, generation ID, revision uint64) error {
	if e := s.verify(); e != nil {
		s.frozen = true
		return e
	}
	if s.state.checkpoint.tail.Sequence >= decisionRecordLimit {
		s.frozen = true
		return ErrContinuity
	}
	e := encoder{}
	e.u32(0)
	e.u64(s.state.checkpoint.tail.Sequence + 1)
	e.WriteByte(kind)
	e.Write(s.state.checkpoint.tail.Digest[:])
	e.Write(generation[:])
	if kind == 2 {
		e.u64(revision)
	}
	binary.BigEndian.PutUint32(e.Bytes()[:4], uint32(e.Len()+32))
	h := sha256.Sum256(e.Bytes())
	e.Write(h[:])
	if s.length+int64(e.Len()) > decisionByteLimit {
		s.frozen = true
		return ErrContinuity
	}
	if err := writeDecisionBytes(s.write, e.Bytes()); err != nil {
		s.frozen = true
		return ErrUnknown
	}
	if s.sync() != nil {
		s.frozen = true
		return ErrUnknown
	}
	s.length += int64(e.Len())
	s.state.checkpoint.tail = Ref{s.state.checkpoint.tail.Sequence + 1, h}
	if kind == 1 {
		s.state.generations[generation] = true
		s.state.scope.generation = generation
	} else {
		s.state.last = revision
	}
	return nil
}

func (s *decisionStore) generation(g ID) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if g == (ID{}) || s.state.generations[g] {
		return ErrContinuity
	}
	return s.appendLocked(1, g, 0)
}
func (s *decisionStore) consume(record decisionRecord) error {
	d := record.decision
	s.mu.Lock()
	defer s.mu.Unlock()
	if record.store != s.state.checkpoint.store || !d.explicit || !d.scope.valid() || d.scope != s.state.scope || d.revision == 0 || d.revision <= s.state.last {
		return ErrUnavailable
	}
	return s.appendLocked(2, d.scope.generation, d.revision)
}
func (s *decisionStore) checkpoint() (decisionCheckpoint, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if e := s.verify(); e != nil {
		s.frozen = true
		return decisionCheckpoint{}, e
	}
	return s.state.checkpoint, nil
}
func (s *decisionStore) close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.frozen = true
	if s.file == nil {
		return nil
	}
	e := s.file.Close()
	s.file = nil
	return e
}
