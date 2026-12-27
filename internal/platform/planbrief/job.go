package planbrief

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"syscall"
	"time"
)

var ErrFrozen = errors.New("planbrief: FROZEN; retain root, do not retry")
var ErrWaitReview = errors.New("planbrief: WAIT_REVIEW; no dispatch eligible")
var ErrBusy = errors.New("planbrief: coordinator unavailable/busy")
var ErrPreflight = errors.New("planbrief: preflight blocked")
var slots = []string{"Q01", "Q02", "Q03", "Q04", "Q05", "D01"}

// SourceFiles is the finite production/contract identity, not a repository scan.
var SourceFiles = []string{"cmd/plan-brief/main.go", "internal/platform/planbrief/client.go", "internal/platform/planbrief/codec.go", "internal/platform/planbrief/job.go", "internal/platform/planbrief/model.go", "docs/implementation/plan-m1/prompt.txt", "docs/implementation/plan-m1/plan.schema.json", "docs/implementation/plan-m1/qualification-fixtures.json", "web/virtual-office/src/task-brief/model.ts", "web/virtual-office/src/task-brief/plan.ts", "web/virtual-office/src/views/TaskBrief.tsx", "web/virtual-office/src/styles/task-brief.css"}

type Artifact struct {
	Path   string `json:"path"`
	SHA256 string `json:"sha256"`
}
type Acceptance struct {
	Version          int      `json:"version"`
	Root             string   `json:"root"`
	SourceRoot       string   `json:"sourceRoot"`
	SourceTreeSHA256 string   `json:"sourceTreeSha256"`
	PromptSHA256     string   `json:"promptSha256"`
	SchemaSHA256     string   `json:"schemaSha256"`
	SuiteSHA256      string   `json:"suiteSha256"`
	ADRSHA256        string   `json:"adrSha256"`
	ContractSHA256   string   `json:"contractSha256"`
	Model            string   `json:"model"`
	ManifestDigest   string   `json:"manifestDigest"`
	ToolSHA256       string   `json:"toolSha256"`
	Preflight        Artifact `json:"preflight"`
	AcceptedBy       string   `json:"acceptedBy"`
}
type Preflight struct {
	Version              int           `json:"version"`
	Status               string        `json:"status"`
	Model                string        `json:"model"`
	ManifestDigest       string        `json:"manifestDigest"`
	CounterMethod        string        `json:"counterMethod"`
	PromptTokenLimit     int           `json:"promptTokenLimit"`
	RuntimeOverheadLimit int           `json:"runtimeOverheadLimit"`
	Counter              CounterConfig `json:"counter"`
	OperatingPoint       string        `json:"operatingPoint"`
	Artifacts            []Artifact    `json:"artifacts"`
	Evidence             []Artifact    `json:"evidence"`
}

// CounterEvidence is a versioned owner-local review record, never provider authority.
type CounterEvidence struct {
	Version                   int        `json:"version"`
	Kind                      string     `json:"kind"`
	Status                    string     `json:"status"`
	HelperSHA256              string     `json:"helperSha256"`
	ModelSHA256               string     `json:"modelSha256"`
	RuntimeArtifacts          []Artifact `json:"runtimeArtifacts"`
	AddSpecial                bool       `json:"addSpecial"`
	ParseSpecial              bool       `json:"parseSpecial"`
	RawPrompt                 bool       `json:"rawPrompt"`
	MaxRuntimeOverhead        int        `json:"maxRuntimeOverhead"`
	CPUOnly                   bool       `json:"cpuOnly"`
	NoWarmup                  bool       `json:"noWarmup"`
	FitDisabled               bool       `json:"fitDisabled"`
	PrivateSocket             bool       `json:"privateSocket"`
	PeerPIDVerified           bool       `json:"peerPidVerified"`
	ObservedPromptEvaluations *int64     `json:"observedPromptEvaluations"`
	ObservedGeneratedTokens   *int64     `json:"observedGeneratedTokens"`
	SourceEvidence            []Artifact `json:"sourceEvidence"`
}

