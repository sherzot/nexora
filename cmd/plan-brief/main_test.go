package main

import "testing"

func TestStrictCommandGrammar(t *testing.T) {
	for _, a := range [][]string{nil, {"unknown"}, {"inspect", "--root", "relative"}, {"inspect", "--root", "/one", "--root", "/two"}, {"inspect", "--root", "/one", "--url", "/two"}, {"qualify", "--root", "/one"}, {"init", "--root", "/one", "--acceptance", "relative"}, {"demonstrate", "--root", "/one", "--brief", "relative"}} {
		if _, _, e := parse(a); e == nil {
			t.Fatalf("accepted %v", a)
		}
	}
	if op, _, e := parse([]string{"inspect", "--root", "/one"}); e != nil || op != "inspect" {
		t.Fatal(op, e)
	}
}
