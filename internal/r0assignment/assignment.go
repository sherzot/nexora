// Package r0assignment owns bounded R0 source values. Locally valid values are not authority.
package r0assignment

import (
	"errors"
	"strings"
)

var ErrInvalid = errors.New("r0assignment: invalid source")
var ErrDenied = errors.New("r0assignment: source unavailable")

type Facts struct {
	Project, Task, Assignment, Instance, Configuration string
	Revision                                           uint64
	Enabled                                            bool
}
type Record struct{ facts Facts }

func New(f Facts) (Record, error) {
	if f.Revision == 0 || !(valid(f.Project) && valid(f.Task) && valid(f.Assignment) && valid(f.Instance) && valid(f.Configuration)) {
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
func (r Record) Check(project, task, assignment, instance, configuration string) error {
	f := r.facts
	if f.Revision == 0 || !f.Enabled || f.Project != project || f.Task != task || f.Assignment != assignment || f.Instance != instance || f.Configuration != configuration {
		return ErrDenied
	}
	return nil
}
