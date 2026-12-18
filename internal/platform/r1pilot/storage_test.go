package r1pilot

import (
	"context"
	"encoding/json"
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

func TestPendingPrepareRetainsAcknowledgedFloor(t *testing.T) {
	prior := dbRecord{Token: "token", Child: "child", Parent: "parent", Material: "canonical", Revision: 3, State: "Running", Effect: "may_have_run", Claim: "claim"}
	body, _ := json.Marshal(prior)
	entry := journalEntry{Kind: "prepare", Token: "token", Operation: "finish", Data: string(body)}
	if pendingContinuity(entry, prior, true) != nil {
		t.Fatal("unchanged prior rejected")
	}
	ahead := prior
	ahead.Revision = 4
	ahead.State = "Finished"
	ahead.Outcome = "Indeterminate"
	if pendingContinuity(entry, ahead, true) != nil {
		t.Fatal("ahead DB must remain investigable")
	}
	rollback := prior
	rollback.Revision = 2
	if !errors.Is(pendingContinuity(entry, rollback, true), inference.ErrContinuity) {
		t.Fatal("rollback accepted under pending prepare")
	}
	corrupt := prior
	corrupt.Stop = true
	if pendingContinuity(entry, corrupt, true) == nil {
		t.Fatal("same revision mutation accepted")
	}
	ahead.Material = "different"
	if pendingContinuity(entry, ahead, true) == nil {
		t.Fatal("ahead identity substitution accepted")
	}
	if pendingContinuity(entry, dbRecord{}, false) == nil {
		t.Fatal("acknowledged request disappeared")
	}
	entry.Data = "malformed"
	if pendingContinuity(entry, prior, true) == nil {
		t.Fatal("invalid retained prior accepted")
	}
}
func TestPendingIssueAllowsAbsentUnacknowledgedRequestOnly(t *testing.T) {
	prior := dbRecord{Token: "token", Child: "child", Parent: "parent", Material: "canonical"}
	body, _ := json.Marshal(prior)
	e := journalEntry{Kind: "prepare", Token: "token", Operation: "issue", Data: string(body)}
	if pendingContinuity(e, dbRecord{}, false) != nil {
		t.Fatal("pre-issue absence must freeze Unknown, not claim rollback")
	}
	created := prior
	created.Revision = 1
	created.State = "Created"
	created.Effect = "not_sent"
	if pendingContinuity(e, created, true) != nil {
		t.Fatal("committed issue should be investigable")
	}
	e.Operation = "claim"
	if pendingContinuity(e, dbRecord{}, false) == nil {
		t.Fatal("non-issue cannot lack acknowledged prior")
	}
}

func TestInvalidObservedUsageRemainsUnknown(t *testing.T) {
	negative, zero, positive := int64(-1), int64(0), int64(5)
	for _, pair := range [][2]*int64{{&negative, &positive}, {&positive, &negative}, {nil, &negative}} {
		a, b := validUsage(pair[0], pair[1])
		if a != nil || b != nil {
			t.Fatal("invalid usage became valid")
		}
	}
	a, b := validUsage(&zero, &positive)
	if a == nil || *a != 0 || b == nil || *b != 5 {
		t.Fatal("valid observed zero discarded")
	}
}
func TestRequiredFinishFailureFreezesEvenKnownSQLAbort(t *testing.T) {
	p := &Pilot{}
	for _, e := range []error{inference.ErrUnavailable, inference.ErrDenied, inference.ErrCapacity, inference.ErrContinuity, inference.ErrUnknown} {
		p.frozen = false
		if !errors.Is(p.finishRecordingFailure(e), inference.ErrUnknown) || !p.frozen {
			t.Fatal("required final evidence failure did not freeze", e)
		}
	}
}
