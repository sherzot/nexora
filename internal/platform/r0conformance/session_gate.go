package r0conformance

import "sync"

// This private model consumes synthetic observations only. It authenticates
// nobody, opens no Session and grants no operational admission authority.
type gateScope struct {
	operator, workload, organization, project string
	generation                                ID
	policyRevision                            uint64
}

func (s gateScope) valid() bool {
	return validID(s.operator) && validID(s.workload) && validID(s.organization) &&
		validID(s.project) && s.generation != (ID{}) && s.policyRevision != 0
}

type gateVerdict byte

const (
	gateUnknown gateVerdict = iota
	gateDenied
	gateAllowed
)

type gateState byte

const (
	gateClosed gateState = iota
	gateChecking
	gateOpen
	gateFrozen
	gateContinuityBlocked
)

type gateReason byte

const (
	gateNoDecision gateReason = iota
	gatePending
	gateVerified
	gateInvalidDecision
	gateScopeChanged
	gatePermissionUnavailable
	gateCustodyUnavailable
	gateContinuityUnavailable
	gateRevoked
	gateTransportLost
	gateOutcomeUnknown
	gateExhausted
)

// revision identifies a NEW explicit decision within this exact scope and
// generation. A consumed revision cannot be replayed, even after failed checks.
// In a real adapter this would need authenticated, durable owner evidence.
type gateDecision struct {
	scope    gateScope
	revision uint64
	explicit bool
}

type gateFacts struct {
	scope                           gateScope
	permission, continuity, custody gateVerdict
}

type gateTicket struct{ epoch, revision uint64 }
type gateView struct {
	state  gateState
	reason gateReason
}

// One mutex orders begin, verification completion and invalidation. There are
// no callbacks, I/O, timers, credentials, tokens or persisted permissions here.
// A view is diagnostic, never a permit for a later operation.
type sessionGate struct {
	mu                  sync.Mutex
	scope               gateScope
	epoch, lastDecision uint64
	view                gateView
}

func newSessionGate(scope gateScope) (*sessionGate, error) {
	if !scope.valid() {
		return nil, ErrFormat
	}
	return &sessionGate{scope: scope, view: gateView{gateClosed, gateNoDecision}}, nil
}

func (g *sessionGate) snapshot() gateView {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.view
}

// advance invalidates every pending ticket; overflow permanently fails closed.
func (g *sessionGate) advance() bool {
	if g.epoch == ^uint64(0) {
		g.view = gateView{gateFrozen, gateExhausted}
		return false
	}
	g.epoch++
	return true
}

func (g *sessionGate) begin(d gateDecision) (gateTicket, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if !g.advance() {
		return gateTicket{}, ErrUnavailable
	}
	g.view = gateView{gateClosed, gateInvalidDecision}
	if !d.explicit || d.scope != g.scope || d.revision == 0 || d.revision <= g.lastDecision {
		return gateTicket{}, ErrUnavailable
	}
	g.lastDecision = d.revision
	g.view = gateView{gateChecking, gatePending}
	return gateTicket{g.epoch, d.revision}, nil
}

func (g *sessionGate) finish(ticket gateTicket, facts gateFacts) error {
	g.mu.Lock()
	defer g.mu.Unlock()
	// A stale callback must not close OR reopen a newer attempt/session.
	if ticket.epoch != g.epoch || ticket.revision != g.lastDecision || g.view.state != gateChecking {
		return ErrUnavailable
	}
	g.view = gateView{gateClosed, gateScopeChanged}
	if facts.scope != g.scope {
		return ErrUnavailable
	}
	if facts.continuity != gateAllowed {
		g.view = gateView{gateContinuityBlocked, gateContinuityUnavailable}
		return ErrContinuity
	}
	if facts.permission != gateAllowed {
		g.view = gateView{gateClosed, gatePermissionUnavailable}
		return ErrUnavailable
	}
	if facts.custody != gateAllowed {
		g.view = gateView{gateClosed, gateCustodyUnavailable}
		return ErrUnavailable
	}
	g.view = gateView{gateOpen, gateVerified}
	return nil
}

// invalidate is an explicit synthetic input. It is not a revocation watcher.
// Real permission must still be checked at each actual acceptance boundary.
func (g *sessionGate) invalidate(reason gateReason) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if !g.advance() {
		return
	}
	switch reason {
	case gateRevoked, gateScopeChanged:
		g.view = gateView{gateClosed, reason}
	case gateTransportLost, gateOutcomeUnknown:
		g.view = gateView{gateFrozen, reason}
	case gateContinuityUnavailable:
		g.view = gateView{gateContinuityBlocked, reason}
	default:
		g.view = gateView{gateFrozen, gateOutcomeUnknown}
	}
}