func checkCounterEvidence(config CounterConfig) error {
	if len(config.RuntimeArtifacts) < 3 {
		return ErrPreflight
	}
	for _, item := range []struct {
		record Artifact
		kind   string
	}{{config.ParityEvidence, "counter-parity"}, {config.StartupEvidence, "counter-startup"}} {
		raw, e := readPrivate(item.record.Path, 256*1024)
		if e != nil || hash(raw) != item.record.SHA256 {
			return ErrPreflight
		}
		var proof CounterEvidence
		if strict(raw, &proof) != nil || proof.Version != 2 || proof.Kind != item.kind || proof.Status != "PASS" || proof.HelperSHA256 != config.Helper.SHA256 || proof.ModelSHA256 != config.Model.SHA256 || !proof.AddSpecial || !proof.ParseSpecial || !proof.RawPrompt || proof.MaxRuntimeOverhead != 512 || !proof.CPUOnly || !proof.NoWarmup || !proof.FitDisabled || !proof.PrivateSocket || !proof.PeerPIDVerified || proof.ObservedPromptEvaluations == nil || proof.ObservedGeneratedTokens == nil || *proof.ObservedPromptEvaluations != 0 || *proof.ObservedGeneratedTokens != 0 || len(proof.SourceEvidence) < 2 {
			return ErrPreflight
		}
		if len(proof.RuntimeArtifacts) != len(config.RuntimeArtifacts) {
			return ErrPreflight
		}
		for i, a := range config.RuntimeArtifacts {
			if proof.RuntimeArtifacts[i] != a {
				return ErrPreflight
			}
		}
		for _, a := range proof.SourceEvidence {
			real, e := filepath.EvalSymlinks(a.Path)
			if e != nil || real != a.Path {
				return ErrPreflight
			}
			actual, e := hashFile(a.Path)
			if e != nil || actual != a.SHA256 {
				return ErrPreflight
			}
		}
	}
	return nil
}

type batch struct {
	Version          int        `json:"version"`
	Acceptance       Acceptance `json:"acceptance"`
	AcceptanceSHA256 string     `json:"acceptanceSha256"`
	Slots            []string   `json:"slots"`
}
type material struct {
	Version          int    `json:"version"`
	Slot             string `json:"slot"`
	AcceptanceSHA256 string `json:"acceptanceSha256"`
	SourceTreeSHA256 string `json:"sourceTreeSha256"`
	BriefCanonical   string `json:"briefCanonical"`
	Prompt           string `json:"prompt"`
}
type attemptRecord struct {
	Version          int    `json:"version"`
	Slot             string `json:"slot"`
	AcceptanceSHA256 string `json:"acceptanceSha256"`
}
type terminal struct {
	Version        int    `json:"version"`
	Slot           string `json:"slot"`
	Status         string `json:"status"`
	Effect         string `json:"effect"`
	ResultSHA256   string `json:"resultSha256"`
	MaterialSHA256 string `json:"materialSha256"`
	ResponseSHA256 string `json:"responseSha256"`
}
type ReviewCheck struct {
	Index    int    `json:"index"`
	Pass     bool   `json:"pass"`
	Evidence string `json:"evidence"`
}
type Review struct {
	Version          int           `json:"version"`
	Slot             string        `json:"slot"`
	SourceTreeSHA256 string        `json:"sourceTreeSha256"`
	PromptSHA256     string        `json:"promptSha256"`
	SchemaSHA256     string        `json:"schemaSha256"`
	SuiteSHA256      string        `json:"suiteSha256"`
	AcceptanceSHA256 string        `json:"acceptanceSha256"`
	MaterialSHA256   string        `json:"materialSha256"`
	BriefCanonical   string        `json:"briefCanonical"`
	PlanCanonical    string        `json:"planCanonical"`
	ResponseSHA256   string        `json:"responseSha256"`
	ResultSHA256     string        `json:"resultSha256"`
	Reviewer         string        `json:"reviewer"`
	ReviewerKind     string        `json:"reviewerKind"`
	Checks           []ReviewCheck `json:"checks"`
	Verdict          string        `json:"verdict"`
}
type fixture struct {
	Slot           string   `json:"slot"`
	Brief          Brief    `json:"brief"`
	SemanticRubric []string `json:"semanticRubric"`
}
type suite struct {
	Cases []fixture `json:"cases"`
}
type coordinator struct {
	root            string
	directory       *os.File
	lock            *os.File
	b               batch
	acceptanceBytes []byte
}

