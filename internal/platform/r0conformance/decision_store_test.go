package r0conformance

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
)

func decisionFixture(t *testing.T) (string, gateScope) {
	t.Helper()
	if runtime.GOOS != "darwin" || runtime.GOARCH != "arm64" {
		t.Skip("actual private journal boundary is Darwin ARM64 only")
	}
	// Existing-file cleanup is deliberately not part of these tests. Retain the
	// fresh evidence directories even on failure, outside the repository.
	root, e := os.MkdirTemp("", "nexora-c37-journal-")
	if e != nil {
		t.Fatal(e)
	}
	root, e = filepath.EvalSymlinks(root)
	if e != nil {
		t.Fatal(e)
	}
	t.Log("retained synthetic journal", root)
	_, d, _ := gateFixture(t)
	return root, d.scope
}

func TestDecisionStoreRestartRejectsReplayAndGenerationReuse(t *testing.T) {
	root, scope := decisionFixture(t)
	s, e := openDecisionStore(root, scope, true, decisionCheckpoint{})
	if e != nil {
		t.Fatal(e)
	}
	if e = s.generation(scope.generation); e != nil {
		t.Fatal(e)
	}
	d := gateDecision{scope, 1, true}
	if e = s.consume(decisionRecord{s.state.checkpoint.store, d}); e != nil {
		t.Fatal(e)
	}
	cp, e := s.checkpoint()
	if e != nil {
		t.Fatal(e)
	}
	if e = s.close(); e != nil {
		t.Fatal(e)
	}
	s, e = openDecisionStore(root, scope, false, cp)
	if e != nil {
		t.Fatal(e)
	}
	defer s.close()
	if s.generation(scope.generation) == nil || s.consume(decisionRecord{s.state.checkpoint.store, d}) == nil {
		t.Fatal("retained generation/decision replay accepted")
	}
	scope.generation = ID{2}
	if e = s.generation(scope.generation); e != nil {
		t.Fatal(e)
	}
	d.scope = scope
	if s.consume(decisionRecord{s.state.checkpoint.store, d}) == nil {
		t.Fatal("decision revision reset at restart")
	}
	d.revision++
	if e = s.consume(decisionRecord{s.state.checkpoint.store, d}); e != nil {
		t.Fatal(e)
	}
}

func TestDecisionStoreCheckpointAndMissingEvidenceFailWithoutWrites(t *testing.T) {
	root, scope := decisionFixture(t)
	s, e := openDecisionStore(root, scope, true, decisionCheckpoint{})
	if e != nil {
		t.Fatal(e)
	}
	old, _ := s.checkpoint()
	if e = s.generation(scope.generation); e != nil {
		t.Fatal(e)
	}
	latest, _ := s.checkpoint()
	s.close()
	path := filepath.Join(root, "journal.bin")
	before, _ := os.ReadFile(path)
	wrong := latest
	wrong.store = ID{99}
	for _, cp := range []decisionCheckpoint{{}, old, wrong} {
		if store, e := openDecisionStore(root, scope, false, cp); e == nil {
			store.close()
			t.Fatal("missing/stale checkpoint accepted")
		}
		after, _ := os.ReadFile(path)
		if !bytes.Equal(before, after) {
			t.Fatal("rejection changed retained evidence")
		}
	}
	missing, _ := decisionFixture(t)
	if _, e = openDecisionStore(missing, scope, false, latest); e == nil {
		t.Fatal("missing journal auto-created")
	}
	if _, e = os.Stat(filepath.Join(missing, "journal.bin")); !os.IsNotExist(e) {
		t.Fatal("resume created file")
	}
	if _, e = openDecisionStore(root, scope, true, decisionCheckpoint{}); e == nil {
		t.Fatal("create overwrote existing journal")
	}
	occupied, _ := decisionFixture(t)
	if e = c35PrivateWrite(filepath.Join(occupied, "retained-marker"), []byte("retain")); e != nil {
		t.Fatal(e)
	}
	if _, e = openDecisionStore(occupied, scope, true, decisionCheckpoint{}); e == nil {
		t.Fatal("occupied directory bootstrapped")
	}
	if _, e = os.Stat(filepath.Join(occupied, "journal.bin")); !os.IsNotExist(e) {
		t.Fatal("rejected bootstrap wrote a journal")
	}
	// A structurally VALID older prefix must not satisfy the latest checkpoint.
	rollback, _ := decisionFixture(t)
	header := int(binary.BigEndian.Uint32(before[8:12]))
	if e = os.WriteFile(filepath.Join(rollback, "journal.bin"), before[:header], 0600); e != nil {
		t.Fatal(e)
	}
	if _, e = openDecisionStore(rollback, scope, false, latest); e == nil {
		t.Fatal("valid older snapshot accepted")
	}
}

