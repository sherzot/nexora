package inference

import (
	"context"
	"github.com/sherzot/nexora/internal/r1definition"
	"strings"
	"testing"
)

type spy struct{ calls int }

func (p *spy) Issue(context.Context, Intent) (Result, error) { p.calls++; return Result{}, nil }
func (p *spy) Execute(context.Context, Intent, string) (Result, error) {
	p.calls++
	return Result{}, nil
}
func (p *spy) Lookup(context.Context, string) (Result, error) { p.calls++; return Result{}, nil }
func (p *spy) Cancel(context.Context, string) (Result, error) { p.calls++; return Result{}, nil }
func TestBoundaryRejectsBeforePort(t *testing.T) {
	p := &spy{}
	s, _ := New(p)
	prompt, _, _ := r1definition.Fixture("marker")
	i := Intent{"run_11111111111111111111111111111111", "config/r1/1", "marker", prompt}
	token := strings.Repeat("1", 64)
	for _, tc := range []struct {
		op    Operation
		i     Intent
		token string
	}{{Execute, i, strings.Repeat("0", 64)}, {Lookup, i, token}, {Issue, i, token}, {Operation("shell"), Intent{}, token}} {
		if _, e := s.Perform(context.Background(), tc.op, tc.i, tc.token); e == nil {
			t.Fatal("invalid accepted")
		}
	}
	if p.calls != 0 {
		t.Fatal("invalid reached port")
	}
	if _, e := s.Perform(context.Background(), Execute, i, token); e != nil || p.calls != 1 {
		t.Fatal(e)
	}
	i.Prompt += "\n"
	if _, e := s.Perform(context.Background(), Execute, i, token); e == nil {
		t.Fatal("fixture drift")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, e := s.Perform(ctx, Lookup, Intent{}, token); e == nil || p.calls != 1 {
		t.Fatal("canceled reached port")
	}
}
