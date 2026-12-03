package r0conformance

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
)

func TestDurableGateRestartStartsClosedAndConsumesBeforeChecks(t *testing.T) {
	root, scope := decisionFixture(t)
	d, e := openDurableGate(root, scope, true, decisionCheckpoint{})
	if e != nil {
		t.Fatal(e)
	}
	decision := gateDecision{scope, 1, true}
	facts := gateFacts{scope, gateAllowed, gateAllowed, gateAllowed}
	ticket, e := d.begin(decisionRecord{d.store.state.checkpoint.store, decision})
	if e != nil {
		t.Fatal(e)
	}
	if d.snapshot().state != gateChecking {
		t.Fatal("consumption alone opened session")
	}
	facts.permission = gateDenied
	if d.finish(ticket, facts) == nil {
		t.Fatal("denied permission accepted")
	}
	cp, e := d.checkpoint()
	if e != nil {
		t.Fatal(e)
	}
	if e = d.close(); e != nil {
		t.Fatal(e)
	}
	scope.generation = ID{2}
	d, e = openDurableGate(root, scope, false, cp)
	if e != nil {
		t.Fatal(e)
	}
	defer d.close()
	if d.snapshot().state != gateClosed {
		t.Fatal("restart retained open state")
	}
	if _, e = d.begin(decisionRecord{d.store.state.checkpoint.store, decision}); e == nil {
		t.Fatal("old generation accepted")
	}
	decision.scope = scope
	if _, e = d.begin(decisionRecord{d.store.state.checkpoint.store, decision}); e == nil {
		t.Fatal("failed decision consumption lost on restart")
	}
	decision.revision++
	ticket, e = d.begin(decisionRecord{d.store.state.checkpoint.store, decision})
	if e != nil {
		t.Fatal(e)
	}
	facts.scope = scope
	facts.permission = gateAllowed
	if e = d.finish(ticket, facts); e != nil || d.snapshot().state != gateOpen {
		t.Fatal("fresh explicit verified attempt failed", e)
	}
}

func TestDurableGateSyncAcknowledgementPrecedesAnyOpening(t *testing.T) {
	root, scope := decisionFixture(t)
	d, e := openDurableGate(root, scope, true, decisionCheckpoint{})
	if e != nil {
		t.Fatal(e)
	}
	defer d.close()
	start, release := make(chan struct{}), make(chan struct{})
	d.store.sync = func() error { close(start); <-release; return io.ErrUnexpectedEOF }
	done := make(chan error, 1)
	go func() {
		_, e := d.begin(decisionRecord{d.store.state.checkpoint.store, gateDecision{scope, 1, true}})
		done <- e
	}()
	<-start
	// Access the separately synchronized MODEL view while the outer begin is
	// blocked on sync. It must already be frozen, not temporarily open.
	if d.gate.snapshot().state == gateOpen {
		t.Fatal("gate opened before durable acknowledgement")
	}
	close(release)
	if e = <-done; !errors.Is(e, ErrUnknown) {
		t.Fatal("uncertain sync not reported", e)
	}
	if d.snapshot().state != gateFrozen {
		t.Fatal("failed sync did not freeze gate")
	}
	facts := gateFacts{scope, gateAllowed, gateAllowed, gateAllowed}
	if d.finish(gateTicket{}, facts) == nil {
		t.Fatal("failed consumption opened gate")
	}
}

func TestDurableGateConcurrentDecisionHasOneConsumption(t *testing.T) {
	root, scope := decisionFixture(t)
	d, e := openDurableGate(root, scope, true, decisionCheckpoint{})
	if e != nil {
		t.Fatal(e)
	}
	defer d.close()
	var wins atomic.Int32
	var wg sync.WaitGroup
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, e := d.begin(decisionRecord{d.store.state.checkpoint.store, gateDecision{scope, 1, true}}); e == nil {
				wins.Add(1)
			}
		}()
	}
	wg.Wait()
	cp, e := d.checkpoint()
	if e != nil || wins.Load() != 1 || cp.tail.Sequence != 2 {
		t.Fatal("duplicate decision consumed", wins.Load(), cp.tail.Sequence, e)
	}
	// Duplicate requests fail closed and supersede the winner's pending ticket;
	// exactly-one consumption does not promise that a session will open.
	if d.snapshot().state == gateOpen {
		t.Fatal("parallel requests manufactured authority")
	}
}

func TestDurableGateInvalidationAndCorruptEvidenceCannotReopen(t *testing.T) {
	root, scope := decisionFixture(t)
	d, e := openDurableGate(root, scope, true, decisionCheckpoint{})
	if e != nil {
		t.Fatal(e)
	}
	defer d.close()
	ticket, e := d.begin(decisionRecord{d.store.state.checkpoint.store, gateDecision{scope, 1, true}})
	if e != nil {
		t.Fatal(e)
	}
	facts := gateFacts{scope, gateAllowed, gateAllowed, gateAllowed}
	d.invalidate(gateRevoked)
	if d.finish(ticket, facts) == nil || d.snapshot().state == gateOpen {
		t.Fatal("stale completion escaped revocation")
	}
	ticket, e = d.begin(decisionRecord{d.store.state.checkpoint.store, gateDecision{scope, 2, true}})
	if e != nil {
		t.Fatal(e)
	}
	// Mutate only this test's NEW isolated journal, preserving its length.
	f, e := os.OpenFile(filepath.Join(root, "journal.bin"), os.O_WRONLY, 0600)
	if e != nil {
		t.Fatal(e)
	}
	_, e = f.WriteAt([]byte("X"), 0)
	f.Close()
	if e != nil {
		t.Fatal(e)
	}
	if d.finish(ticket, facts) == nil || d.snapshot().state != gateFrozen {
		t.Fatal("corruption hidden by cached state")
	}
	if _, e = d.begin(decisionRecord{d.store.state.checkpoint.store, gateDecision{scope, 3, true}}); e == nil {
		t.Fatal("corrupt writer retried")
	}
}

func TestDurableGateNoImplicitBootstrapOrGenerationReuse(t *testing.T) {
	root, scope := decisionFixture(t)
	d, e := openDurableGate(root, scope, true, decisionCheckpoint{})
	if e != nil {
		t.Fatal(e)
	}
	cp, e := d.checkpoint()
	if e != nil {
		t.Fatal(e)
	}
	d.close()
	before, e := os.ReadFile(filepath.Join(root, "journal.bin"))
	if e != nil {
		t.Fatal(e)
	}
	if _, e = openDurableGate(root, scope, false, cp); e == nil {
		t.Fatal("same process generation reused")
	}
	after, _ := os.ReadFile(filepath.Join(root, "journal.bin"))
	if string(before) != string(after) {
		t.Fatal("rejected generation appended evidence")
	}
	scope.generation = ID{2}
	if _, e = openDurableGate(root, scope, false, decisionCheckpoint{}); e == nil {
		t.Fatal("checkpoint inferred from disk")
	}
}

func TestDurableGateRejectsDecisionFromAnotherStore(t *testing.T) {
	root, scope := decisionFixture(t)
	d, e := openDurableGate(root, scope, true, decisionCheckpoint{})
	if e != nil {
		t.Fatal(e)
	}
	defer d.close()
	before, e := d.checkpoint()
	if e != nil {
		t.Fatal(e)
	}
	if _, e = d.begin(decisionRecord{ID{99}, gateDecision{scope, 1, true}}); e == nil {
		t.Fatal("foreign store decision admitted")
	}
	after, e := d.checkpoint()
	if e != nil || before != after || d.snapshot().state == gateOpen {
		t.Fatal("foreign decision changed evidence")
	}
}