// BuildPrompt inserts exactly one canonical Brief into the frozen Q2 framing.
func matchesPrompt(t, b, p []byte) bool {
	built, e := BuildPrompt(t, b)
	return e == nil && bytes.Equal(built, p)
}
func BuildPrompt(template, canonical []byte) ([]byte, error) {
	marker := []byte("{{BRIEF_JSON}}")
	if len(template) > 1536 || bytes.Count(template, marker) != 1 {
		return nil, ErrInvalid
	}
	if len(canonical) > 4096 {
		return nil, ErrInvalid
	}
	return bytes.Replace(template, marker, canonical, 1), nil
}
func hash(b []byte) string { v := sha256.Sum256(b); return hex.EncodeToString(v[:]) }
func hashFile(path string) (string, error) {
	f, e := os.Open(path)
	if e != nil {
		return "", e
	}
	defer f.Close()
	h := sha256.New()
	_, e = io.Copy(h, f)
	return hex.EncodeToString(h.Sum(nil)), e
}
func strict(b []byte, v any) error {
	if e := StrictJSON(b, 256*1024, 16); e != nil {
		return e
	}
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	return d.Decode(v)
}
func encode(v any) []byte { b, _ := json.MarshalIndent(v, "", "  "); return append(b, '\n') }
func privateDir(path string) (*os.File, error) {
	real, e := filepath.EvalSymlinks(path)
	if e != nil || real != path || !filepath.IsAbs(path) || filepath.Clean(path) != path {
		return nil, ErrInvalid
	}
	for p := path; ; p = filepath.Dir(p) {
		s, e := os.Lstat(p)
		if e != nil || s.Mode()&os.ModeSymlink != 0 || !s.IsDir() || s.Mode().Perm()&0022 != 0 {
			return nil, ErrInvalid
		}
		if p == "/" {
			break
		}
	}
	fd, e := syscall.Open(path, syscall.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_DIRECTORY, 0)
	if e != nil {
		return nil, e
	}
	f := os.NewFile(uintptr(fd), path)
	s, e := f.Stat()
	if e != nil || s.Mode().Perm() != 0700 || s.Sys().(*syscall.Stat_t).Uid != uint32(os.Geteuid()) {
		f.Close()
		return nil, ErrInvalid
	}
	ls, e := os.Lstat(path)
	if e != nil || !os.SameFile(s, ls) {
		f.Close()
		return nil, ErrInvalid
	}
	return f, nil
}
func readPrivate(path string, limit int64) ([]byte, error) {
	parent, e := privateDir(filepath.Dir(path))
	if e != nil {
		return nil, e
	}
	defer parent.Close()
	r, e := os.OpenRoot(filepath.Dir(path))
	if e != nil {
		return nil, e
	}
	defer r.Close()
	f, e := r.OpenFile(filepath.Base(path), os.O_RDONLY|syscall.O_NOFOLLOW, 0)
	if e != nil {
		return nil, e
	}
	defer f.Close()
	s, e := f.Stat()
	if e != nil || !s.Mode().IsRegular() || s.Mode().Perm() != 0600 || s.Sys().(*syscall.Stat_t).Uid != uint32(os.Geteuid()) || s.Sys().(*syscall.Stat_t).Nlink != 1 || s.Size() > limit {
		return nil, ErrInvalid
	}
	b, e := io.ReadAll(io.LimitReader(f, limit+1))
	if len(b) > int(limit) {
		return nil, ErrInvalid
	}
	return b, e
}
func put(path string, b []byte) error {
	dir, e := privateDir(filepath.Dir(path))
	if e != nil {
		return e
	}
	defer dir.Close()
	r, e := os.OpenRoot(filepath.Dir(path))
	if e != nil {
		return e
	}
	defer r.Close()
	f, e := r.OpenFile(filepath.Base(path), os.O_WRONLY|os.O_CREATE|os.O_EXCL|syscall.O_NOFOLLOW, 0600)
	if e != nil {
		return e
	}
	_, e = f.Write(b)
	if e == nil {
		e = f.Sync()
	}
	ce := f.Close()
	if e != nil {
		return e
	}
	if ce != nil {
		return ce
	}
	return dir.Sync()
}
func mkdir(path string) error {
	p, e := privateDir(filepath.Dir(path))
	if e != nil {
		return e
	}
	defer p.Close()
	if e = os.Mkdir(path, 0700); e != nil {
		return e
	}
	return p.Sync()
}
func SourceIdentity(root string) (string, error) {
	paths := append([]string(nil), SourceFiles...)
	sort.Strings(paths)
	h := sha256.New()
	h.Write([]byte("NXP1SRC1"))
	for _, p := range paths {
		b, e := os.ReadFile(filepath.Join(root, p))
		if e != nil {
			return "", e
		}
		if len(b) > 4*1024*1024 {
			return "", ErrInvalid
		}
		binary.Write(h, binary.BigEndian, uint32(len(p)))
		h.Write([]byte(p))
		binary.Write(h, binary.BigEndian, uint64(len(b)))
		h.Write(b)
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}
func validateAccepted(a Acceptance) error {
	if a.Version != 1 || a.Model != Model || a.ManifestDigest != ManifestDigest || !text(a.AcceptedBy, 160) {
		return ErrInvalid
	}
	real, e := filepath.EvalSymlinks(a.SourceRoot)
	if e != nil || real != a.SourceRoot || !filepath.IsAbs(a.SourceRoot) {
		return ErrPreflight
	}
	source, e := SourceIdentity(a.SourceRoot)
	if e != nil || source != a.SourceTreeSHA256 {
		return ErrPreflight
	}
	for rel, want := range map[string]string{"docs/implementation/plan-m1/prompt.txt": a.PromptSHA256, "docs/implementation/plan-m1/plan.schema.json": a.SchemaSHA256, "docs/implementation/plan-m1/qualification-fixtures.json": a.SuiteSHA256, "docs/adr/ADR-019-bounded-local-engineering-plan.md": a.ADRSHA256, "docs/implementation/Plan-M1-contract.md": a.ContractSHA256} {
		got, e := hashFile(filepath.Join(a.SourceRoot, rel))
		if e != nil || got != want {
			return ErrPreflight
		}
	}
	exe, e := os.Executable()
	if e != nil {
		return e
	}
	got, e := hashFile(exe)
	if e != nil || got != a.ToolSHA256 {
		return ErrPreflight
	}
	return nil
}
func checkPreflight(a Acceptance) error {
	if e := validateAccepted(a); e != nil {
		return e
	}
	raw, e := readPrivate(a.Preflight.Path, 256*1024)
	if e != nil || hash(raw) != a.Preflight.SHA256 {
		return ErrPreflight
	}
	var proof Preflight
	if strict(raw, &proof) != nil || proof.Version != 2 || proof.Status != "PASS" || proof.Model != Model || proof.ManifestDigest != ManifestDigest || proof.CounterMethod != "exact-local-token-count" || proof.PromptTokenLimit != 5632 || proof.RuntimeOverheadLimit != 512 || proof.OperatingPoint != "ctx8192-predict2048" || len(proof.Artifacts) < 2 || len(proof.Evidence) < 2 {
		return ErrPreflight
	}
	if e := checkCounterEvidence(proof.Counter); e != nil {
		return e
	}
	all := append(append([]Artifact(nil), proof.Artifacts...), proof.Evidence...)
	all = append(all, proof.Counter.Helper, proof.Counter.Model, proof.Counter.ParityEvidence, proof.Counter.StartupEvidence)
	all = append(all, proof.Counter.RuntimeArtifacts...)
	for _, v := range all {
		real, e := filepath.EvalSymlinks(v.Path)
		if e != nil || real != v.Path {
			return ErrPreflight
		}
		s, e := os.Lstat(v.Path)
		if e != nil || !s.Mode().IsRegular() || s.Mode().Perm()&0022 != 0 {
			return ErrPreflight
		}
		got, e := hashFile(v.Path)
		if e != nil || got != v.SHA256 {
			return ErrPreflight
		}
	}
	return nil
}
func Init(root, acceptancePath string) error {
	if runtime.GOOS != "darwin" || runtime.GOARCH != "arm64" {
		return ErrPreflight
	}
	parent, e := privateDir(filepath.Dir(root))
	if e != nil {
		return e
	}
	parent.Close()
	raw, e := readPrivate(acceptancePath, 65536)
	if e != nil {
		return e
	}
	var a Acceptance
	if strict(raw, &a) != nil || a.Root != root {
		return ErrInvalid
	}
	if e = validateAccepted(a); e != nil {
		return e
	}
	if e = checkPreflight(a); e != nil {
		return e
	}
	if e = mkdir(root); e != nil {
		return e
	}
	for _, n := range []string{"attempts", "slots"} {
		if e = mkdir(filepath.Join(root, n)); e != nil {
			return e
		}
	}
	if e = put(filepath.Join(root, "coordinator.lock"), nil); e != nil {
		return e
	}
	return put(filepath.Join(root, "batch.json"), encode(batch{1, a, hash(raw), slots}))
}
func openCoordinator(root string) (*coordinator, error) {
	dir, e := privateDir(root)
	if e != nil {
		return nil, e
	}
	f, e := os.OpenFile(filepath.Join(root, "coordinator.lock"), os.O_RDWR|syscall.O_NOFOLLOW, 0)
	if e != nil {
		dir.Close()
		return nil, e
	}
	s, e := f.Stat()
	if e != nil || !s.Mode().IsRegular() || s.Mode().Perm() != 0600 || s.Sys().(*syscall.Stat_t).Nlink != 1 || s.Sys().(*syscall.Stat_t).Uid != uint32(os.Geteuid()) {
		f.Close()
		dir.Close()
		return nil, ErrInvalid
	}
	if syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB) != nil {
		f.Close()
		dir.Close()
		return nil, ErrBusy
	}
	c := &coordinator{root: root, directory: dir, lock: f}
	raw, e := readPrivate(filepath.Join(root, "batch.json"), 65536)
	if e != nil || strict(raw, &c.b) != nil || c.b.Version != 1 || c.b.Acceptance.Root != root || !equalStrings(c.b.Slots, slots) {
		c.close()
		return nil, ErrInvalid
	}
	return c, nil
}
func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
func (c *coordinator) close() {
	syscall.Flock(int(c.lock.Fd()), syscall.LOCK_UN)
	c.lock.Close()
	c.directory.Close()
}
func (c *coordinator) freeze(slot, stage, effect string, cause error) error {
	v := struct {
		Version          int    `json:"version"`
		Slot             string `json:"slot"`
		Stage            string `json:"stage"`
		Reason           string `json:"reason"`
		Effect           string `json:"effect"`
		AcceptanceSHA256 string `json:"acceptanceSha256"`
	}{1, slot, stage, cause.Error(), effect, c.b.AcceptanceSHA256}
	e := put(filepath.Join(c.root, "FROZEN.json"), encode(v))
	if e != nil {
		return fmt.Errorf("%w: failure persistence uncertain (%v)", ErrFrozen, e)
	}
	return fmt.Errorf("%w: %s", ErrFrozen, stage)
}
func (c *coordinator) fixtures() ([]fixture, error) {
	raw, e := os.ReadFile(filepath.Join(c.b.Acceptance.SourceRoot, "docs/implementation/plan-m1/qualification-fixtures.json"))
	if e != nil || hash(raw) != c.b.Acceptance.SuiteSHA256 || StrictJSON(raw, 128*1024, 12) != nil {
		return nil, ErrPreflight
	}
	var s suite
	if json.Unmarshal(raw, &s) != nil || len(s.Cases) != 5 {
		return nil, ErrInvalid
	}
	for i, f := range s.Cases {
		if f.Slot != slots[i] || len(f.SemanticRubric) < 1 {
			return nil, ErrInvalid
		}
	}
	return s.Cases, nil
}
func (c *coordinator) completed(slot string, t terminal) (Envelope, error) {
	var env Envelope
	dir := filepath.Join(c.root, "slots", slot)
	ar, e := readPrivate(filepath.Join(c.root, "attempts", slot+".json"), 65536)
	var attempt attemptRecord
	if e != nil || strict(ar, &attempt) != nil || attempt.Version != 1 || attempt.Slot != slot || attempt.AcceptanceSHA256 != c.b.AcceptanceSHA256 {
		return env, ErrFrozen
	}
	mb, e := readPrivate(filepath.Join(dir, "material.json"), 65536)
	var m material
	if e != nil || strict(mb, &m) != nil || hash(mb) != t.MaterialSHA256 || m.Version != 1 || m.Slot != slot || m.AcceptanceSHA256 != c.b.AcceptanceSHA256 || m.SourceTreeSHA256 != c.b.Acceptance.SourceTreeSHA256 {
		return env, ErrFrozen
	}
	brief, e := DecodeBrief([]byte(m.BriefCanonical))
	if e != nil {
		return env, ErrFrozen
	}
	canonical, e := CanonicalBrief(brief)
	if e != nil || string(canonical) != m.BriefCanonical || len(canonical) > 4096 {
		return env, ErrFrozen
	}
	onDisk, e := readPrivate(filepath.Join(dir, "brief.json"), 65536)
	if e != nil || !bytes.Equal(onDisk, canonical) {
		return env, ErrFrozen
	}
	prompt, e := readPrivate(filepath.Join(dir, "prompt.txt"), 5632)
	if e != nil || string(prompt) != m.Prompt {
		return env, ErrFrozen
	}
	prefix, e := os.ReadFile(filepath.Join(c.b.Acceptance.SourceRoot, "docs/implementation/plan-m1/prompt.txt"))
	if e != nil || hash(prefix) != c.b.Acceptance.PromptSHA256 || !matchesPrompt(prefix, canonical, prompt) {
		return env, ErrFrozen
	}
	if slot != "D01" {
		fs, e := c.fixtures()
		if e != nil {
			return env, ErrFrozen
		}
		for _, f := range fs {
			if f.Slot == slot {
				b, e := CanonicalBrief(f.Brief)
				if e != nil || !bytes.Equal(b, canonical) {
					return env, ErrFrozen
				}
			}
		}
	}
	var intent struct {
		Version        int    `json:"version"`
		Slot           string `json:"slot"`
		MaterialSHA256 string `json:"materialSha256"`
	}
	ib, e := readPrivate(filepath.Join(dir, "sent-intent.json"), 65536)
	if e != nil || strict(ib, &intent) != nil || intent.Version != 1 || intent.Slot != slot || intent.MaterialSHA256 != hash(mb) {
		return env, ErrFrozen
	}
	raw, e := readPrivate(filepath.Join(dir, "response.json"), 128*1024)
	if e != nil || hash(raw) != t.ResponseSHA256 {
		return env, ErrFrozen
	}
	response, e := DecodeResponse(raw)
	if e != nil {
		return env, ErrFrozen
	}
	result, e := readPrivate(filepath.Join(dir, "result.json"), 96*1024)
	if e != nil || hash(result) != t.ResultSHA256 || strict(result, &env) != nil {
		return env, ErrFrozen
	}
	b, e := CanonicalBrief(env.SourceBrief)
	if e != nil || !bytes.Equal(b, canonical) || env.SourceBriefCanonical != string(canonical) || env.SourceBriefSHA256 != hash(canonical) || env.EnvelopeVersion != 1 || env.Disposition != (Disposition{Completion: "proposed", Effect: "response_observed"}) {
		return env, ErrFrozen
	}
	plan, e := DecodePlan([]byte(response.Text), brief)
	if e != nil {
		return env, ErrFrozen
	}
	p, e := CanonicalPlan(plan)
	ep, ee := CanonicalPlan(env.Plan)
	if e != nil || ee != nil || !bytes.Equal(p, ep) {
		return env, ErrFrozen
	}
	a := c.b.Acceptance
	expected := Provenance{Model: Model, ManifestDigest: ManifestDigest, PromptVersion: "plan-m1-prompt/2", PromptSHA256: a.PromptSHA256, SchemaVersion: "plan-m1-plan/1", SchemaSHA256: a.SchemaSHA256, SourceTreeSHA256: a.SourceTreeSHA256, Slot: slot, InputTokens: *response.InputTokens, OutputTokens: *response.OutputTokens}
	if env.Provenance != expected {
		return env, ErrFrozen
	}
	names, e := os.ReadDir(dir)
	if e != nil {
		return env, ErrFrozen
	}
	allowed := map[string]bool{"material.json": true, "brief.json": true, "prompt.txt": true, "sent-intent.json": true, "response.json": true, "result.json": true, "terminal.json": true, "review.json": true}
	for _, n := range names {
		if !allowed[n.Name()] || n.IsDir() {
			return env, ErrFrozen
		}
	}
	return env, nil
}
func (c *coordinator) validateReview(slot string, t terminal) error {
	dir := filepath.Join(c.root, "slots", slot)
	if _, e := c.completed(slot, t); e != nil {
		return e
	}
	raw, e := readPrivate(filepath.Join(dir, "review.json"), 128*1024)
	if errors.Is(e, os.ErrNotExist) {
		return ErrWaitReview
	}
	if e != nil {
		return ErrFrozen
	}
	var r Review
	if strict(raw, &r) != nil {
		return ErrFrozen
	}
	result, e := readPrivate(filepath.Join(dir, "result.json"), 96*1024)
	if e != nil || hash(result) != t.ResultSHA256 {
		return ErrFrozen
	}
	var env Envelope
	if strict(result, &env) != nil {
		return ErrFrozen
	}
	plan, e := CanonicalPlan(env.Plan)
	if e != nil {
		return ErrFrozen
	}
	a := c.b.Acceptance
	if r.Version != 1 || r.Slot != slot || r.SourceTreeSHA256 != a.SourceTreeSHA256 || r.PromptSHA256 != a.PromptSHA256 || r.SchemaSHA256 != a.SchemaSHA256 || r.SuiteSHA256 != a.SuiteSHA256 || r.AcceptanceSHA256 != c.b.AcceptanceSHA256 || r.MaterialSHA256 != t.MaterialSHA256 || r.BriefCanonical != env.SourceBriefCanonical || r.PlanCanonical != string(plan) || r.ResponseSHA256 != t.ResponseSHA256 || r.ResultSHA256 != t.ResultSHA256 || !text(r.Reviewer, 160) || (r.ReviewerKind != "agent" && r.ReviewerKind != "human") || r.Verdict != "PASS" {
		return ErrFrozen
	}
	count := 10
	if slot != "D01" {
		fs, e := c.fixtures()
		if e != nil {
			return e
		}
		for _, f := range fs {
			if f.Slot == slot {
				count = len(f.SemanticRubric)
			}
		}
	}
	if len(r.Checks) != count {
		return ErrFrozen
	}
	for i, v := range r.Checks {
		if v.Index != i+1 || !v.Pass || !text(v.Evidence, 1000) {
			return ErrFrozen
		}
	}
	return nil
}
func (c *coordinator) eligibility(requested string) (string, error) {
	for _, folder := range []string{"attempts", "slots"} {
		entries, e := os.ReadDir(filepath.Join(c.root, folder))
		if e != nil {
			return "FROZEN", ErrFrozen
		}
		for _, entry := range entries {
			valid := false
			for _, slot := range slots {
				name := slot
				if folder == "attempts" {
					name += ".json"
				}
				if entry.Name() == name {
					valid = true
				}
			}
			if !valid {
				return "FROZEN", ErrFrozen
			}
		}
	}

	if _, e := os.Lstat(filepath.Join(c.root, "FROZEN.json")); !errors.Is(e, os.ErrNotExist) {
		return "FROZEN", ErrFrozen
	}
	for index, slot := range slots {
		attempt := filepath.Join(c.root, "attempts", slot+".json")
		_, e := os.Lstat(attempt)
		if errors.Is(e, os.ErrNotExist) {
			if _, oe := os.Lstat(filepath.Join(c.root, "slots", slot)); !errors.Is(oe, os.ErrNotExist) {
				return "FROZEN", ErrFrozen
			}
			for _, later := range slots[index+1:] {
				for _, p := range []string{filepath.Join(c.root, "attempts", later+".json"), filepath.Join(c.root, "slots", later)} {
					if _, le := os.Lstat(p); !errors.Is(le, os.ErrNotExist) {
						return "FROZEN", ErrFrozen
					}
				}
			}
			if requested == "" {
				return "ELIGIBLE_" + slot, nil
			}
			if requested != slot {
				return "OUT_OF_ORDER", ErrInvalid
			}
			return "ELIGIBLE_" + slot, nil
		}
		if e != nil {
			return "FROZEN", ErrFrozen
		}
		raw, e := readPrivate(filepath.Join(c.root, "slots", slot, "terminal.json"), 65536)
		var t terminal
		if e != nil || strict(raw, &t) != nil || t.Version != 1 || t.Slot != slot || t.Status != "PASS" || t.Effect != "response_observed" {
			return "FROZEN", ErrFrozen
		}
		if e = c.validateReview(slot, t); e != nil {
			if errors.Is(e, ErrWaitReview) {
				return "WAIT_REVIEW_" + slot, e
			}
			return "FROZEN", e
		}
		if requested == slot {
			return "CONSUMED", ErrFrozen
		}
	}
	if requested == "" {
		return "COMPLETE", nil
	}
	return "COMPLETE", ErrFrozen
}

