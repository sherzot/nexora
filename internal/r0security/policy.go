// Package r0security owns R0 identity binding and exact action policy values.
// A constructor validates shape, not peer provenance or current permission.
package r0security

import (
	"errors"
	"strings"
)

var ErrInvalid = errors.New("r0security: invalid source")
var ErrDenied = errors.New("r0security: action denied")

type Account struct{ UID, GID uint32 }
type BindingFacts struct {
	Account            Account
	Operator, Workload string
	Revision           uint64
	Enabled            bool
}
type PolicyFacts struct {
	Operator, Workload, Basis                                         string
	Revision                                                          uint64
	Issue, Create, Read, Admin, ApprovalRequired, IndependentRequired bool
}
type Binding struct{ facts BindingFacts }
type Policy struct{ facts PolicyFacts }
type Action byte

const (
	Issue Action = iota + 1
	Create
	Read
	Admin
)

func NewBinding(f BindingFacts) (Binding, error) {
	if f.Revision == 0 || !valid(f.Operator) || !valid(f.Workload) {
		return Binding{}, ErrInvalid
	}
	return Binding{f}, nil
}
func NewPolicy(f PolicyFacts) (Policy, error) {
	if f.Revision == 0 || !valid(f.Operator) || !valid(f.Workload) || !valid(f.Basis) {
		return Policy{}, ErrInvalid
	}
	return Policy{f}, nil
}
func (b Binding) Snapshot() BindingFacts { return b.facts }
func (p Policy) Snapshot() PolicyFacts   { return p.facts }
func Check(account Account, b Binding, p Policy, action Action) error {
	f, q := b.facts, p.facts
	if f.Revision == 0 || q.Revision == 0 || !f.Enabled || account != f.Account || f.Operator != q.Operator || f.Workload != q.Workload {
		return ErrDenied
	}
	if action != Read && (q.ApprovalRequired || q.IndependentRequired) {
		return ErrDenied
	}
	allowed := false
	switch action {
	case Issue:
		allowed = q.Issue && q.Create
	case Create:
		allowed = q.Create
	case Read:
		allowed = q.Read
	case Admin:
		allowed = q.Admin
	}
	if !allowed {
		return ErrDenied
	}
	return nil
}

func valid(s string) bool {
	if len(s) == 0 || len(s) > 256 {
		return false
	}
	for _, c := range s {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || strings.ContainsRune("_-./:@", c)) {
			return false
		}
	}
	return true
}
