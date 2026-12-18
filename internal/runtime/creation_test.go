package runtime

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestCreationProjectionIsDetachedAndNotAuthority(t *testing.T) {
	if (CreationRecord{}).State() != 0 || !(CreationRecord{}).IsZero() {
		t.Fatal("zero record claimed Created")
	}
	f := CreationFacts{Operator: "op", Workload: "work", Organization: "org", Tenant: "tenant", Project: "project", Definition: "def", Instance: "instance", Configuration: "config/1", Task: "task", Assignment: "assignment/1", PolicyBasis: "policy/1", DecisionRef: "decision/1", GenerationRef: "generation/1", Custody: "owner-local-created-only-v1", BindingRevision: 1, PolicyRevision: 1, ScopeRevision: 1, DefinitionRevision: 1, AssignmentRevision: 1}
	p, e := NewLaunchProjection(f)
	if e != nil {
		t.Fatal(e)
	}
	f.Project = "other"
	if p.Facts().Project != "project" {
		t.Fatal("projection mutated")
	}
	id, e := ParseRunID("run_01010101010101010101010101010101")
	if e != nil {
		t.Fatal(e)
	}
	r, e := NewCreationRecord(id, strings.Repeat("a", 64), p)
	if e != nil || r.State() != Created || r.ID() != id || r.Projection().Facts().Project != "project" {
		t.Fatal("invalid Created record", e)
	}
	if _, e = json.Marshal(r); e == nil {
		t.Fatal("whole record JSON admitted")
	}
	if e = json.Unmarshal([]byte("{}"), &r); e == nil {
		t.Fatal("untrusted reconstruction accepted")
	}
	if _, e = NewCreationRecord(id, strings.Repeat("A", 64), p); e == nil {
		t.Fatal("noncanonical token")
	}
	if _, e = NewCreationRecord(id, strings.Repeat("0", 64), p); e == nil {
		t.Fatal("zero token")
	}
	if _, e = NewLaunchProjection(CreationFacts{}); e == nil {
		t.Fatal("incomplete facts accepted")
	}
}
