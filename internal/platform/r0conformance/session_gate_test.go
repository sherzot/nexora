package r0conformance

import (
	"errors"
	"sync"
	"testing"
)

func gateFixture(t *testing.T) (*sessionGate, gateDecision, gateFacts) {
	t.Helper()
	s := gateScope{"synthetic-operator", "synthetic-workload", "synthetic-org", "synthetic-project", ID{1}, 1}
	g, e := newSessionGate(s)
	if e != nil {
		t.Fatal(e)
	}
	return g, gateDecision{s, 1, true}, gateFacts{s, gateAllowed, gateAllowed, gateAllowed}
}

func TestGateStartsClosedAndRequiresExplicitDecision(t *testing.T) {
	g, d, facts := gateFixture(t)
	if g.snapshot() != (gateView{gateClosed, gateNoDecision}) {
		t.Fatal("new process model not closed")
	}
	if g.finish(gateTicket{}, facts) == nil || g.snapshot().state != gateClosed {
		t.Fatal("facts alone opened gate")
	}
	d.explicit = false
	if _, e := g.begin(d); e == nil || g.snapshot().state != gateClosed {
		t.Fatal("implicit decision accepted")
	}
}

func TestGateBindsAllScopeFields(t *testing.T) {
	for _, field := range []string{"operator", "workload", "organization", "project", "generation", "policy"} {
		t.Run(field, func(t *testing.T) {
			g, d, facts := gateFixture(t)
			wrong := d.scope
			switch field {
			case "operator":
				wrong.operator = "other"
			case "workload":
				wrong.workload = "other"
			case "organization":
				wrong.organization = "other"
			case "project":
				wrong.project = "other"
			case "generation":
				wrong.generation = ID{2}
			case "policy":
				wrong.policyRevision++
			}
			d.scope = wrong
			if _, e := g.begin(d); e == nil {
				t.Fatal("cross-scope decision accepted")
			}
			d.scope = g.scope
			ticket, e := g.begin(d)
			if e != nil {
				t.Fatal(e)
			}
			facts.scope = wrong
			if g.finish(ticket, facts) == nil || g.snapshot() != (gateView{gateClosed, gateScopeChanged}) {
				t.Fatal("stale/cross-scope facts accepted")
			}
		})
	}
}

func TestGateRejectsUnknownDeniedAndMalformedEvidence(t *testing.T) {
	for _, field := range []string{"permission", "continuity", "custody"} {
		for _, verdict := range []gateVerdict{gateUnknown, gateDenied, 255} {
			g, d, facts := gateFixture(t)
			ticket, e := g.begin(d)
			if e != nil {
				t.Fatal(e)
			}
			state, reason := gateClosed, gatePermissionUnavailable
			switch field {
			case "permission":
				facts.permission = verdict
			case "continuity":
				facts.continuity = verdict
				state, reason = gateContinuityBlocked, gateContinuityUnavailable
			case "custody":
				facts.custody = verdict
				reason = gateCustodyUnavailable
			}
			if e = g.finish(ticket, facts); e == nil || g.snapshot() != (gateView{state, reason}) {
				t.Fatal("unverified input opened gate", field, verdict, e)
			}
			if field == "continuity" && !errors.Is(e, ErrContinuity) {
				t.Fatal("continuity error concealed")
			}
			if _, e = g.begin(d); e == nil {
				t.Fatal("failed decision revision replayed")
			}
		}
	}
}

func TestGateInvalidationRequiresNewDecisionAndFreshChecks(t *testing.T) {
	for _, reason := range []gateReason{gateRevoked, gateScopeChanged, gateTransportLost, gateOutcomeUnknown, gateContinuityUnavailable, 255} {
		g, d, facts := gateFixture(t)
		ticket, _ := g.begin(d)
		if e := g.finish(ticket, facts); e != nil {
			t.Fatal(e)
		}
		g.invalidate(reason)
		if g.snapshot().state == gateOpen || g.finish(ticket, facts) == nil {
			t.Fatal("old completion reopened gate")
		}
		if _, e := g.begin(d); e == nil {
			t.Fatal("same decision reopened gate")
		}
		d.revision++
		fresh, e := g.begin(d)
		if e != nil || g.snapshot().state != gateChecking {
			t.Fatal("new explicit attempt unavailable")
		}
		if g.finish(ticket, facts) == nil || g.snapshot().state != gateChecking {
			t.Fatal("stale completion changed current attempt")
		}
		if e = g.finish(fresh, facts); e != nil || g.snapshot().state != gateOpen {
			t.Fatal("fresh verified attempt failed", e)
		}
		g.invalidate(gateRevoked)
		if g.snapshot() != (gateView{gateClosed, gateRevoked}) {
			t.Fatal("revocation did not close verified gate")
		}
	}
}

func TestGateConcurrentInvalidationCannotBeUndoneByCompletion(t *testing.T) {
	for i := 0; i < 100; i++ {
		g, d, facts := gateFixture(t)
		ticket, _ := g.begin(d)
		var wg sync.WaitGroup
		wg.Add(2)
		start := make(chan struct{})
		go func() { defer wg.Done(); <-start; _ = g.finish(ticket, facts) }()
		go func() { defer wg.Done(); <-start; g.invalidate(gateRevoked) }()
		close(start)
		wg.Wait()
		if g.snapshot() != (gateView{gateClosed, gateRevoked}) {
			t.Fatal("completion escaped revocation ordering")
		}
	}
}

func TestGateNewAttemptSupersedesOldAndRestartHasNoOpenState(t *testing.T) {
	g, d, facts := gateFixture(t)
	old, _ := g.begin(d)
	d.revision++
	current, _ := g.begin(d)
	if g.finish(old, facts) == nil || g.snapshot().state != gateChecking {
		t.Fatal("older open attempt was not superseded")
	}
	if e := g.finish(current, facts); e != nil {
		t.Fatal(e)
	}
	if g.finish(current, facts) == nil || g.snapshot().state != gateOpen {
		t.Fatal("duplicate completion changed session")
	}
	scope := g.scope
	scope.generation = ID{2} // Synthetic restart must have a NEW generation.
	restarted, _ := newSessionGate(scope)
	if restarted.snapshot().state != gateClosed {
		t.Fatal("open state survived restart")
	}
	if _, e := restarted.begin(d); e == nil {
		t.Fatal("previous process decision survived generation change")
	}
}

func TestGateInputAndCounterExhaustion(t *testing.T) {
	g, d, facts := gateFixture(t)
	for _, scope := range []gateScope{{}, {operator: "bad\n"}} {
		if _, e := newSessionGate(scope); !errors.Is(e, ErrFormat) {
			t.Fatal("invalid scope accepted")
		}
	}
	d.revision = 0
	if _, e := g.begin(d); e == nil {
		t.Fatal("zero decision revision accepted")
	}
	g.epoch = ^uint64(0) - 1
	d.revision = ^uint64(0)
	ticket, e := g.begin(d)
	if e != nil || g.finish(ticket, facts) != nil {
		t.Fatal("final valid counter value rejected")
	}
	g.invalidate(gateRevoked)
	if _, e = g.begin(d); e == nil || g.snapshot() != (gateView{gateFrozen, gateExhausted}) {
		t.Fatal("counter wrap reopened gate")
	}
}
