package r1security

import "errors"

var ErrDenied = errors.New("r1security: denied")

const Custody = "owner-local-synthetic-text-v1"

type Action string

const (
	Execute Action = "execute"
	Read    Action = "read"
	Cancel  Action = "cancel"
	Admin   Action = "admin"
)

type Policy struct {
	Enabled, Execute, Read, Cancel, Admin, ApprovalRequired, IndependentRequired bool
	Revision                                                                     uint64
	Operator, Workload, Tenant, Project, Custody                                 string
}

func Check(p Policy, a Action) error {
	if !p.Enabled || p.Revision == 0 || p.Operator == "" || p.Workload == "" || p.Tenant == "" || p.Project == "" {
		return ErrDenied
	}
	allowed := false
	switch a {
	case Read:
		allowed = p.Read
	case Cancel:
		allowed = p.Cancel
	case Admin:
		allowed = p.Admin
	case Execute:
		allowed = p.Execute
	}
	if !allowed {
		return ErrDenied
	}
	if a != Read && a != Cancel && (p.ApprovalRequired || p.IndependentRequired || p.Custody != Custody) {
		return ErrDenied
	}
	return nil
}
