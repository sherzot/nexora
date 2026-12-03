package r0conformance

import (
	"bytes"
	"encoding/hex"
	"testing"
)

func fixtureIntent() Intent {
	return Intent{"project-a", "instance-a", "config/1", "task-a", "assignment/1"}
}
func testID(n byte) ID { var a ID; a[0] = n; return a }
func TestIntentGoldenAndStrictDecode(t *testing.T) {
	i := fixtureIntent()
	b, e := EncodeIntent(i)
	if e != nil {
		t.Fatal(e)
	}
	golden := "4e58524930303031000600137265636f72642d637265617465642d6f6e6c79000970726f6a6563742d61000a696e7374616e63652d610008636f6e6669672f3100067461736b2d61000c61737369676e6d656e742f31"
	want, _ := hex.DecodeString(golden)
	if !bytes.Equal(b, want) {
		t.Fatalf("golden mismatch: %x", b)
	}
	r, e := DecodeIntent(b)
	if e != nil || r != i {
		t.Fatal(r, e)
	}
	for n := 0; n < len(b); n++ {
		if _, e := DecodeIntent(b[:n]); e == nil {
			t.Fatal("truncation accepted", n)
		}
	}
	if _, e := DecodeIntent(append(b, 0)); e == nil {
		t.Fatal("trailing bytes")
	}
	for _, bad := range []string{"", " x", "x ", "x\n", "\xff"} {
		i.Project = bad
		if _, e = EncodeIntent(i); e == nil {
			t.Fatal("bad ID accepted")
		}
	}
}
func TestNamespaceAndFullByteEquality(t *testing.T) {
	a, _ := Namespace("tenant-a", "producer")
	b, _ := Namespace("tenant-b", "producer")
	if !validNamespace(a) || MaterialEqual(a, b) || validNamespace(append(a, 0)) {
		t.Fatal("namespace conflation")
	}
	if MaterialEqual([]byte("one"), []byte("two")) {
		t.Fatal("hash collision must not replace byte equality")
	}
}
func TestAttributionAndReceiptBoundaries(t *testing.T) {
	i := fixtureIntent()
	a := Attribution{1, 1, "actor-a", "work-a", "org-a", "tenant-a", "project-a", 1, 1, 1, "fixture-policy", 1, i, testID(1)}
	projection, e := EncodeAttribution(a)
	if e != nil || string(projection[:8]) != "NXAT0001" {
		t.Fatal(e)
	}
	ns, _ := Namespace("tenant-a", "work-a")
	intent, _ := EncodeIntent(i)
	r := Receipt{Event: testID(2), Token: testID(3), Run: testID(4), Generation: testID(1), Prepare: testID(5), Namespace: ns, Disposition: 1, Intent: intent, Projection: projection, Decision: "created", Policy: "fixture-policy", PolicyRevision: 1, PrepareSequence: 3}
	body, e := EncodeReceipt(r)
	if e != nil || string(body[:8]) != "NXEV0001" {
		t.Fatal(e)
	}
	parsed, e := DecodeReceipt(body, intent, projection)
	if e != nil || parsed.Event != r.Event {
		t.Fatal(e)
	}
	for n := 0; n < len(body); n++ {
		if _, e := DecodeReceipt(body[:n], intent, projection); e == nil {
			t.Fatal("receipt truncation")
		}
	}
	if decoded, e := DecodeAttribution(projection); e != nil || decoded.Tenant != a.Tenant {
		t.Fatal(e)
	}
	r.Disposition = 2
	if _, e = EncodeReceipt(r); e == nil {
		t.Fatal("rejected Run contradiction accepted")
	}
	a.TenantRevision = 0
	if _, e = EncodeAttribution(a); e == nil {
		t.Fatal("zero owner revision")
	}
}
