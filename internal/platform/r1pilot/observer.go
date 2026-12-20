package r1pilot

import (
	"context"
	"github.com/sherzot/nexora/internal/inference"
)

// Observer exposes only current-authorized historical lookup for one configured
// target. Startup retains NewPilot's ordinary local custody generation; it never
// opens an execution session or provides a dispatch/cancel/admin method.
type Observer struct {
	pilot   *Pilot
	target  string
	account Account
}

func NewObserver(s Settings, target string) (*Observer, error) {
	if s.admin || !validToken(target) {
		return nil, inference.ErrInvalid
	}
	p, err := NewPilot(s)
	if err != nil {
		return nil, err
	}
	return &Observer{pilot: p, target: target, account: Account{s.UID, s.GID}}, nil
}
func (o *Observer) ExpectedAccount() Account { return o.account }
func (o *Observer) Read(ctx context.Context, account Account) (inference.Result, error) {
	if o == nil || o.pilot == nil || account != o.account {
		return inference.Result{}, inference.ErrDenied
	}
	return o.pilot.Handle(ctx, account, Request{Version: 1, Operation: "lookup", Token: o.target})
}
func (o *Observer) Close() error {
	if o == nil || o.pilot == nil {
		return nil
	}
	return o.pilot.Close()
}
