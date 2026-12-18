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
