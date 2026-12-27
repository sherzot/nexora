package planbrief

import "testing"

func fixtureBrief() Brief {
	return Brief{1, "Title", "Objective", []string{"scope"}, []string{"excluded"}, []Criterion{{"AC-01", "criterion", "verify"}}, []string{}}
}
func fixturePlan() Plan {
	return Plan{1, "Summary", []Step{{"S01", "Goal", "backend", "Deliverable", []string{}, []string{"AC-01"}, "Verify"}}, []string{}, []string{}, []string{}}
}
func TestPlanCoverageAndDAG(t *testing.T) {
	b, p := fixtureBrief(), fixturePlan()
	if ValidatePlan(p, b) != nil {
		t.Fatal("valid")
	}
	p.Steps[0].DependsOn = []string{"S01"}
	if ValidatePlan(p, b) == nil {
		t.Fatal("self dependency")
	}
	p = fixturePlan()
	p.Steps[0].AcceptanceIDs = []string{"AC-02"}
	if ValidatePlan(p, b) == nil {
		t.Fatal("foreign AC")
	}
	p = fixturePlan()
	p.Steps[0].Role = "shell"
	if ValidatePlan(p, b) == nil {
		t.Fatal("role")
	}
}

func TestECMAScriptWhitespaceParity(t *testing.T) {
	b := fixtureBrief()
	b.Title = "\ufeff"
	if ValidateBrief(b) == nil {
		t.Fatal("BOM-only text is JS whitespace")
	}
	b.Title = "\u0085"
	if ValidateBrief(b) != nil {
		t.Fatal("NEL is not JS whitespace")
	}
	for _, r := range []rune{'\t', '\v', '\f', ' ', '\u00a0', '\ufeff', '\n', '\r', '\u2028', '\u2029', '\u1680', '\u2000', '\u200a', '\u202f', '\u205f', '\u3000'} {
		b.Title = string(r)
		if ValidateBrief(b) == nil {
			t.Fatalf("accepted whitespace U+%04X", r)
		}
	}
}
