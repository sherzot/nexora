// Package r0definition owns bounded R0 source values. Locally valid values are not authority.
package r0definition

import (
	"errors"
	"strings"
)

var ErrInvalid = errors.New("r0definition: invalid source")
var ErrDenied = errors.New("r0definition: source unavailable")

type Facts struct {
	Project, Definition, Instance, Configuration string
	Revision                                     uint64
	Enabled                                      bool
}
type Record struct{ facts Facts }

func New(f Facts) (Record, error) {
	if f.Revision == 0 || !(valid(f.Project) && valid(f.Definition) && valid(f.Instance) && valid(f.Configuration)) {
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
func (r Record) Check(project, instance, configuration string) error {
	f := r.facts
	if f.Revision == 0 || !f.Enabled || f.Project != project || f.Instance != instance || f.Configuration != configuration {
		return ErrDenied
	}
	return nil
}
