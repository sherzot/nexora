package inference

import (
	"context"
	"encoding/hex"
	"errors"
	"github.com/sherzot/nexora/internal/r1definition"
	runtime "github.com/sherzot/nexora/internal/runtime"
	"strings"
)

type Intent struct{ ParentRun, ExecutionConfig, FixtureID, Prompt string }
type Operation string

const (
	Issue   Operation = "issue"
	Execute Operation = "execute"
	Lookup  Operation = "lookup"
	Cancel  Operation = "cancel"
)

var (
	ErrDenied      = errors.New("inference: denied")
	ErrUnavailable = errors.New("inference: unavailable")
	ErrUnknown     = errors.New("inference: unknown")
	ErrConflict    = errors.New("inference: conflict")
	ErrContinuity  = errors.New("inference: continuity blocked")
	ErrInvalid     = errors.New("inference: invalid")
	ErrCapacity    = errors.New("inference: capacity")
	ErrBusy        = errors.New("inference: busy")
)

type Result struct {
	Token, ChildRun, ParentRun, State, Outcome, Effect, Text string
	InputTokens, OutputTokens                                *int64
	Replay                                                   bool
}
type Port interface {
	Issue(context.Context, Intent) (Result, error)
	Execute(context.Context, Intent, string) (Result, error)
	Lookup(context.Context, string) (Result, error)
	Cancel(context.Context, string) (Result, error)
}
type Service struct{ port Port }

func New(p Port) (*Service, error) {
	if p == nil {
		return nil, ErrInvalid
	}
	return &Service{p}, nil
}
func ValidToken(s string) bool {
	b, e := hex.DecodeString(s)
	return e == nil && len(b) == 32 && hex.EncodeToString(b) == s && s != strings.Repeat("0", 64)
}
func ValidateIntent(i Intent) error {
	if _, e := runtime.ParseRunID(i.ParentRun); e != nil {
		return ErrInvalid
	}
	if len(i.ExecutionConfig) == 0 || len(i.ExecutionConfig) > 256 || strings.ContainsAny(i.ExecutionConfig, " \n\r\t") {
		return ErrInvalid
	}
	if !r1definition.ValidPrompt(i.FixtureID, i.Prompt) {
		return ErrInvalid
	}
	return nil
}
func (s *Service) Perform(ctx context.Context, op Operation, i Intent, token string) (Result, error) {
	if e := ctx.Err(); e != nil {
		return Result{}, e
	}
	if s == nil || s.port == nil {
		return Result{}, ErrInvalid
	}
	if op == Issue || op == Execute {
		if e := ValidateIntent(i); e != nil {
			return Result{}, e
		}
	} else if i != (Intent{}) {
		return Result{}, ErrInvalid
	}
	if op == Issue {
		if token != "" {
			return Result{}, ErrInvalid
		}
		return s.port.Issue(ctx, i)
	}
	if !ValidToken(token) {
		return Result{}, ErrInvalid
	}
	switch op {
	case Execute:
		return s.port.Execute(ctx, i, token)
	case Lookup:
		return s.port.Lookup(ctx, token)
	case Cancel:
		return s.port.Cancel(ctx, token)
	}
	return Result{}, ErrInvalid
}