func TestDecisionStoreParserRejectsTamperingAndLimits(t *testing.T) {
	root, scope := decisionFixture(t)
	s, e := openDecisionStore(root, scope, true, decisionCheckpoint{})
	if e != nil {
		t.Fatal(e)
	}
	s.generation(scope.generation)
	s.consume(decisionRecord{s.state.checkpoint.store, gateDecision{scope, 1, true}})
	s.close()
	b, e := os.ReadFile(filepath.Join(root, "journal.bin"))
	if e != nil {
		t.Fatal(e)
	}
	if _, e = parseDecisionStore(b); e != nil {
		t.Fatal("valid retained bytes rejected", e)
	}
	for _, at := range []int{0, 8, 12, len(b) - 1} {
		bad := append([]byte(nil), b...)
		bad[at] ^= 1
		if _, e = parseDecisionStore(bad); e == nil {
			t.Fatal("tampered bytes accepted", at)
		}
	}
	for _, end := range []int{0, 11, len(b) - 1} {
		if _, e = parseDecisionStore(b[:end]); e == nil {
			t.Fatal("truncated journal accepted")
		}
	}
	if _, e = parseDecisionStore(append(b, 0)); e == nil {
		t.Fatal("trailing byte accepted")
	}
	if _, e = parseDecisionStore(make([]byte, decisionByteLimit+1)); e == nil {
		t.Fatal("byte limit bypassed")
	}
	// Rehash an otherwise intact record: semantic validation must still reject
	// unknown kinds, replayed generation and non-monotonic decision revisions.
	header := int(binary.BigEndian.Uint32(b[8:12]))
	first := int(binary.BigEndian.Uint32(b[header:]))
	last := header + first
	for _, mutate := range []func([]byte){
		func(v []byte) { v[last+12] = 255 },
		func(v []byte) { binary.BigEndian.PutUint64(v[last+77:last+85], 0) },
		func(v []byte) { v[last+45] = 99 },
	} {
		bad := append([]byte(nil), b...)
		mutate(bad)
		hash := sha256.Sum256(bad[last : len(bad)-32])
		copy(bad[len(bad)-32:], hash[:])
		if _, e = parseDecisionStore(bad); e == nil {
			t.Fatal("rehashing hid invalid semantics")
		}
	}
}

