package r0pilot

import (
	"bytes"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"github.com/sherzot/nexora/internal/admission"
	runtime "github.com/sherzot/nexora/internal/runtime"
	"io"
	"strings"
	"unicode/utf8"
)

var ErrInput = errors.New("r0pilot: invalid input")

// Decode exactly one flat object, rejecting duplicate keys BEFORE typed decoding.
// This also handles nested intent/config objects without permissive JSON merging.
func uniqueJSON(b []byte) error {
	if !utf8.Valid(b) {
		return ErrInput
	}
	d := json.NewDecoder(bytes.NewReader(b))
	d.UseNumber()
	var value func(int) error
	value = func(depth int) error {
		if depth > 8 {
			return ErrInput
		}
		token, e := d.Token()
		if e != nil {
			return ErrInput
		}
		delim, ok := token.(json.Delim)
		if !ok {
			return nil
		}
		if delim != '{' {
			return ErrInput
		}
		keys := map[string]bool{}
		for d.More() {
			k, e := d.Token()
			key, ok := k.(string)
			if e != nil || !ok || keys[strings.ToLower(key)] {
				return ErrInput
			}
			keys[strings.ToLower(key)] = true
			if e = value(depth + 1); e != nil {
				return e
			}
		}
		last, e := d.Token()
		if e != nil || last != json.Delim('}') {
			return ErrInput
		}
		return nil
	}
	if e := value(0); e != nil {
		return e
	}
	if _, e := d.Token(); e != io.EOF {
		return ErrInput
	}
	return nil
}
func exactKeys(b []byte, allowed ...string) error {
	var m map[string]json.RawMessage
	if json.Unmarshal(b, &m) != nil || m == nil {
		return ErrInput
	}
	for key := range m {
		found := false
		for _, k := range allowed {
			if key == k {
				found = true
				break
			}
		}
		if !found {
			return ErrInput
		}
	}
	return nil
}

type Request struct {
	Version          int
	Operation, Token string
	Intent           admission.Intent
}
type wireIntent struct {
	Project       string `json:"project"`
	Instance      string `json:"instance"`
	Configuration string `json:"configuration"`
	Task          string `json:"task"`
	Assignment    string `json:"assignment"`
}
type wireRequest struct {
	Version   int        `json:"version"`
	Operation string     `json:"operation"`
	Token     string     `json:"token,omitempty"`
	Intent    wireIntent `json:"intent"`
}

func DecodeRequest(b []byte) (Request, error) {
	var r Request
	if len(b) == 0 || len(b) > 16384 || uniqueJSON(b) != nil || exactKeys(b, "version", "operation", "token", "intent") != nil {
		return r, ErrInput
	}
	var fields map[string]json.RawMessage
	json.Unmarshal(b, &fields)
	if exactKeys(fields["intent"], "project", "instance", "configuration", "task", "assignment") != nil {
		return r, ErrInput
	}
	if token, ok := fields["token"]; ok && bytes.Equal(bytes.TrimSpace(token), []byte("null")) {
		return r, ErrInput
	}
	var w wireRequest
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	if d.Decode(&w) != nil || w.Version != 1 {
		return r, ErrInput
	}
	r = Request{w.Version, w.Operation, w.Token, admission.Intent{Project: w.Intent.Project, Instance: w.Intent.Instance, Configuration: w.Intent.Configuration, Task: w.Intent.Task, Assignment: w.Intent.Assignment}}
	if _, e := operation(r.Operation); e != nil {
		return Request{}, e
	}
	if r.Operation == "issue" {
		if r.Token != "" {
			return Request{}, ErrInput
		}
	} else if !validToken(r.Token) {
		return Request{}, ErrInput
	}
	if _, e := canonicalIntent(r.Intent); e != nil {
		return Request{}, e
	}
	return r, nil
}
func EncodeRequest(r Request) ([]byte, error) {
	w := wireRequest{r.Version, r.Operation, r.Token, wireIntent{r.Intent.Project, r.Intent.Instance, r.Intent.Configuration, r.Intent.Task, r.Intent.Assignment}}
	b, e := json.Marshal(w)
	if e != nil {
		return nil, ErrInput
	}
	if _, e = DecodeRequest(b); e != nil {
		return nil, e
	}
	return b, nil
}
func operation(s string) (admission.Operation, error) {
	switch s {
	case "issue":
		return admission.Issue, nil
	case "create":
		return admission.Create, nil
	case "lookup":
		return admission.Lookup, nil
	}
	return 0, ErrInput
}
func validToken(s string) bool {
	b, e := hex.DecodeString(s)
	if e != nil || len(b) != 32 || hex.EncodeToString(b) != s {
		return false
	}
	for _, v := range b {
		if v != 0 {
			return true
		}
	}
	return false
}
func canonicalIntent(i admission.Intent) ([]byte, error) {
	var b bytes.Buffer
	b.WriteString("NXRP0001")
	for _, s := range []string{"record-created-only", i.Project, i.Instance, i.Configuration, i.Task, i.Assignment} {
		if len(s) == 0 || len(s) > 256 {
			return nil, ErrInput
		}
		for _, c := range s {
			if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '_' || c == '-' || c == '.' || c == '/' || c == ':' || c == '@') {
				return nil, ErrInput
			}
		}
		var n [2]byte
		binary.BigEndian.PutUint16(n[:], uint16(len(s)))
		b.Write(n[:])
		b.WriteString(s)
	}
	return b.Bytes(), nil
}

