package planbrief

import (
	"bytes"
	"encoding/json"
	"io"
	"strconv"
	"unicode/utf8"
)

// StrictJSON validates decoded keys before unmarshalling and rejects surrogate
// replacement, which encoding/json otherwise silently permits.
func StrictJSON(b []byte, maxBytes, maxDepth int) error {
	if len(b) > maxBytes || !utf8.Valid(b) || bytes.HasPrefix(b, []byte{239, 187, 191}) {
		return ErrInvalid
	}
	for i := 0; i < len(b); i++ {
		if b[i] != '"' {
			continue
		}
		start := i
		i++
		for ; i < len(b); i++ {
			if b[i] == '"' {
				break
			}
			if b[i] != '\\' {
				continue
			}
			i++
			if i >= len(b) {
				return ErrInvalid
			}
			if b[i] != 'u' {
				continue
			}
			if i+4 >= len(b) {
				return ErrInvalid
			}
			n, e := strconv.ParseUint(string(b[i+1:i+5]), 16, 16)
			if e != nil {
				return ErrInvalid
			}
			i += 4
			if n >= 0xD800 && n <= 0xDBFF {
				if i+6 >= len(b) || b[i+1] != '\\' || b[i+2] != 'u' {
					return ErrInvalid
				}
				low, e := strconv.ParseUint(string(b[i+3:i+7]), 16, 16)
				if e != nil || low < 0xDC00 || low > 0xDFFF {
					return ErrInvalid
				}
				i += 6
			} else if n >= 0xDC00 && n <= 0xDFFF {
				return ErrInvalid
			}
		}
		if i >= len(b) || i == start {
			return ErrInvalid
		}
	}
	d := json.NewDecoder(bytes.NewReader(b))
	d.UseNumber()
	var value func(int) error
	value = func(depth int) error {
		if depth > maxDepth {
			return ErrInvalid
		}
		t, e := d.Token()
		if e != nil {
			return ErrInvalid
		}
		switch t {
		case json.Delim('{'):
			seen := map[string]bool{}
			for d.More() {
				k, e := d.Token()
				s, ok := k.(string)
				if e != nil || !ok || seen[s] {
					return ErrInvalid
				}
				seen[s] = true
				if value(depth+1) != nil {
					return ErrInvalid
				}
			}
			end, e := d.Token()
			if e != nil || end != json.Delim('}') {
				return ErrInvalid
			}
		case json.Delim('['):
			for d.More() {
				if value(depth+1) != nil {
					return ErrInvalid
				}
			}
			end, e := d.Token()
			if e != nil || end != json.Delim(']') {
				return ErrInvalid
			}
		case json.Delim('}'), json.Delim(']'):
			return ErrInvalid
		}
		return nil
	}
	if value(0) != nil {
		return ErrInvalid
	}
	if _, e := d.Token(); e != io.EOF {
		return ErrInvalid
	}
	return nil
}
func strictDecode(b []byte, out any, limit, depth int) error {
	if StrictJSON(b, limit, depth) != nil {
		return ErrInvalid
	}
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	if d.Decode(out) != nil {
		return ErrInvalid
	}
	return nil
}
func exact(b []byte, keys ...string) bool {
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
func DecodeBrief(b []byte) (Brief, error) {
	var out Brief
	if strictDecode(b, &out, 65536, 4) != nil || !exact(b, "schemaVersion", "title", "objective", "inScope", "outOfScope", "acceptance", "constraints") || ValidateBrief(out) != nil {
		return Brief{}, ErrInvalid
	}
	var m map[string]json.RawMessage
	json.Unmarshal(b, &m)
	var criteria []json.RawMessage
	json.Unmarshal(m["acceptance"], &criteria)
	for _, a := range criteria {
		if !exact(a, "id", "criterion", "verification") {
			return Brief{}, ErrInvalid
		}
	}
	c, e := CanonicalBrief(out)
	if e != nil || len(c) > 65536 {
		return Brief{}, ErrInvalid
	}
	return out, nil
}
func canonical(v any) ([]byte, error) {
	var b bytes.Buffer
	e := json.NewEncoder(&b)
	e.SetEscapeHTML(false)
	e.SetIndent("", "  ")
	if e.Encode(v) != nil {
		return nil, ErrInvalid
	}
	data := b.Bytes()
	var out bytes.Buffer
	for i := 0; i < len(data); i++ {
		if data[i] == '\\' && i+6 <= len(data) && (string(data[i:i+6]) == `\u2028` || string(data[i:i+6]) == `\u2029`) {
			previous := 0
			for j := i - 1; j >= 0 && data[j] == '\\'; j-- {
				previous++
			}
			if previous%2 == 0 {
				if data[i+5] == '8' {
					out.WriteRune('\u2028')
				} else {
					out.WriteRune('\u2029')
				}
				i += 5
				continue
			}
		}
		out.WriteByte(data[i])
	}
	return out.Bytes(), nil
}
func CanonicalBrief(b Brief) ([]byte, error) {
	if ValidateBrief(b) != nil {
		return nil, ErrInvalid
	}
	return canonical(b)
}
func DecodePlan(data []byte, b Brief) (Plan, error) {
	var p Plan
	if strictDecode(data, &p, 16384, 8) != nil || !exact(data, "schemaVersion", "summary", "steps", "assumptions", "openQuestions", "risks") || ValidatePlan(p, b) != nil {
		return Plan{}, ErrInvalid
	}
	var m map[string]json.RawMessage
	json.Unmarshal(data, &m)
	var steps []json.RawMessage
	json.Unmarshal(m["steps"], &steps)
	for _, s := range steps {
		if !exact(s, "id", "goal", "role", "deliverable", "dependsOn", "acceptanceIDs", "verification") {
			return Plan{}, ErrInvalid
		}
	}
	return p, nil
}
func CanonicalPlan(p Plan) ([]byte, error) { return canonical(p) }

// DecodeStrict applies contract JSON validation before typed decoding.
func DecodeStrict(data []byte, maxDepth int, out any) error {
	return strictDecode(data, out, 131072, maxDepth)
}
