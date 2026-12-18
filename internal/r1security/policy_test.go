package r1security

import "testing"

func TestRightsAreSeparateAndCustodyRequired(t *testing.T) {
	p := Policy{Enabled: true, Read: true, Revision: 1, Operator: "o", Workload: "w", Tenant: "t", Project: "p"}
	if Check(p, Read) != nil || Check(p, Execute) == nil {
		t.Fatal("read became execute")
	}
	p.Execute = true
	if Check(p, Execute) == nil {
		t.Fatal("missing custody")
	}
	p.Custody = Custody
	if Check(p, Execute) != nil {
		t.Fatal("valid denied")
	}
	p.IndependentRequired = true
	if Check(p, Execute) == nil || Check(p, Read) != nil {
		t.Fatal("independent bypass")
	}
}
