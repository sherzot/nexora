package runtime

import "testing"

func TestInferenceImmutabilityAndUnknownTerminal(t *testing.T) {
	id, _ := ParseRunID("run_11111111111111111111111111111111")
	parent, _ := ParseRunID("run_22222222222222222222222222222222")
	b := []byte("original")
	r, e := NewInferenceRun(id, parent, b)
	if e != nil {
		t.Fatal(e)
	}
	b[0] = 'x'
	copy := r.Projection()
	copy[0] = 'y'
	if string(r.Projection()) != "original" {
		t.Fatal("mutable attribution")
	}
	if _, e = r.Advance(Running, 0, "may_have_run"); e == nil {
		t.Fatal("skipped queue")
	}
	q, e := r.Advance(Queued, 0, "not_sent")
	if e != nil {
		t.Fatal(e)
	}
	active, e := q.Advance(Running, 0, "may_have_run")
	if e != nil {
		t.Fatal(e)
	}
	done, e := active.Advance(Finished, Indeterminate, "may_have_run")
	if e != nil {
		t.Fatal(e)
	}
	if _, e = done.Advance(Queued, 0, "not_sent"); e == nil {
		t.Fatal("terminal resumed")
	}
	if _, e = active.Advance(Finished, Succeeded, "may_have_run"); e == nil {
		t.Fatal("unknown succeeded")
	}
}
