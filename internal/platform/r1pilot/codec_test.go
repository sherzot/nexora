package r1pilot

import (
	"strings"
	"testing"
)

func TestStrictWire(t *testing.T) {
	valid := `{"version":1,"operation":"lookup","token":"` + strings.Repeat("1", 64) + `"}`
	if _, e := Decode([]byte(valid)); e != nil {
		t.Fatal(e)
	}
	for _, s := range []string{strings.Replace(valid, `"version":1`, `"version":1,"version":1`, 1), strings.Replace(valid, `"operation":"lookup"`, `"operation":"lookup","uid":501`, 1), valid + `{}`, strings.Replace(valid, `"version":1`, `"version":null`, 1), strings.Replace(valid, strings.Repeat("1", 64), strings.Repeat("0", 64), 1), strings.Repeat("x", 16385)} {
		if _, e := Decode([]byte(s)); e == nil {
			t.Fatalf("accepted %q", s)
		}
	}
}
func TestIssueExactKeys(t *testing.T) {
	b := []byte(`{"version":1,"operation":"issue","parent_run":"run_11111111111111111111111111111111","execution_config":"configuration/r1/1","fixture_id":"marker","prompt":"Reply with exactly: NEXORA_R1_READY"}`)
	if _, e := Decode(b); e != nil {
		t.Fatal(e)
	}
	if _, e := Decode([]byte(strings.Replace(string(b), `"fixture_id":"marker"`, `"fixture_id":"marker","token":""`, 1))); e == nil {
		t.Fatal("issue accepted token")
	}
}

func TestBoundedJSONDepth(t *testing.T) {
	if uniqueJSON([]byte(strings.Repeat("[", 32)+"0"+strings.Repeat("]", 32))) == nil {
		t.Fatal("deep input accepted")
	}
}
