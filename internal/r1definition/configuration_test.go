package r1definition

import "testing"

func TestUnregisteredAndChangedContentDenied(t *testing.T) {
	if ValidPrompt("shell", "hello") {
		t.Fatal("unregistered")
	}
	p, _, ok := Fixture("marker")
	if !ok || !ValidPrompt("marker", p) || ValidPrompt("marker", p+"\n") {
		t.Fatal("fixture binding")
	}
}

func TestQ2RejectsSupersededLabelPrompt(t *testing.T) {
	if ValidPrompt("label", "Return only TEXT for this input: hello") {
		t.Fatal("superseded qualification input admitted")
	}
	prompt, expected, ok := Fixture("label")
	if !ok || expected != "TEXT" || !ValidPrompt("label", prompt) || ValidPrompt("label", prompt+"\n") {
		t.Fatal("exact Q2 binding lost")
	}
}