// Inspect is read-only, including for incomplete/crashed/frozen roots.
func Inspect(root string) (string, error) {
	c, e := openCoordinator(root)
	if e != nil {
		return "", e
	}
	defer c.close()
	return c.eligibility("")
}

type provider interface {
	Check(context.Context) error
	Generate(context.Context, string) (Result, error)
}
type jobHooks struct {
	countPrompt func(context.Context, string) (int, error)
	provider    provider
	preflight   func(Acceptance) error
	afterIntent func() error
	write       func(string, []byte) error
}

func Execute(ctx context.Context, root, slot, briefPath string) (*Envelope, error) {
	// The lazy counter runs only after durable attempt registration and v2 preflight.
	var approved *Preflight
	preflight := func(a Acceptance) error {
		if e := checkPreflight(a); e != nil {
			return e
		}
		raw, e := readPrivate(a.Preflight.Path, 256*1024)
		if e != nil || hash(raw) != a.Preflight.SHA256 {
			return ErrPreflight
		}
		var p Preflight
		if strict(raw, &p) != nil {
			return ErrPreflight
		}
		approved = &p
		return nil
	}
	count := func(ctx context.Context, prompt string) (int, error) {
		if approved == nil {
			return 0, ErrPreflight
		}
		helper, e := StartCounter(ctx, approved.Counter)
		if e != nil {
			return 0, e
		}
		n, countErr := helper.Count(ctx, prompt)
		closeErr := helper.Close()
		if closeErr != nil {
			return 0, closeErr
		}
		return n, countErr
	}
	return execute(ctx, root, slot, briefPath, jobHooks{provider: NewClient(), preflight: preflight, countPrompt: count, write: put})
}
func execute(ctx context.Context, root, slot, briefPath string, h jobHooks) (*Envelope, error) {
	valid := false
	for _, s := range slots {
		if slot == s {
			valid = true
		}
	}
	if !valid || (slot == "D01") != (briefPath != "") {
		return nil, ErrInvalid
	}
	c, e := openCoordinator(root)
	if e != nil {
		return nil, e
	}
	defer c.close()
	if _, e = c.eligibility(slot); e != nil {
		if errors.Is(e, ErrFrozen) {
			return nil, c.freeze(slot, "eligibility", "not_sent", e)
		}
		return nil, e
	}
	attempt := struct {
		Version          int    `json:"version"`
		Slot             string `json:"slot"`
		AcceptanceSHA256 string `json:"acceptanceSha256"`
	}{1, slot, c.b.AcceptanceSHA256}
	if e = h.write(filepath.Join(root, "attempts", slot+".json"), encode(attempt)); e != nil {
		return nil, c.freeze(slot, "attempt", "not_sent", e)
	}
	effect := "not_sent"
	fail := func(stage string, cause error) (*Envelope, error) { return nil, c.freeze(slot, stage, effect, cause) }
	if e = h.preflight(c.b.Acceptance); e != nil {
		return fail("preflight", e)
	}
	var brief Brief
	if slot == "D01" {
		raw, e := readPrivate(briefPath, 65536)
		if e != nil {
			return fail("brief", e)
		}
		brief, e = DecodeBrief(raw)
		if e != nil {
			return fail("brief", e)
		}
	} else {
		fs, e := c.fixtures()
		if e != nil {
			return fail("fixture", e)
		}
		for _, f := range fs {
			if f.Slot == slot {
				brief = f.Brief
			}
		}
	}
	canonical, e := CanonicalBrief(brief)
	if e != nil || len(canonical) > 4096 {
		return fail("budget", ErrInvalid)
	}
	prompt, e := os.ReadFile(filepath.Join(c.b.Acceptance.SourceRoot, "docs/implementation/plan-m1/prompt.txt"))
	if e != nil || len(prompt) > 1536 || hash(prompt) != c.b.Acceptance.PromptSHA256 {
		return fail("prompt", ErrPreflight)
	}
	prompt, e = BuildPrompt(prompt, canonical)
	if e != nil {
		return fail("prompt", e)
	}
	ctx, cancel := context.WithTimeout(ctx, 120*time.Second)
	defer cancel()
	// Until a verified local counter is wired, production fails closed before any provider call.
	if h.countPrompt == nil {
		return fail("prompt_count", ErrPreflight)
	}
	count, e := h.countPrompt(ctx, string(prompt))
	if e != nil || ctx.Err() != nil || count <= 0 || count > 5632 {
		return fail("prompt_count", ErrPreflight)
	}
	if e = h.provider.Check(ctx); e != nil {
		return fail("metadata", e)
	}
	dir := filepath.Join(root, "slots", slot)
	if e = mkdir(dir); e != nil {
		return fail("slot", e)
	}
	m := material{1, slot, c.b.AcceptanceSHA256, c.b.Acceptance.SourceTreeSHA256, string(canonical), string(prompt)}
	mb := encode(m)
	for name, b := range map[string][]byte{"material.json": mb, "brief.json": canonical, "prompt.txt": prompt} {
		if e = h.write(filepath.Join(dir, name), b); e != nil {
			return fail("material", e)
		}
	}
	effect = "may_have_run"
	if e = h.write(filepath.Join(dir, "sent-intent.json"), encode(struct {
		Version        int    `json:"version"`
		Slot           string `json:"slot"`
		MaterialSHA256 string `json:"materialSha256"`
	}{1, slot, hash(mb)})); e != nil {
		return fail("intent", e)
	}
	if h.afterIntent != nil {
		if e = h.afterIntent(); e != nil {
			return fail("after_intent", e)
		}
	}
	if ctx.Err() != nil {
		return fail("cancel", ctx.Err())
	}
	r, e := h.provider.Generate(ctx, string(prompt))
	if r.Effect == "response_observed" {
		effect = r.Effect
	}
	if len(r.Raw) > 0 {
		if we := h.write(filepath.Join(dir, "response.json"), r.Raw); we != nil {
			return fail("response_write", we)
		}
	}
	if e != nil {
		return fail("provider", e)
	}
	if r.Effect != "response_observed" || !r.Attempted || r.InputTokens == nil || r.OutputTokens == nil || *r.InputTokens < 0 || *r.InputTokens > 6144 || *r.OutputTokens < 0 || *r.OutputTokens > 2048 {
		return fail("usage", ErrInvalid)
	}
	plan, e := DecodePlan([]byte(r.Text), brief)
	if e != nil {
		return fail("plan", e)
	}
	a := c.b.Acceptance
	env := Envelope{EnvelopeVersion: 1, SourceBrief: brief, SourceBriefCanonical: string(canonical), SourceBriefSHA256: hash(canonical), Plan: plan, Provenance: Provenance{Model: Model, ManifestDigest: ManifestDigest, PromptVersion: "plan-m1-prompt/2", PromptSHA256: a.PromptSHA256, SchemaVersion: "plan-m1-plan/1", SchemaSHA256: a.SchemaSHA256, SourceTreeSHA256: a.SourceTreeSHA256, Slot: slot, InputTokens: *r.InputTokens, OutputTokens: *r.OutputTokens}, Disposition: Disposition{Completion: "proposed", Effect: "response_observed"}}
	result := encode(env)
	if len(result) > 96*1024 {
		return fail("envelope", ErrInvalid)
	}
	if e = h.write(filepath.Join(dir, "result.json"), result); e != nil {
		return fail("result_write", e)
	}
	t := terminal{1, slot, "PASS", effect, hash(result), hash(mb), hash(r.Raw)}
	if e = h.write(filepath.Join(dir, "terminal.json"), encode(t)); e != nil {
		return fail("terminal_write", e)
	}
	return &env, ErrWaitReview
}
