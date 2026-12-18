package runtime

import "errors"

// InferenceRun is an immutable R1 lifecycle projection, not dispatch authority.
type InferenceRun struct {
	id, parent RunID
	projection []byte
	state      LifecycleState
	outcome    Outcome
	effect     string
}

func NewInferenceRun(id, parent RunID, projection []byte) (InferenceRun, error) {
	if id.IsZero() || parent.IsZero() || id == parent || len(projection) == 0 || len(projection) > 8192 {
		return InferenceRun{}, ErrInvalidRun
	}
	return InferenceRun{id: id, parent: parent, projection: append([]byte(nil), projection...), state: Created, effect: "not_sent"}, nil
}
func (r InferenceRun) ID() RunID             { return r.id }
func (r InferenceRun) Parent() RunID         { return r.parent }
func (r InferenceRun) Projection() []byte    { return append([]byte(nil), r.projection...) }
func (r InferenceRun) State() LifecycleState { return r.state }
func (r InferenceRun) Outcome() Outcome      { return r.outcome }
func (r InferenceRun) Effect() string        { return r.effect }
func (r InferenceRun) Advance(next LifecycleState, out Outcome, effect string) (InferenceRun, error) {
	if r.id.IsZero() || r.state == Finished {
		return r, ErrIllegalTransition
	}
	valid := (r.state == Created && (next == Queued || next == Finished)) || (r.state == Queued && (next == Running || next == Finished)) || (r.state == Running && next == Finished)
	if !valid || (next == Finished) != out.valid() {
		return r, ErrIllegalTransition
	}
	if effect != "not_sent" && effect != "may_have_run" && effect != "response_observed" {
		return r, ErrInvalidValue
	}
	if (r.state == Created || r.state == Queued) && next != Running && effect != "not_sent" {
		return r, ErrInvalidValue
	}
	if next == Running && effect != "may_have_run" {
		return r, ErrInvalidValue
	}
	if out == Succeeded && effect != "response_observed" {
		return r, ErrInvalidValue
	}
	r.state, r.outcome, r.effect = next, out, effect
	return r, nil
}
func (InferenceRun) MarshalJSON() ([]byte, error) {
	return nil, errors.New("inference run requires owned projection")
}
