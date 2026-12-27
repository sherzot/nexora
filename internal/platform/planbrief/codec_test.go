package planbrief

import (
	"bytes"
	"encoding/json"
	"testing"
)

func TestStrictCorruption(t *testing.T) {
	for _, s := range []string{`{"a":1,"\u0061":2}`, `{"a":"\ud800"}`, `{"a":"\udc00"}`, `{"a":[[[[[0]]]]]}`, "\xef\xbb\xbf{}", string([]byte{255}), `{} {}`} {
		if StrictJSON([]byte(s), 65536, 4) == nil {
			t.Fatalf("accepted %q", s)
		}
	}
	if StrictJSON([]byte(`{"a":"\ud83d\ude00"}`), 65536, 4) != nil {
		t.Fatal("surrogate pair")
	}
}
func TestCanonicalPrintableUnicodeAndLiteralEscapes(t *testing.T) {
	b := fixtureBrief()
	b.Title = "<>& \u2028 \u2029 😀 \\u2028"
	data, e := CanonicalBrief(b)
	if e != nil {
		t.Fatal(e)
	}
	if !bytes.Contains(data, []byte("<>&")) || !bytes.Contains(data, []byte("\u2028")) || !bytes.HasSuffix(data, []byte("\n")) {
		t.Fatal(string(data))
	}
	var again Brief
	if json.Unmarshal(data, &again) != nil || again.Title != b.Title {
		t.Fatal("roundtrip", string(data))
	}
	if _, e = DecodeBrief(data); e != nil {
		t.Fatal(e)
	}
}
func TestRequiredNestedFields(t *testing.T) {
	b := fixtureBrief()
	data, _ := CanonicalBrief(b)
	bad := bytes.Replace(data, []byte(`"verification": "verify"`), []byte(`"extra": "verify"`), 1)
	if _, e := DecodeBrief(bad); e == nil {
		t.Fatal("unknown field")
	}
	p := fixturePlan()
	v, _ := CanonicalPlan(p)
	if _, e := DecodePlan(v, b); e != nil {
		t.Fatal(e)
	}
}
