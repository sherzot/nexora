package r0conformance

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"io"
	"os"
	"path/filepath"
	"sync"
)

var ErrContinuity = errors.New("r0conformance: continuity blocked")

type Durability uint8

const (
	FailedBeforeWrite Durability = iota
	Durable
	UnknownAfterPossibleWrite
)

type Ref struct {
	Sequence uint64
	Digest   ID
}
type Outcome struct {
	Disposition          byte
	Run, Event, Evidence ID
}
type Snapshot struct {
	Namespace   []byte
	Token       ID
	Intent      []byte
	Disposition byte
	Outcome     Outcome
	Prepare     ID
}
type logical struct {
	frames map[byte]frame
	size   int
}
type frame struct {
	kind    byte
	payload []byte
	ref     Ref
}
type Witness struct {
	mu         sync.Mutex
	sessionMu  sync.Mutex
	file       *os.File
	path       string
	generation ID
	tail       Ref
	records    map[string]*logical
	global     int
	frozen     bool
	write      func([]byte) (int, error)
	sync       func() error
	length     int64
}

func NewWitness(root string, generation ID, create bool) (*Witness, error) {
	if generation == (ID{}) {
		return nil, ErrFormat
	}
	f, e := openJournal(root, create)
	if e != nil {
		return nil, ErrContinuity
	}
	w := &Witness{file: f, path: filepath.Join(root, "journal.bin"), generation: generation, records: map[string]*logical{}, write: f.Write, sync: f.Sync}
	ok := false
	defer func() {
		if !ok {
			f.Close()
		}
	}()
	if create {
		h := make([]byte, 44)
		copy(h, "NXWJ0001")
		copy(h[8:], generation[:])
		binary.BigEndian.PutUint32(h[40:], 44)
		if _, e = f.Write(h); e != nil {
			return nil, ErrContinuity
		}
		if e = f.Sync(); e != nil {
			return nil, ErrContinuity
		}
		if e = syncDirectory(root); e != nil {
			return nil, ErrContinuity
		}
	}
	if e = w.load(); e != nil {
		return nil, e
	}
	ok = true
	return w, nil
}
func (w *Witness) load() error {
	if _, e := w.file.Seek(0, io.SeekStart); e != nil {
		return e
	}
	info, e := w.file.Stat()
	if e != nil || info.Size() < 44 || info.Size() > 67108864 {
		return ErrContinuity
	}
	b, e := io.ReadAll(io.LimitReader(w.file, 67108865))
	if e != nil || len(b) > 67108864 {
		return ErrContinuity
	}
	if string(b[:8]) != "NXWJ0001" || !bytes.Equal(b[8:40], w.generation[:]) || binary.BigEndian.Uint32(b[40:44]) != 44 {
		return ErrContinuity
	}
	w.tail = Ref{Digest: sha256.Sum256(b[:44])}
	w.global = 44
	w.length = info.Size()
	for off := 44; off < len(b); {
		if len(b)-off < 81 {
			return ErrContinuity
		}
		n := int(binary.BigEndian.Uint32(b[off:]))
		if n < 81 || n > 16384 || n > len(b)-off {
			return ErrContinuity
		}
		f := b[off : off+n]
		seq := binary.BigEndian.Uint64(f[4:12])
		payloadLen := int(binary.BigEndian.Uint32(f[45:49]))
		digest := sha256.Sum256(f[:n-32])
		if seq != w.tail.Sequence+1 || payloadLen != n-81 || !bytes.Equal(f[13:45], w.tail.Digest[:]) || !bytes.Equal(f[n-32:], digest[:]) {
			return ErrContinuity
		}
		ref := Ref{seq, digest}
		if e = w.validate(f[12], f[49:n-32], n, ref, true); e != nil {
			return e
		}
		w.tail = ref
		off += n
	}
	_, e = w.file.Seek(0, io.SeekEnd)
	return e
}
func base(ns []byte, t ID) []byte { e := encoder{}; e.lp(string(ns)); e.Write(t[:]); return e.Bytes() }
func payloadKey(b []byte) (string, int, error) {
	d := decoder{b: b}
	ns := []byte(d.lp())
	t := d.take(32)
	if d.err != nil || !validNamespace(ns) || bytes.Equal(t, make([]byte, 32)) {
		return "", 0, ErrFormat
	}
	return string(b[:d.off]), d.off, nil
}
func (w *Witness) validate(kind byte, p []byte, size int, ref Ref, install bool) error {
	if kind == 5 {
		if len(p) != 64 || !bytes.Equal(p[:32], w.generation[:]) || w.global+size > 1572864 {
			return ErrContinuity
		}
		if install {
			w.global += size
		}
		return nil
	}
	key, off, e := payloadKey(p)
	if e != nil {
		return e
	}
	l := w.records[key]
	if l == nil {
		if kind != 1 || len(w.records) >= 1000 {
			return ErrContinuity
		}
		l = &logical{frames: map[byte]frame{}}
	}
	if _, exists := l.frames[kind]; exists {
		return ErrContinuity
	}
	if size+l.size > 16384 {
		return ErrContinuity
	}
	rest := p[off:]
	switch kind {
	case 1:
		if len(rest) != 4 || binary.BigEndian.Uint32(rest) != 65536 {
			return ErrFormat
		}
	case 2:
		prior, ok := l.frames[1]
		if !ok || len(rest) != 41 || rest[0] != 1 || binary.BigEndian.Uint64(rest[1:9]) != prior.ref.Sequence || !bytes.Equal(rest[9:], prior.ref.Digest[:]) {
			return ErrContinuity
		}
	case 3:
		if _, ok := l.frames[2]; !ok {
			return ErrContinuity
		}
		d := decoder{b: rest}
		intent := []byte(d.lp())
		hash := d.take(32)
		generation := d.take(32)
		h := sha256.Sum256(intent)
		if _, e = DecodeIntent(intent); e != nil || d.err != nil || d.off != len(rest) || !bytes.Equal(hash, h[:]) || !bytes.Equal(generation, w.generation[:]) {
			return ErrFormat
		}
	case 4:
		prior, ok := l.frames[3]
		if !ok {
			return ErrContinuity
		}
		d := decoder{b: rest}
		disp := d.take(1)
		present := d.take(1)
		if d.err != nil || len(disp) != 1 || len(present) != 1 || disp[0] != 1 && disp[0] != 2 || present[0] > 1 {
			return ErrFormat
		}
		if present[0] == 1 {
			run := d.take(32)
			if bytes.Equal(run, make([]byte, 32)) {
				return ErrFormat
			}
		}
		event, ev := d.take(32), d.take(32)
		seq := d.take(8)
		hash := d.take(32)
		gen := d.take(32)
		if d.err != nil || d.off != len(rest) || present[0] != byte(2-disp[0]) || bytes.Equal(event, make([]byte, 32)) || bytes.Equal(ev, make([]byte, 32)) || binary.BigEndian.Uint64(seq) != prior.ref.Sequence || !bytes.Equal(hash, prior.ref.Digest[:]) || !bytes.Equal(gen, w.generation[:]) {
			return ErrContinuity
		}
	default:
		return ErrFormat
	}
	if install {
		l.size += size
		l.frames[kind] = frame{kind, append([]byte(nil), p...), ref}
		w.records[key] = l
	}
	return nil
}
func (w *Witness) append(kind byte, p []byte) (Ref, Durability, error) {
	if w == nil {
		return Ref{}, FailedBeforeWrite, ErrContinuity
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if w == nil || w.frozen || w.file == nil {
		return Ref{}, FailedBeforeWrite, ErrContinuity
	}
	if e := w.checkFile(); e != nil {
		w.frozen = true
		return Ref{}, FailedBeforeWrite, e
	}
	key, _, e := payloadKey(p)
	if kind == 5 {
		key = ""
		e = nil
	}
	if e != nil {
		return Ref{}, FailedBeforeWrite, e
	}
	if l := w.records[key]; l != nil {
		if old, ok := l.frames[kind]; ok {
			if bytes.Equal(old.payload, p) {
				if e := w.verifyDisk(); e != nil {
					w.frozen = true
					return Ref{}, FailedBeforeWrite, e
				}
				return old.ref, Durable, nil
			}
			w.frozen = true
			return Ref{}, FailedBeforeWrite, ErrContinuity
		}
	}
	n := 81 + len(p)
	ref := Ref{Sequence: w.tail.Sequence + 1}
	if e = w.validate(kind, p, n, ref, false); e != nil {
		w.frozen = true
		return Ref{}, FailedBeforeWrite, e
	}
	dir, de := os.Lstat(filepath.Dir(w.path))
	if de != nil || !dir.IsDir() || dir.Mode().Perm() != 0700 {
		w.frozen = true
		return Ref{}, FailedBeforeWrite, ErrContinuity
	}
	info, e := os.Lstat(w.path)
	stat, se := w.file.Stat()
	if e != nil || se != nil || !os.SameFile(info, stat) || info.Mode().Perm() != 0600 || stat.Size()+int64(n) > 67108864 {
		w.frozen = true
		return Ref{}, FailedBeforeWrite, ErrContinuity
	}
	b := make([]byte, n)
	binary.BigEndian.PutUint32(b, uint32(n))
	binary.BigEndian.PutUint64(b[4:], ref.Sequence)
	b[12] = kind
	copy(b[13:], w.tail.Digest[:])
	binary.BigEndian.PutUint32(b[45:], uint32(len(p)))
	copy(b[49:], p)
	ref.Digest = sha256.Sum256(b[:n-32])
	copy(b[n-32:], ref.Digest[:])
	written := 0
	for written < len(b) {
		k, e := w.write(b[written:])
		if k < 0 || k > len(b)-written || k == 0 || e != nil {
			w.frozen = true
			return Ref{}, UnknownAfterPossibleWrite, ErrContinuity
		}
		written += k
	}
	if e = w.sync(); e != nil {
		w.frozen = true
		return Ref{}, UnknownAfterPossibleWrite, ErrContinuity
	}
	if e = w.validate(kind, p, n, ref, true); e != nil {
		w.frozen = true
		return Ref{}, UnknownAfterPossibleWrite, e
	}
	w.tail = ref
	w.length += int64(n)
	return ref, Durable, nil
}
func (w *Witness) ReserveIssue(ns []byte, t ID) (Ref, Durability, error) {
	e := encoder{}
	e.Write(base(ns, t))
	e.u32(65536)
	return w.append(1, e.Bytes())
}
func (w *Witness) RecordIssue(ns []byte, t ID, r Ref) (Ref, Durability, error) {
	e := encoder{}
	e.Write(base(ns, t))
	e.WriteByte(1)
	e.u64(r.Sequence)
	e.Write(r.Digest[:])
	return w.append(2, e.Bytes())
}
func (w *Witness) PrepareIntent(ns []byte, t ID, intent []byte) (Ref, Durability, error) {
	e := encoder{}
	e.Write(base(ns, t))
	e.lp(string(intent))
	h := sha256.Sum256(intent)
	e.Write(h[:])
	e.Write(w.generation[:])
	return w.append(3, e.Bytes())
}
func (w *Witness) RecordOutcome(ns []byte, t ID, o Outcome, r Ref) (Ref, Durability, error) {
	e := encoder{}
	e.Write(base(ns, t))
	e.WriteByte(o.Disposition)
	if o.Disposition == 1 {
		e.WriteByte(1)
		e.Write(o.Run[:])
	} else {
		e.WriteByte(0)
	}
	e.Write(o.Event[:])
	e.Write(o.Evidence[:])
	e.u64(r.Sequence)
	e.Write(r.Digest[:])
	e.Write(w.generation[:])
	return w.append(4, e.Bytes())
}
func (w *Witness) VerifyContinuity(rows []Snapshot) error {
	if w == nil {
		return ErrContinuity
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.file == nil || w.checkFile() != nil || w.verifyDisk() != nil {
		w.frozen = true
		return ErrContinuity
	}
	if w == nil || w.frozen || len(rows) != len(w.records) {
		return ErrContinuity
	}
	seen := map[string]bool{}
	for _, s := range rows {
		key := string(base(s.Namespace, s.Token))
		if seen[key] {
			return ErrContinuity
		}
		seen[key] = true
		l := w.records[key]
		if l == nil {
			return ErrContinuity
		}
		if _, ok := l.frames[2]; !ok {
			return ErrContinuity
		}
		p, prepared := l.frames[3]
		out, final := l.frames[4]
		if s.Disposition == 0 {
			if prepared || final {
				return ErrContinuity
			}
			continue
		}
		if !prepared || !final || p.ref.Digest != s.Prepare {
			return ErrContinuity
		}
		_, off, _ := payloadKey(p.payload)
		d := decoder{b: p.payload[off:]}
		if !MaterialEqual([]byte(d.lp()), s.Intent) {
			return ErrContinuity
		}
		e := encoder{}
		e.Write(base(s.Namespace, s.Token))
		e.WriteByte(s.Outcome.Disposition)
		if s.Outcome.Disposition == 1 {
			e.WriteByte(1)
			e.Write(s.Outcome.Run[:])
		} else {
			e.WriteByte(0)
		}
		e.Write(s.Outcome.Event[:])
		e.Write(s.Outcome.Evidence[:])
		e.u64(p.ref.Sequence)
		e.Write(p.ref.Digest[:])
		e.Write(w.generation[:])
		if s.Disposition != s.Outcome.Disposition || !bytes.Equal(e.Bytes(), out.payload) {
			return ErrContinuity
		}
	}
	return nil
}
func (w *Witness) Close() error {
	if w == nil {
		return nil
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	if w == nil || w.file == nil {
		return nil
	}
	w.frozen = true
	e := w.file.Close()
	w.file = nil
	return e
}

// This receipt records a conformance continuity observation, not owner authority.
func (w *Witness) recordSession(digest ID) (Ref, Durability, error) {
	e := encoder{}
	e.Write(w.generation[:])
	e.Write(digest[:])
	return w.append(5, e.Bytes())
}

func (w *Witness) checkFile() error {
	if w.file == nil {
		return ErrContinuity
	}
	root, e := os.Lstat(filepath.Dir(w.path))
	if e != nil || !root.IsDir() || root.Mode().Perm() != 0700 {
		return ErrContinuity
	}
	path, e := os.Lstat(w.path)
	if e != nil {
		return ErrContinuity
	}
	info, e := w.file.Stat()
	if e != nil || !os.SameFile(path, info) || path.Mode().Perm() != 0600 || info.Size() != w.length {
		return ErrContinuity
	}
	return nil
}
func (w *Witness) verifyDisk() error {
	if w.length < 44 || w.length > 67108864 {
		return ErrContinuity
	}
	b := make([]byte, int(w.length))
	if _, e := w.file.ReadAt(b, 0); e != nil {
		return ErrContinuity
	}
	if string(b[:8]) != "NXWJ0001" || !bytes.Equal(b[8:40], w.generation[:]) || binary.BigEndian.Uint32(b[40:44]) != 44 {
		return ErrContinuity
	}
	tail := Ref{Digest: sha256.Sum256(b[:44])}
	for off := 44; off < len(b); {
		if len(b)-off < 81 {
			return ErrContinuity
		}
		n := int(binary.BigEndian.Uint32(b[off:]))
		if n < 81 || n > 16384 || n > len(b)-off {
			return ErrContinuity
		}
		f := b[off : off+n]
		h := sha256.Sum256(f[:n-32])
		if binary.BigEndian.Uint64(f[4:12]) != tail.Sequence+1 || !bytes.Equal(f[13:45], tail.Digest[:]) || int(binary.BigEndian.Uint32(f[45:49])) != n-81 || !bytes.Equal(f[n-32:], h[:]) {
			return ErrContinuity
		}
		tail = Ref{tail.Sequence + 1, h}
		off += n
	}
	if tail != w.tail {
		return ErrContinuity
	}
	return nil
}
func (w *Witness) prepared(ns []byte, t ID) (frame, bool) {
	w.mu.Lock()
	defer w.mu.Unlock()
	l := w.records[string(base(ns, t))]
	if l == nil {
		return frame{}, false
	}
	p, ok := l.frames[3]
	p.payload = append([]byte(nil), p.payload...)
	return p, ok
}
