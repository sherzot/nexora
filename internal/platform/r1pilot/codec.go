package r1pilot

import (
	"bytes"
	"encoding/json"
	"github.com/sherzot/nexora/internal/inference"
	"io"
	"unicode/utf8"
)

type Request struct {
	Version         int    `json:"version"`
	Operation       string `json:"operation"`
	Token           string `json:"token,omitempty"`
	ParentRun       string `json:"parent_run,omitempty"`
	ExecutionConfig string `json:"execution_config,omitempty"`
	FixtureID       string `json:"fixture_id,omitempty"`
	Prompt          string `json:"prompt,omitempty"`
}

func uniqueJSON(b []byte) error {
	if !utf8.Valid(b) {
		return inference.ErrInvalid
	}
	d := json.NewDecoder(bytes.NewReader(b))
	var value func() error
	depth := 0
	value = func() error {
		depth++
		defer func() { depth-- }()
		if depth > 16 {
			return inference.ErrInvalid
		}
		tok, e := d.Token()
		if e != nil {
			return inference.ErrInvalid
		}
		switch tok {
		case json.Delim('{'):
			seen := map[string]bool{}
			for d.More() {
				k, e := d.Token()
				if e != nil {
					return inference.ErrInvalid
				}
				s, ok := k.(string)
				if !ok || seen[s] {
					return inference.ErrInvalid
				}
				seen[s] = true
				if e = value(); e != nil {
					return e
				}
			}
			_, e = d.Token()
			return e
		case json.Delim('['):
			for d.More() {
				if e = value(); e != nil {
					return e
				}
			}
			_, e = d.Token()
			return e
		}
		return nil
	}
	if e := value(); e != nil {
		return inference.ErrInvalid
	}
	if _, e := d.Token(); e != io.EOF {
		return inference.ErrInvalid
	}
	return nil
}
func exactKeys(b []byte, keys ...string) bool {
	var m map[string]json.RawMessage
	if json.Unmarshal(b, &m) != nil || len(m) != len(keys) {
		return false
	}
	for _, k := range keys {
		if _, ok := m[k]; !ok {
			return false
		}
	}
	return true
}
func validToken(s string) bool { return inference.ValidToken(s) }
func Decode(b []byte) (Request, error) {
	var r Request
	if len(b) > 16384 || uniqueJSON(b) != nil || json.Unmarshal(b, &r) != nil || r.Version != 1 {
		return r, inference.ErrInvalid
	}
	keys := []string{"version", "operation"}
	switch r.Operation {
	case "issue", "execute":
		keys = append(keys, "parent_run", "execution_config", "fixture_id", "prompt")
		if r.Operation == "execute" {
			keys = append(keys, "token")
		}
		if inference.ValidateIntent(inference.Intent{ParentRun: r.ParentRun, ExecutionConfig: r.ExecutionConfig, FixtureID: r.FixtureID, Prompt: r.Prompt}) != nil {
			return r, inference.ErrInvalid
		}
	case "lookup", "cancel":
		keys = append(keys, "token")
	default:
		return r, inference.ErrInvalid
	}
	if !exactKeys(b, keys...) || (r.Operation != "issue" && !validToken(r.Token)) {
		return r, inference.ErrInvalid
	}
	return r, nil
}
