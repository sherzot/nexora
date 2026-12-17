package r0pilot

import (
	"bytes"
	"github.com/sherzot/nexora/internal/admission"
	runtime "github.com/sherzot/nexora/internal/runtime"
	"testing"
)

func TestStrictRequestCanonicalization(t *testing.T) {
	valid := []byte(`{"version":1,"operation":"issue","intent":{"project":"project","instance":"instance","configuration":"config/1","task":"task","assignment":"assignment/1"}}`)
	r, e := DecodeRequest(valid)
	if e != nil {
		t.Fatal(e)
	}
	for _, b := range [][]byte{append(valid, []byte(` {}`)...), bytes.Replace(valid, []byte(`"version":1`), []byte(`"version":1,"version":1`), 1), bytes.Replace(valid, []byte(`"project":"project"`), []byte(`"project":"project","UID":501`), 1), bytes.Replace(valid, []byte(`"version":1`), []byte(`"version":2`), 1), bytes.Replace(valid, []byte(`"version":1`), []byte(`"Version":1`), 1), bytes.Replace(valid, []byte(`"project":"project"`), []byte(`"project":"project","Project":"other"`), 1), bytes.Replace(valid, []byte(`"version":1`), []byte(`"version":1,"uid":501`), 1), bytes.Replace(valid, []byte(`"project":"project"`), []byte(`"project":"project","project":"other"`), 1)} {
		if _, e = DecodeRequest(b); e == nil {
			t.Fatal("ambiguous request accepted", string(b))
		}
	}
	a, e := canonicalIntent(r.Intent)
	if e != nil {
		t.Fatal(e)
	}
	r.Intent.Assignment = "assignment/2"
	b, _ := canonicalIntent(r.Intent)
	if bytes.Equal(a, b) {
		t.Fatal("material assignment change lost")
	}
	if _, e = canonicalIntent(admission.Intent{}); e == nil {
		t.Fatal("missing pins accepted")
	}
}

func TestProjectionRejectsCorruptStorageMaterial(t *testing.T) {
	f := runtime.CreationFacts{Operator: "operator", Workload: "workload", Organization: "organization", Tenant: "tenant", Project: "project", Definition: "definition", Instance: "instance", Configuration: "configuration/1", Task: "task", Assignment: "assignment/1", PolicyBasis: "policy/1", DecisionRef: "decision/1", GenerationRef: "generation/1", Custody: "owner-local-created-only-v1", BindingRevision: 1, PolicyRevision: 2, ScopeRevision: 3, DefinitionRevision: 4, AssignmentRevision: 5}
	p, err := runtime.NewLaunchProjection(f)
	if err != nil {
		t.Fatal(err)
	}
	encoded, err := encodeProjection(p)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := decodeProjection(encoded)
	if err != nil || decoded.Facts() != f {
		t.Fatal("round trip changed owner facts", err)
	}
	// Every truncated prefix must fail, including truncation inside a string/revision.
	for n := 0; n < len(encoded); n++ {
		if _, err := decodeProjection(encoded[:n]); err == nil {
			t.Fatalf("accepted truncated prefix %d", n)
		}
	}
	cases := map[string][]byte{"trailing": append(bytes.Clone(encoded), 0), "version": bytes.Clone(encoded), "zero-length": bytes.Clone(encoded), "oversized-length": bytes.Clone(encoded), "invalid-reference": bytes.Clone(encoded), "zero-revision": bytes.Clone(encoded), "signed-overflow": bytes.Clone(encoded)}
	cases["version"][7] = '2'
	cases["zero-length"][8] = 0
	cases["zero-length"][9] = 0
	cases["oversized-length"][8] = 1
	cases["oversized-length"][9] = 1
	cases["invalid-reference"][10] = 0
	for i := len(encoded) - 8; i < len(encoded); i++ {
		cases["zero-revision"][i] = 0
	}
	cases["signed-overflow"][len(encoded)-8] = 128
	for name, input := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := decodeProjection(input); err == nil {
				t.Fatal("corrupt projection accepted")
			}
		})
	}
	encoded[10] = 'X'
	if decoded.Facts() != f {
		t.Fatal("decoded value aliases input bytes")
	}
	f.PolicyRevision = 1 << 63
	overflow, err := runtime.NewLaunchProjection(f)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := encodeProjection(overflow); err == nil {
		t.Fatal("database revision overflow accepted")
	}
	if _, err := encodeProjection(runtime.LaunchProjection{}); err == nil {
		t.Fatal("zero projection accepted")
	}
}