func TestDecisionStoreActualProcessRestart(t *testing.T) {
	if root := os.Getenv("NEXORA_C37_CHILD_ROOT"); root != "" {
		b, e := os.ReadFile(filepath.Join(root, "expected-checkpoint.bin"))
		if e != nil || len(b) != 72 {
			t.Fatal("checkpoint fixture unavailable")
		}
		var cp decisionCheckpoint
		copy(cp.store[:], b[:32])
		cp.tail.Sequence = binary.BigEndian.Uint64(b[32:40])
		copy(cp.tail.Digest[:], b[40:])
		_, old, _ := gateFixture(t)
		scope := old.scope
		scope.generation = ID{2}
		d, e := openDurableGate(root, scope, false, cp)
		if e != nil {
			t.Fatal(e)
		}
		defer d.close()
		if d.snapshot().state != gateClosed {
			t.Fatal("child started open")
		}
		if _, e = d.begin(decisionRecord{d.store.state.checkpoint.store, old}); e == nil {
			t.Fatal("old process decision accepted")
		}
		old.scope = scope
		if _, e = d.begin(decisionRecord{d.store.state.checkpoint.store, old}); e == nil {
			t.Fatal("consumed revision accepted by new process")
		}
		old.revision++
		ticket, e := d.begin(decisionRecord{d.store.state.checkpoint.store, old})
		if e != nil {
			t.Fatal(e)
		}
		if e = d.finish(ticket, gateFacts{scope, gateAllowed, gateAllowed, gateAllowed}); e != nil {
			t.Fatal(e)
		}
		return
	}
	root, scope := decisionFixture(t)
	d, e := openDurableGate(root, scope, true, decisionCheckpoint{})
	if e != nil {
		t.Fatal(e)
	}
	if _, e = d.begin(decisionRecord{d.store.state.checkpoint.store, gateDecision{scope, 1, true}}); e != nil {
		t.Fatal(e)
	}
	cp, e := d.checkpoint()
	if e != nil {
		t.Fatal(e)
	}
	if e = d.close(); e != nil {
		t.Fatal(e)
	}
	b := make([]byte, 72)
	copy(b, cp.store[:])
	binary.BigEndian.PutUint64(b[32:40], cp.tail.Sequence)
	copy(b[40:], cp.tail.Digest[:])
	if e = c35PrivateWrite(filepath.Join(root, "expected-checkpoint.bin"), b); e != nil {
		t.Fatal(e)
	}
	executable, e := os.Executable()
	if e != nil {
		t.Fatal(e)
	}
	cmd := exec.Command(executable, "-test.run=^TestDecisionStoreActualProcessRestart$", "-test.timeout=15s")
	cmd.Env = append(os.Environ(), "NEXORA_C37_CHILD_ROOT="+root)
	if out, e := cmd.CombinedOutput(); e != nil {
		t.Fatal("new test process failed", e, string(out))
	}
	after, e := os.ReadFile(filepath.Join(root, "journal.bin"))
	if e != nil {
		t.Fatal(e)
	}
	state, e := parseDecisionStore(after)
	if e != nil || state.last != 2 || state.scope.generation != (ID{2}) || state.checkpoint.tail.Sequence != 4 {
		t.Fatal("child evidence missing", e)
	}
	if _, e = openDecisionStore(root, scope, false, cp); e == nil {
		t.Fatal("old parent checkpoint accepted after child writes")
	}
}

func TestDecisionStoreShortWritesSyncFailureFreeze(t *testing.T) {
	for _, mode := range []string{"short", "zero", "partial-error", "sync"} {
		t.Run(mode, func(t *testing.T) {
			root, scope := decisionFixture(t)
			s, e := openDecisionStore(root, scope, true, decisionCheckpoint{})
			if e != nil {
				t.Fatal(e)
			}
			defer s.close()
			if e = s.generation(scope.generation); e != nil {
				t.Fatal(e)
			}
			calls := 0
			if mode == "sync" {
				s.sync = func() error { return io.ErrUnexpectedEOF }
			} else {
				s.write = func(b []byte) (int, error) {
					calls++
					switch mode {
					case "zero":
						return 0, nil
					case "partial-error":
						n, e := s.file.Write(b[:1])
						if e != nil {
							return n, e
						}
						return n, io.ErrUnexpectedEOF
					default:
						if len(b) > 3 {
							b = b[:3]
						}
						return s.file.Write(b)
					}
				}
			}
			e = s.consume(decisionRecord{s.state.checkpoint.store, gateDecision{scope, 1, true}})
			if mode == "short" {
				if e != nil || calls < 2 {
					t.Fatal("short writes not completed", e)
				}
				return
			}
			if !errors.Is(e, ErrUnknown) || !s.frozen {
				t.Fatal("uncertain write did not freeze", e)
			}
			st, _ := s.file.Stat()
			size := st.Size()
			if s.consume(decisionRecord{s.state.checkpoint.store, gateDecision{scope, 2, true}}) == nil {
				t.Fatal("frozen writer retried")
			}
			after, _ := s.file.Stat()
			if after.Size() != size {
				t.Fatal("retry changed failed evidence")
			}
			if _, e = s.checkpoint(); e == nil {
				t.Fatal("uncertain bytes advertised as durable checkpoint")
			}
		})
	}
}

