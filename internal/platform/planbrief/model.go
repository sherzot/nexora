package planbrief

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"
)

var ErrInvalid = errors.New("planbrief: invalid data")

type Criterion struct {
	ID           string `json:"id"`
	Criterion    string `json:"criterion"`
	Verification string `json:"verification"`
}
type Brief struct {
	SchemaVersion int         `json:"schemaVersion"`
	Title         string      `json:"title"`
	Objective     string      `json:"objective"`
	InScope       []string    `json:"inScope"`
	OutOfScope    []string    `json:"outOfScope"`
	Acceptance    []Criterion `json:"acceptance"`
	Constraints   []string    `json:"constraints"`
}
type Step struct {
	ID            string   `json:"id"`
	Goal          string   `json:"goal"`
	Role          string   `json:"role"`
	Deliverable   string   `json:"deliverable"`
	DependsOn     []string `json:"dependsOn"`
	AcceptanceIDs []string `json:"acceptanceIDs"`
	Verification  string   `json:"verification"`
}
type Plan struct {
	SchemaVersion int      `json:"schemaVersion"`
	Summary       string   `json:"summary"`
	Steps         []Step   `json:"steps"`
	Assumptions   []string `json:"assumptions"`
	OpenQuestions []string `json:"openQuestions"`
	Risks         []string `json:"risks"`
}
type Provenance struct {
	Model            string `json:"model"`
	ManifestDigest   string `json:"manifestDigest"`
	PromptVersion    string `json:"promptVersion"`
	PromptSHA256     string `json:"promptSha256"`
	SchemaVersion    string `json:"schemaVersion"`
	SchemaSHA256     string `json:"schemaSha256"`
	SourceTreeSHA256 string `json:"sourceTreeSha256"`
	Slot             string `json:"slot"`
	InputTokens      int64  `json:"inputTokens"`
	OutputTokens     int64  `json:"outputTokens"`
}
type Disposition struct {
	Completion string `json:"completion"`
	Effect     string `json:"effect"`
}
type Envelope struct {
	EnvelopeVersion      int         `json:"envelopeVersion"`
	SourceBrief          Brief       `json:"sourceBrief"`
	SourceBriefCanonical string      `json:"sourceBriefCanonical"`
	SourceBriefSHA256    string      `json:"sourceBriefSha256"`
	Plan                 Plan        `json:"plan"`
	Provenance           Provenance  `json:"provenance"`
	Disposition          Disposition `json:"disposition"`
}

// ecmaSpace matches ECMAScript WhiteSpace and LineTerminator, not Go's
// broader Unicode White_Space property (notably U+0085).
func ecmaSpace(r rune) bool {
	switch r {
	case 0x0009, 0x000B, 0x000C, 0x0020, 0x00A0, 0xFEFF, 0x000A, 0x000D, 0x2028, 0x2029, 0x1680, 0x202F, 0x205F, 0x3000:
		return true
	}
	return r >= 0x2000 && r <= 0x200A
}
func text(v string, max int) bool {
	return utf8.ValidString(v) && strings.TrimFunc(v, ecmaSpace) != "" && utf8.RuneCountInString(v) <= max
}
func list(v []string, min, max, length int) bool {
	if v == nil || len(v) < min || len(v) > max {
		return false
	}
	for _, s := range v {
		if !text(s, length) {
			return false
		}
	}
	return true
}
func validAC(s string) bool {
	for i := 1; i <= 20; i++ {
		if s == fmt.Sprintf("AC-%02d", i) {
			return true
		}
	}
	return false
}
func ValidateBrief(b Brief) error {
	if b.SchemaVersion != 1 || !text(b.Title, 160) || !text(b.Objective, 4000) || !list(b.InScope, 1, 20, 500) || !list(b.OutOfScope, 1, 20, 500) || !list(b.Constraints, 0, 20, 500) || len(b.Acceptance) < 1 || len(b.Acceptance) > 20 {
		return ErrInvalid
	}
	seen := map[string]bool{}
	for _, a := range b.Acceptance {
		if !validAC(a.ID) || seen[a.ID] || !text(a.Criterion, 500) || !text(a.Verification, 500) {
			return ErrInvalid
		}
		seen[a.ID] = true
	}
	return nil
}
func ValidatePlan(p Plan, b Brief) error {
	if ValidateBrief(b) != nil || p.SchemaVersion != 1 || !text(p.Summary, 500) || len(p.Steps) < 1 || len(p.Steps) > 8 || !list(p.Assumptions, 0, 8, 300) || !list(p.OpenQuestions, 0, 8, 300) || !list(p.Risks, 0, 8, 300) {
		return ErrInvalid
	}
	allowed := map[string]bool{}
	covered := map[string]bool{}
	prior := map[string]bool{}
	for _, a := range b.Acceptance {
		allowed[a.ID] = true
	}
	for i, s := range p.Steps {
		if s.ID != fmt.Sprintf("S%02d", i+1) || !text(s.Goal, 300) || !text(s.Deliverable, 300) || !text(s.Verification, 300) || !list(s.DependsOn, 0, 7, 3) || !list(s.AcceptanceIDs, 1, 20, 5) {
			return ErrInvalid
		}
		switch s.Role {
		case "planner", "architect", "frontend", "backend", "qa", "security":
		default:
			return ErrInvalid
		}
		seen := map[string]bool{}
		for _, d := range s.DependsOn {
			if !prior[d] || seen[d] {
				return ErrInvalid
			}
			seen[d] = true
		}
		seen = map[string]bool{}
		for _, a := range s.AcceptanceIDs {
			if !allowed[a] || seen[a] {
				return ErrInvalid
			}
			seen[a] = true
			covered[a] = true
		}
		prior[s.ID] = true
	}
	if len(covered) != len(allowed) {
		return ErrInvalid
	}
	return nil
}