// The private storage projection is versioned independently of public requests.
// It reconstructs only a validated value, never authority or a complete Run.
func encodeProjection(p runtime.LaunchProjection) ([]byte, error) {
	f := p.Facts()
	if _, err := runtime.NewLaunchProjection(f); err != nil {
		return nil, ErrInput
	}
	var b bytes.Buffer
	b.WriteString("NXLP0001")
	for _, s := range []string{f.Operator, f.Workload, f.Organization, f.Tenant, f.Project, f.Definition, f.Instance, f.Configuration, f.Task, f.Assignment, f.PolicyBasis, f.DecisionRef, f.GenerationRef, f.Custody} {
		if len(s) == 0 || len(s) > 256 {
			return nil, ErrInput
		}
		var n [2]byte
		binary.BigEndian.PutUint16(n[:], uint16(len(s)))
		b.Write(n[:])
		b.WriteString(s)
	}
	for _, revision := range []uint64{f.BindingRevision, f.PolicyRevision, f.ScopeRevision, f.DefinitionRevision, f.AssignmentRevision} {
		// PostgreSQL bigint is signed; reject values that cannot round-trip exactly.
		if revision == 0 || revision > 1<<63-1 {
			return nil, ErrInput
		}
		var n [8]byte
		binary.BigEndian.PutUint64(n[:], revision)
		b.Write(n[:])
	}
	return b.Bytes(), nil
}

func decodeProjection(b []byte) (runtime.LaunchProjection, error) {
	if len(b) > 8192 || len(b) < 8 || string(b[:8]) != "NXLP0001" {
		return runtime.LaunchProjection{}, ErrInput
	}
	remaining := b[8:]
	var f runtime.CreationFacts
	fields := []*string{&f.Operator, &f.Workload, &f.Organization, &f.Tenant, &f.Project, &f.Definition, &f.Instance, &f.Configuration, &f.Task, &f.Assignment, &f.PolicyBasis, &f.DecisionRef, &f.GenerationRef, &f.Custody}
	for _, field := range fields {
		if len(remaining) < 2 {
			return runtime.LaunchProjection{}, ErrInput
		}
		n := int(binary.BigEndian.Uint16(remaining[:2]))
		remaining = remaining[2:]
		if n == 0 || n > 256 || n > len(remaining) {
			return runtime.LaunchProjection{}, ErrInput
		}
		*field = string(remaining[:n])
		remaining = remaining[n:]
	}
	if len(remaining) != 40 {
		return runtime.LaunchProjection{}, ErrInput
	}
	for index, revision := range []*uint64{&f.BindingRevision, &f.PolicyRevision, &f.ScopeRevision, &f.DefinitionRevision, &f.AssignmentRevision} {
		*revision = binary.BigEndian.Uint64(remaining[index*8 : index*8+8])
		if *revision == 0 || *revision > 1<<63-1 {
			return runtime.LaunchProjection{}, ErrInput
		}
	}
	p, err := runtime.NewLaunchProjection(f)
	if err != nil {
		return runtime.LaunchProjection{}, ErrInput
	}
	canonical, err := encodeProjection(p)
	if err != nil || !bytes.Equal(canonical, b) {
		return runtime.LaunchProjection{}, ErrInput
	}
	return p, nil
}
