package r0security

import "testing"

func TestExplicitAccountAndActionPolicy(t *testing.T) {
	f := BindingFacts{Account: Account{501, 20}, Operator: "operator", Workload: "workload", Revision: 1, Enabled: true}
	q := PolicyFacts{Operator: f.Operator, Workload: f.Workload, Basis: "created-only-v1", Revision: 1, Issue: true, Create: true, Read: true, Admin: false}
	b, e := NewBinding(f)
	if e != nil {
		t.Fatal(e)
	}
	p, e := NewPolicy(q)
	if e != nil {
		t.Fatal(e)
	}
	for _, a := range []Action{Issue, Create, Read} {
		if e = Check(f.Account, b, p, a); e != nil {
			t.Fatal(e)
		}
	}
	for _, a := range []Action{Admin, 0, 255} {
		if Check(f.Account, b, p, a) == nil {
			t.Fatal("implicit action allowed")
		}
	}
	if Check(Account{0, 0}, b, p, Create) == nil {
		t.Fatal("root became implicit operator")
	}
	for _, flag := range []string{"approval", "custody"} {
		x := q
		if flag == "approval" {
			x.ApprovalRequired = true
		} else {
			x.IndependentRequired = true
		}
		p, _ = NewPolicy(x)
		if Check(f.Account, b, p, Create) == nil || Check(f.Account, b, p, Read) != nil {
			t.Fatal("create/read restriction separation lost")
		}
	}
	disabledCreate := q
	disabledCreate.Create = false
	deniedIssue, _ := NewPolicy(disabledCreate)
	if Check(f.Account, b, deniedIssue, Issue) == nil {
		t.Fatal("issuance bypassed revoked creation")
	}
	q.Workload = "other"
	p, _ = NewPolicy(q)
	if Check(f.Account, b, p, Read) == nil {
		t.Fatal("foreign workload accepted")
	}
	detached := b.Snapshot()
	detached.Operator = "other"
	if b.Snapshot() != f {
		t.Fatal("mutable binding")
	}
	if _, e = NewBinding(BindingFacts{}); e == nil {
		t.Fatal("zero binding")
	}
	if _, e = NewPolicy(PolicyFacts{}); e == nil {
		t.Fatal("zero policy")
	}
}
