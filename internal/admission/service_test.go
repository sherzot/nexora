package admission

import (
	"context"
	"github.com/sherzot/nexora/internal/r0assignment"
	"github.com/sherzot/nexora/internal/r0definition"
	"github.com/sherzot/nexora/internal/r0scope"
	"github.com/sherzot/nexora/internal/r0security"
	"testing"
)

type ownerPort struct {
	facts   Sources
	called  int
	checked Checked
}

func (p *ownerPort) Execute(_ context.Context, _ Operation, _ Intent, _ string, check func(Sources) (Checked, error)) (Result, error) {
	p.called++
	c, e := check(p.facts)
	p.checked = c
	return Result{}, e
}
func fixture(t *testing.T) (*ownerPort, Intent) {
	t.Helper()
	a := r0security.Account{UID: 501, GID: 20}
	b, _ := r0security.NewBinding(r0security.BindingFacts{Account: a, Operator: "op", Workload: "work", Revision: 1, Enabled: true})
	policy, _ := r0security.NewPolicy(r0security.PolicyFacts{Operator: "op", Workload: "work", Basis: "created-only/1", Revision: 1, Issue: true, Create: true, Read: true})
	scope, _ := r0scope.New(r0scope.Facts{Operator: "op", Workload: "work", Organization: "org", Tenant: "tenant", Project: "project", Revision: 1, Enabled: true})
	definition, _ := r0definition.New(r0definition.Facts{Project: "project", Definition: "def", Instance: "instance", Configuration: "config/1", Revision: 1, Enabled: true})
	assignment, _ := r0assignment.New(r0assignment.Facts{Project: "project", Task: "task", Assignment: "assignment/1", Instance: "instance", Configuration: "config/1", Revision: 1, Enabled: true})
	return &ownerPort{facts: Sources{Account: a, Binding: b, Policy: policy, Scope: scope, Definition: definition, Assignment: assignment, DecisionRef: "decision/1", GenerationRef: "generation/1", CustodyConfirmed: true}}, Intent{"project", "instance", "config/1", "task", "assignment/1"}
}
func TestOwnerCompositionAndHistoricalReadSeparation(t *testing.T) {
	p, i := fixture(t)
	s, _ := New(p)
	if _, e := s.Execute(context.Background(), Create, i, "token"); e != nil || p.checked.Projection().IsZero() {
		t.Fatal(e)
	}
	facts := p.facts.Policy.Snapshot()
	facts.Create = false
	p.facts.Policy, _ = r0security.NewPolicy(facts)
	if _, e := s.Execute(context.Background(), Create, i, "token"); e == nil {
		t.Fatal("revoked create accepted")
	}
	p.facts.Definition = r0definition.Record{}
	p.facts.CustodyConfirmed = false
	if _, e := s.Execute(context.Background(), Lookup, i, "token"); e != nil || !p.checked.Projection().IsZero() {
		t.Fatal("history re-admitted or hidden", e)
	}
}
func TestForeignScopePinnedSourcesAndUnknownCustodyDeny(t *testing.T) {
	for _, field := range []string{"account", "project", "instance", "configuration", "task", "assignment", "custody", "approval", "membership", "decision"} {
		p, i := fixture(t)
		switch field {
		case "account":
			p.facts.Account.UID++
		case "project":
			i.Project = "other"
		case "instance":
			i.Instance = "other"
		case "configuration":
			i.Configuration = "config/2"
		case "task":
			i.Task = "other"
		case "assignment":
			i.Assignment = "assignment/2"
		case "custody":
			p.facts.CustodyConfirmed = false
		case "approval":
			f := p.facts.Policy.Snapshot()
			f.ApprovalRequired = true
			p.facts.Policy, _ = r0security.NewPolicy(f)
		case "membership":
			p.facts.Scope = r0scope.Record{}
		case "decision":
			p.facts.DecisionRef = ""
		}
		s, _ := New(p)
		if _, e := s.Execute(context.Background(), Create, i, "token"); e == nil {
			t.Fatal("unsafe source accepted", field)
		}
	}
}
func TestCancellationAndMalformedOperationNeverReachPort(t *testing.T) {
	p, i := fixture(t)
	s, _ := New(p)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, e := s.Execute(ctx, Create, i, "token"); e == nil || p.called != 0 {
		t.Fatal("canceled operation reached port")
	}
	if _, e := s.Execute(context.Background(), Issue, i, "caller-token"); e == nil {
		t.Fatal("caller token at issue")
	}
	if _, e := New(nil); e == nil {
		t.Fatal("nil port")
	}
}
