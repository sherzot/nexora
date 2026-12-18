package r0scope

import "testing"

func TestRecordBindingAndDetachedSnapshot(t *testing.T) {
	f := Facts{Operator: "operator", Workload: "workload", Organization: "organization", Tenant: "tenant", Project: "project", Revision: 1, Enabled: true}
	r, e := New(f)
	if e != nil {
		t.Fatal(e)
	}
	if e = r.Check(f.Operator, f.Workload, f.Project); e != nil {
		t.Fatal(e)
	}
	s := r.Snapshot()
	s.Project = "other"
	s.Enabled = false
	if r.Snapshot() != f {
		t.Fatal("snapshot mutation escaped")
	}
	f.Enabled = false
	r, e = New(f)
	if e != nil || r.Check(f.Operator, f.Workload, f.Project) == nil {
		t.Fatal("disabled source accepted")
	}
	if _, e = New(Facts{}); e == nil {
		t.Fatal("zero record accepted")
	}
	f.Revision = 0
	if _, e = New(f); e == nil {
		t.Fatal("zero revision accepted")
	}
	f.Revision = 1
	f.Project = "bad\n"
	if _, e = New(f); e == nil {
		t.Fatal("invalid id accepted")
	}
}
