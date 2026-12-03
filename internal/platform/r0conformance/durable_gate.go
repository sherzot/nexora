package r0conformance

import "sync"

// Synthetic persistence composition only; no callers in operational admission.
// One outer mutex orders durable consumption, model transitions and invalidation.
type durableGate struct {
	mu    sync.Mutex
	store *decisionStore
	gate  *sessionGate
}

func openDurableGate(root string, scope gateScope, create bool, expected decisionCheckpoint) (*durableGate, error) {
	s, e := openDecisionStore(root, scope, create, expected)
	if e != nil {
		return nil, e
	}
	if e = s.generation(scope.generation); e != nil {
		s.close()
		return nil, e
	}
	g, e := newSessionGate(scope)
	if e != nil {
		s.close()
		return nil, e
	}
	g.lastDecision = s.state.last // globally consumed revisions survive restart
	return &durableGate{store: s, gate: g}, nil
}

func (d *durableGate) begin(record decisionRecord) (gateTicket, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	// Close/supersede old activity BEFORE touching durable evidence.
	d.gate.invalidate(gateOutcomeUnknown)
	if e := d.store.consume(record); e != nil {
		return gateTicket{}, e
	}
	return d.gate.begin(record.decision)
}
func (d *durableGate) finish(ticket gateTicket, facts gateFacts) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if _, e := d.store.checkpoint(); e != nil {
		d.gate.invalidate(gateOutcomeUnknown)
		return e
	}
	return d.gate.finish(ticket, facts)
}
func (d *durableGate) invalidate(reason gateReason) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.gate.invalidate(reason)
}
func (d *durableGate) snapshot() gateView {
	d.mu.Lock()
	defer d.mu.Unlock()
	if _, e := d.store.checkpoint(); e != nil {
		d.gate.invalidate(gateOutcomeUnknown)
	}
	return d.gate.snapshot()
}
func (d *durableGate) checkpoint() (decisionCheckpoint, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	cp, e := d.store.checkpoint()
	if e != nil {
		d.gate.invalidate(gateOutcomeUnknown)
	}
	return cp, e
}
func (d *durableGate) close() error {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.gate.invalidate(gateOutcomeUnknown)
	return d.store.close()
}