func TestDecisionStoreFilesystemBoundaryAndCapacity(t *testing.T) {
	root, scope := decisionFixture(t)
	s, e := openDecisionStore(root, scope, true, decisionCheckpoint{})
	if e != nil {
		t.Fatal(e)
	}
	defer s.close()
	if other, e := openDecisionStore(root, scope, false, s.state.checkpoint); e == nil {
		other.close()
		t.Fatal("second writer admitted")
	}
	if e = os.Chmod(filepath.Join(root, "journal.bin"), 0644); e != nil {
		t.Fatal(e)
	}
	if s.generation(scope.generation) == nil || !s.frozen {
		t.Fatal("unsafe mode accepted")
	}
	linkRoot, _ := decisionFixture(t)
	link := filepath.Join(linkRoot, "journal.bin")
	if e = os.Symlink(filepath.Join(root, "journal.bin"), link); e != nil {
		t.Fatal(e)
	}
	if _, e = openDecisionStore(linkRoot, scope, false, s.state.checkpoint); e == nil {
		t.Fatal("symlink journal admitted")
	}
	unsafeRoot, _ := decisionFixture(t)
	if e = os.Chmod(unsafeRoot, 0755); e != nil {
		t.Fatal(e)
	}
	if _, e = openDecisionStore(unsafeRoot, scope, true, decisionCheckpoint{}); e == nil {
		t.Fatal("unsafe directory admitted")
	}
	capRoot, _ := decisionFixture(t)
	capStore, e := openDecisionStore(capRoot, scope, true, decisionCheckpoint{})
	if e != nil {
		t.Fatal(e)
	}
	defer capStore.close()
	if e = capStore.generation(scope.generation); e != nil {
		t.Fatal(e)
	}
	for i := uint64(1); i < decisionRecordLimit; i++ {
		if e = capStore.consume(decisionRecord{capStore.state.checkpoint.store, gateDecision{scope, i, true}}); e != nil {
			t.Fatal("premature capacity failure", i, e)
		}
	}
	before, _ := capStore.file.Stat()
	if capStore.consume(decisionRecord{capStore.state.checkpoint.store, gateDecision{scope, decisionRecordLimit, true}}) == nil {
		t.Fatal("record limit bypassed")
	}
	after, _ := capStore.file.Stat()
	if before.Size() != after.Size() {
		t.Fatal("capacity failure wrote bytes")
	}
}

func TestDecisionStoreReplacementAndWrongScopeAreRejected(t *testing.T) {
	root, scope := decisionFixture(t)
	s, e := openDecisionStore(root, scope, true, decisionCheckpoint{})
	if e != nil {
		t.Fatal(e)
	}
	cp, e := s.checkpoint()
	if e != nil {
		t.Fatal(e)
	}
	s.close()
	wrong := scope
	wrong.project = "different-project"
	if other, e := openDecisionStore(root, wrong, false, cp); e == nil {
		other.close()
		t.Fatal("cross-scope resume admitted")
	}
	s, e = openDecisionStore(root, scope, false, cp)
	if e != nil {
		t.Fatal(e)
	}
	defer s.close()
	path := filepath.Join(root, "journal.bin")
	b, e := os.ReadFile(path)
	if e != nil {
		t.Fatal(e)
	}
	if e = os.Rename(path, filepath.Join(root, "journal.original.bin")); e != nil {
		t.Fatal(e)
	}
	if e = c35PrivateWrite(path, b); e != nil {
		t.Fatal(e)
	}
	if _, e = s.checkpoint(); e == nil || !s.frozen {
		t.Fatal("same bytes hid replaced inode")
	}
}
