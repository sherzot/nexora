// Package r0scope owns bounded R0 source values. Locally valid values are not authority.
package r0scope

import (
	"errors"
	"strings"
)

var ErrInvalid = errors.New("r0scope: invalid source")
var ErrDenied = errors.New("r0scope: source unavailable")

type Facts struct {
	Operator, Workload, Organization, Tenant, Project string
	Revision                                          uint64
	Enabled                                           bool
}
type Record struct{ facts Facts }

func New(f Facts) (Record, error) {
	if f.Revision == 0 || !(valid(f.Operator) && valid(f.Workload) && valid(f.Organization) && valid(f.Tenant) && valid(f.Project)) {
		return Record{}, ErrInvalid
	}
	return Record{f}, nil
}

// Snapshot is a detached value; it authenticates neither origin nor freshness.
func (r Record) Snapshot() Facts { return r.facts }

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
func (r Record) Check(operator, workload, project string) error {
	f := r.facts
	if f.Revision == 0 || !f.Enabled || f.Operator != operator || f.Workload != workload || f.Project != project {
		return ErrDenied
	}
	return nil
}
