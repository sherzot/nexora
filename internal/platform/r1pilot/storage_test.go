package r1pilot

import (
	"context"
	"errors"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/sherzot/nexora/internal/inference"
	"strings"
	"testing"
)

func TestSQLErrorsAreRedacted(t *testing.T) {
	for _, tc := range []struct {
		message string
		want    error
	}{{"DENIED", inference.ErrDenied}, {"UNKNOWN", inference.ErrUnknown}, {"CONFLICT", inference.ErrConflict}, {"CAPACITY", inference.ErrCapacity}, {"CONTINUITY", inference.ErrContinuity}, {"BUSY", inference.ErrBusy}, {"password private database diagnostic", inference.ErrUnavailable}} {
		e := sqlError(&pgconn.PgError{Message: tc.message, Detail: "PRIVATE SECRET"})
		if !errors.Is(e, tc.want) || strings.Contains(e.Error(), "PRIVATE") {
			t.Fatal(e)
		}
	}
	if sqlError(nil) != nil {
		t.Fatal("nil changed")
	}
}
func TestForgedPeerCannotReachStorage(t *testing.T) {
	p := &Pilot{settings: Settings{UID: 501, GID: 20}}
	_, e := p.Handle(context.Background(), Account{UID: 502, GID: 20}, Request{Version: 1, Operation: "lookup", Token: strings.Repeat("1", 64)})
	if !errors.Is(e, inference.ErrDenied) {
		t.Fatal(e)
	}
}
func TestFrozenWriterDoesNotReachDatabase(t *testing.T) {
	p := &Pilot{frozen: true}
	b := boundPort{p: p}
	if _, e := b.Issue(context.Background(), inference.Intent{}); !errors.Is(e, inference.ErrUnknown) {
		t.Fatal(e)
	}
	if _, e := b.Execute(context.Background(), inference.Intent{}, strings.Repeat("1", 64)); !errors.Is(e, inference.ErrUnknown) {
		t.Fatal(e)
	}
}
func TestRecordProjectionPreservesNullableUsage(t *testing.T) {
	r := dbRecord{State: "Finished", Outcome: "Indeterminate", Effect: "may_have_run"}.result(true)
	if r.InputTokens != nil || r.OutputTokens != nil || r.Outcome != "Indeterminate" || !r.Replay {
		t.Fatal(r)
	}
}

func TestAbortKeepsAcknowledgedWitnessAndPendingPrepareWins(t *testing.T) {
	p := &Pilot{j: &journal{entries: []journalEntry{{Token: "a", Kind: "outcome", Data: "accepted"}, {Token: "a", Kind: "prepare", Data: "accepted"}, {Token: "a", Kind: "abort"}}}}
	if p.latest()["a"].Data != "accepted" || p.latest()["a"].Kind != "outcome" {
		t.Fatal("known rollback erased witness")
	}
	p.j.entries = append(p.j.entries, journalEntry{Token: "a", Kind: "prepare", Data: "accepted"})
	if p.latest()["a"].Kind != "prepare" {
		t.Fatal("unknown write not retained")
	}
}
func TestWitnessRejectsMaterialAndTerminalCorruption(t *testing.T) {
	x := int64(1)
	a := dbRecord{Token: "t", Child: "child", Parent: "parent", Material: "full bytes", State: "Finished", Outcome: "Succeeded", Effect: "response_observed", Revision: 4, TextDigest: "digest", Input: &x, Output: &x}
	if !sameWitness(a, a) {
		t.Fatal("self mismatch")
	}
	b := a
	b.Material = "other bytes"
	if sameWitness(a, b) {
		t.Fatal("material substitution")
	}
	b = a
	b.Outcome = "Indeterminate"
	if sameWitness(a, b) {
		t.Fatal("terminal rewrite")
	}
	b = a
	b.Output = nil
	if sameWitness(a, b) {
		t.Fatal("missing usage treated as observed")
	}
	b = a
	b.TextDigest = "other digest"
	if sameWitness(a, b) {
		t.Fatal("result alteration")
	}
}
