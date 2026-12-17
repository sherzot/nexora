package r0pilot

import (
	"encoding/json"
	"github.com/sherzot/nexora/internal/admission"
	"github.com/sherzot/nexora/internal/r0assignment"
	"github.com/sherzot/nexora/internal/r0definition"
	"github.com/sherzot/nexora/internal/r0scope"
	"github.com/sherzot/nexora/internal/r0security"
)

// Storage DTOs remain private; owners validate every returned projection.
func sourceFacts(b []byte, account r0security.Account, custody bool) (admission.Sources, error) {
	var w struct {
		Account struct {
			Operator       string `json:"operator_id"`
			Workload       string `json:"workload"`
			Revision       uint64 `json:"binding_revision"`
			Enabled        bool   `json:"binding_enabled"`
			Basis          string `json:"basis"`
			PolicyRevision uint64 `json:"policy_revision"`
			Issue          bool   `json:"can_issue"`
			Create         bool   `json:"can_create"`
			Read           bool   `json:"can_read"`
			Admin          bool   `json:"can_admin"`
			Approval       bool   `json:"approval_required"`
			Independent    bool   `json:"independent_required"`
		} `json:"account"`
		Scope struct {
			Operator     string `json:"operator_id"`
			Workload     string `json:"workload"`
			Organization string `json:"organization_id"`
			Tenant       string `json:"tenant_id"`
			Project      string `json:"project_id"`
			Revision     uint64 `json:"revision"`
			Enabled      bool   `json:"enabled"`
		} `json:"scope"`
		Definition struct {
			Project       string `json:"project_id"`
			Definition    string `json:"definition_id"`
			Instance      string `json:"instance_id"`
			Configuration string `json:"configuration"`
			Revision      uint64 `json:"revision"`
			Enabled       bool   `json:"enabled"`
		} `json:"definition"`
		Assignment struct {
			Project       string `json:"project_id"`
			Task          string `json:"task_id"`
			Assignment    string `json:"assignment"`
			Instance      string `json:"instance_id"`
			Configuration string `json:"configuration"`
			Revision      uint64 `json:"revision"`
			Enabled       bool   `json:"enabled"`
		} `json:"assignment"`
		Session struct {
			Decision   string `json:"decision_ref"`
			Generation string `json:"generation_ref"`
			Active     bool   `json:"active"`
		} `json:"session"`
	}
	var f admission.Sources
	if len(b) > 8192 || json.Unmarshal(b, &w) != nil {
		return f, ErrTransport
	}
	a, p, d, t := w.Account, w.Scope, w.Definition, w.Assignment
	var e error
	f.Account = account
	f.Binding, e = r0security.NewBinding(r0security.BindingFacts{Account: account, Operator: a.Operator, Workload: a.Workload, Revision: a.Revision, Enabled: a.Enabled})
	if e != nil {
		return f, e
	}
	f.Policy, e = r0security.NewPolicy(r0security.PolicyFacts{Operator: a.Operator, Workload: a.Workload, Basis: a.Basis, Revision: a.PolicyRevision, Issue: a.Issue, Create: a.Create, Read: a.Read, Admin: a.Admin, ApprovalRequired: a.Approval, IndependentRequired: a.Independent})
	if e != nil {
		return f, e
	}
	f.Scope, e = r0scope.New(r0scope.Facts{Operator: p.Operator, Workload: p.Workload, Organization: p.Organization, Tenant: p.Tenant, Project: p.Project, Revision: p.Revision, Enabled: p.Enabled})
	if e != nil {
		return f, e
	}
	if d.Revision != 0 {
		f.Definition, e = r0definition.New(r0definition.Facts{Project: d.Project, Definition: d.Definition, Instance: d.Instance, Configuration: d.Configuration, Revision: d.Revision, Enabled: d.Enabled})
		if e != nil {
			return f, e
		}
	}
	if t.Revision != 0 {
		f.Assignment, e = r0assignment.New(r0assignment.Facts{Project: t.Project, Task: t.Task, Assignment: t.Assignment, Instance: t.Instance, Configuration: t.Configuration, Revision: t.Revision, Enabled: t.Enabled})
		if e != nil {
			return f, e
		}
	}
	f.DecisionRef = w.Session.Decision
	f.GenerationRef = w.Session.Generation
	f.CustodyConfirmed = custody && w.Session.Active
	return f, nil
}
