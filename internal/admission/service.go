// Package admission composes the exact public R0 owner contracts. It owns no
// source truth, database, socket, credentials, model or lifecycle execution.
package admission

import (
	"context"
	"errors"
	"github.com/sherzot/nexora/internal/r0assignment"
	"github.com/sherzot/nexora/internal/r0definition"
	"github.com/sherzot/nexora/internal/r0scope"
	"github.com/sherzot/nexora/internal/r0security"
	runtime "github.com/sherzot/nexora/internal/runtime"
)

var ErrInput = errors.New("admission: invalid request")
var ErrDenied = errors.New("admission: denied")
var ErrUnavailable = errors.New("admission: unavailable")
var ErrUnknown = errors.New("admission: outcome unknown")
var ErrConflict = errors.New("admission: conflicting material intent")
var ErrContinuity = errors.New("admission: continuity blocked")

type Operation byte

const (
	Issue Operation = iota + 1
	Create
	Lookup
)

type Intent struct{ Project, Instance, Configuration, Task, Assignment string }
type Sources struct {
	Account                    r0security.Account
	Binding                    r0security.Binding
	Policy                     r0security.Policy
	Scope                      r0scope.Record
	Definition                 r0definition.Record
	Assignment                 r0assignment.Record
	DecisionRef, GenerationRef string
	CustodyConfirmed           bool
}
type Checked struct {
	projection       runtime.LaunchProjection
	tenant, workload string
}

func (c Checked) Projection() runtime.LaunchProjection { return c.projection }
func (c Checked) Tenant() string                       { return c.tenant }
func (c Checked) Workload() string                     { return c.workload }

type Result struct {
	Disposition string
	Token       string
	Record      runtime.CreationRecord
	EvidenceRef string
	Replay      bool
}

// Execute implements this operation-specific port under the PRIVATE coordinated
// acceptance transaction. Check runs on current owner projections while their
// locks are held; no repository/transaction handle crosses the public contract.
// Implementations must not cache Check results or expose this port to plugins.
type Port interface {
	Execute(context.Context, Operation, Intent, string, func(Sources) (Checked, error)) (Result, error)
}
type Service struct{ port Port }

func New(port Port) (*Service, error) {
	if port == nil {
		return nil, ErrInput
	}
	return &Service{port}, nil
}
func (s *Service) Execute(ctx context.Context, op Operation, i Intent, token string) (Result, error) {
	if s == nil || s.port == nil || ctx == nil || op < Issue || op > Lookup {
		return Result{}, ErrInput
	}
	if e := ctx.Err(); e != nil {
		return Result{}, e
	}
	if op == Issue && token != "" || op != Issue && token == "" {
		return Result{}, ErrInput
	}
	return s.port.Execute(ctx, op, i, token, func(f Sources) (Checked, error) {
		return CheckSources(op, i, f)
	})
}

// CheckSources validates detached owner projections inside the admitted private
// acceptance protocol. Callers cannot turn successful validation into authority.
// Historical replay deliberately selects Lookup and current READ, not CREATE.
func CheckSources(op Operation, i Intent, f Sources) (Checked, error) {
	if op < Issue || op > Lookup {
		return Checked{}, ErrInput
	}
	a := r0security.Create
	if op == Issue {
		a = r0security.Issue
	} else if op == Lookup {
		a = r0security.Read
	}
	if r0security.Check(f.Account, f.Binding, f.Policy, a) != nil {
		return Checked{}, ErrDenied
	}
	b, p := f.Binding.Snapshot(), f.Policy.Snapshot()
	if f.Scope.Check(b.Operator, b.Workload, i.Project) != nil {
		return Checked{}, ErrDenied
	}
	scope := f.Scope.Snapshot()
	checked := Checked{tenant: scope.Tenant, workload: b.Workload}
	// Historical lookup is currently READ-authorized, not re-admitted for create.
	if op == Lookup {
		return checked, nil
	}
	if f.Definition.Check(i.Project, i.Instance, i.Configuration) != nil || f.Assignment.Check(i.Project, i.Task, i.Assignment, i.Instance, i.Configuration) != nil {
		return Checked{}, ErrDenied
	}
	if !f.CustodyConfirmed {
		return Checked{}, ErrContinuity
	}
	definition, assignment := f.Definition.Snapshot(), f.Assignment.Snapshot()
	projection, e := runtime.NewLaunchProjection(runtime.CreationFacts{Operator: b.Operator, Workload: b.Workload, Organization: scope.Organization, Tenant: scope.Tenant, Project: scope.Project, Definition: definition.Definition, Instance: definition.Instance, Configuration: definition.Configuration, Task: assignment.Task, Assignment: assignment.Assignment, PolicyBasis: p.Basis, DecisionRef: f.DecisionRef, GenerationRef: f.GenerationRef, Custody: "owner-local-created-only-v1", BindingRevision: b.Revision, PolicyRevision: p.Revision, ScopeRevision: scope.Revision, DefinitionRevision: definition.Revision, AssignmentRevision: assignment.Revision})
	if e != nil {
		return Checked{}, ErrDenied
	}
	checked.projection = projection
	return checked, nil
}
