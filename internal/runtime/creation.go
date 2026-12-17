package runtime

import (
	"encoding/hex"
	"errors"
)

// CreationFacts is a value projection from explicit owner contracts. It does
// not authenticate an input or grant permission; validation is not authority.
type CreationFacts struct {
	Operator, Workload, Organization, Tenant, Project                                      string
	Definition, Instance, Configuration, Task, Assignment                                  string
	PolicyBasis, DecisionRef, GenerationRef, Custody                                       string
	BindingRevision, PolicyRevision, ScopeRevision, DefinitionRevision, AssignmentRevision uint64
}
type LaunchProjection struct{ facts CreationFacts }

func NewLaunchProjection(f CreationFacts) (LaunchProjection, error) {
	for _, v := range []string{f.Operator, f.Workload, f.Organization, f.Tenant, f.Project, f.Definition, f.Instance, f.Configuration, f.Task, f.Assignment, f.PolicyBasis, f.DecisionRef, f.GenerationRef} {
		if !validRevisionReference(v) {
			return LaunchProjection{}, errors.New("invalid launch projection reference")
		}
	}
	if f.Custody != "owner-local-created-only-v1" || f.BindingRevision == 0 || f.PolicyRevision == 0 || f.ScopeRevision == 0 || f.DefinitionRevision == 0 || f.AssignmentRevision == 0 {
		return LaunchProjection{}, errors.New("incomplete launch projection")
	}
	return LaunchProjection{f}, nil
}
func (p LaunchProjection) Facts() CreationFacts { return p.facts }
func (p LaunchProjection) IsZero() bool         { return p.facts == (CreationFacts{}) }

// CreationRecord is the Runtime-owned Created-only projection, distinct from
// legacy Run/snapshot JSON and from later execution lifecycle transitions.
type CreationRecord struct {
	id         RunID
	token      string
	projection LaunchProjection
}

func NewCreationRecord(id RunID, token string, p LaunchProjection) (CreationRecord, error) {
	b, e := hex.DecodeString(token)
	zero := true
	for _, v := range b {
		if v != 0 {
			zero = false
		}
	}
	if id.IsZero() || e != nil || len(b) != 32 || zero || hex.EncodeToString(b) != token || p.IsZero() {
		return CreationRecord{}, errors.New("invalid creation identity")
	}
	return CreationRecord{id, token, p}, nil
}
func (r CreationRecord) ID() RunID                    { return r.id }
func (r CreationRecord) Token() string                { return r.token }
func (r CreationRecord) Projection() LaunchProjection { return r.projection }
func (r CreationRecord) IsZero() bool                 { return r.id.IsZero() || r.token == "" || r.projection.IsZero() }
func (r CreationRecord) State() LifecycleState {
	if r.IsZero() {
		return 0
	}
	return Created
}
func (CreationRecord) MarshalJSON() ([]byte, error) {
	return nil, errors.New("complete creation-record JSON is not an admitted wire format")
}
func (*CreationRecord) UnmarshalJSON([]byte) error {
	return errors.New("complete creation-record reconstruction requires owner protocol")
}
