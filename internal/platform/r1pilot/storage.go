package r1pilot

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/sherzot/nexora/internal/inference"
	"github.com/sherzot/nexora/internal/platform/r1ollama"
)

const project = "project_r0_pilot_01"

type model interface {
	Generate(context.Context, string) (r1ollama.Result, error)
}
type dbRecord struct {
	Token      string    `json:"token"`
	Child      string    `json:"child_run"`
	Parent     string    `json:"parent_run"`
	State      string    `json:"state"`
	Outcome    string    `json:"outcome"`
	Effect     string    `json:"effect"`
	Text       string    `json:"text"`
	Material   string    `json:"material"`
	TextDigest string    `json:"text_digest"`
	Claim      string    `json:"claim"`
	Generation string    `json:"generation"`
	Revision   int64     `json:"revision"`
	Deadline   time.Time `json:"deadline"`
	Stop       bool      `json:"stop_requested"`
	Input      *int64    `json:"input_tokens"`
	Output     *int64    `json:"output_tokens"`
}

func (r dbRecord) result(replay bool) inference.Result {
	return inference.Result{Token: r.Token, ChildRun: r.Child, ParentRun: r.Parent, State: r.State, Outcome: r.Outcome, Effect: r.Effect, Text: r.Text, InputTokens: r.Input, OutputTokens: r.Output, Replay: replay}
}

type inventory struct {
	Store      string     `json:"store"`
	Generation string     `json:"generation"`
	Frozen     bool       `json:"frozen"`
	Issued     int        `json:"issued"`
	Claims     int        `json:"claims"`
	Requests   []dbRecord `json:"requests"`
}
type Pilot struct {
	settings   Settings
	j          *journal
	generation string
	mu         sync.Mutex // short DB/custody operations only; never held across inference.
	frozen     bool
	provider   model
	active     map[string]context.CancelFunc
}

func closeConnection(c *pgconn.PgConn) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	_ = c.Close(ctx)
}
func sqlError(err error) error {
	if err == nil {
		return nil
	}
	var p *pgconn.PgError
	if errors.As(err, &p) {
		switch strings.TrimSpace(p.Message) {
		case "DENIED":
			return inference.ErrDenied
		case "CONFLICT":
			return inference.ErrConflict
		case "CAPACITY":
			return inference.ErrCapacity
		case "BUSY":
			return inference.ErrBusy
		case "CONTINUITY":
			return inference.ErrContinuity
		case "UNKNOWN":
			return inference.ErrUnknown
		}
	}
	return inference.ErrUnavailable
}
func bytesArg(s string) []byte { return []byte("\\x" + s) }
func accountArgs(a Account) [][]byte {
	return [][]byte{[]byte(strconv.FormatUint(uint64(a.UID), 10)), []byte(strconv.FormatUint(uint64(a.GID), 10)), []byte(project)}
}
func readJSON(ctx context.Context, c *pgconn.PgConn, sql string, args [][]byte) ([]byte, error) {
	r := c.ExecParams(ctx, sql, args, nil, nil, nil).Read()
	if r.Err != nil {
		return nil, sqlError(r.Err)
	}
	if len(r.Rows) != 1 || len(r.Rows[0]) != 1 || len(r.Rows[0][0]) > 8<<20 {
		return nil, inference.ErrContinuity
	}
	return r.Rows[0][0], nil
}

// tx never retries, including after a lost COMMIT acknowledgement.
func transact(parent context.Context, s Settings, sql string, args [][]byte) ([]byte, error) {
	ctx, cancel := context.WithTimeout(parent, 10*time.Second)
	defer cancel()
	c, err := connect(ctx, s)
	if err != nil {
		return nil, err
	}
	defer closeConnection(c)
	if _, err = c.Exec(ctx, "BEGIN ISOLATION LEVEL READ COMMITTED").ReadAll(); err != nil {
		return nil, inference.ErrUnavailable
	}
	rollback := func() {
		cleanup, stop := context.WithTimeout(context.Background(), time.Second)
		defer stop()
		_, _ = c.Exec(cleanup, "ROLLBACK").ReadAll()
	}
	b, err := readJSON(ctx, c, sql, args)
	if err != nil {
		rollback()
		return nil, err
	}
	if ctx.Err() != nil {
		rollback()
		return nil, ctx.Err()
	}
	if _, err = c.Exec(ctx, "COMMIT").ReadAll(); err != nil {
		return nil, inference.ErrUnknown
	}
	return b, nil
}
func NewPilot(s Settings) (*Pilot, error) {
	if s.admin {
		return nil, ErrSettings
	}
	j, err := openJournal(s.StateRoot)
	if err != nil {
		return nil, err
	}
	p := &Pilot{settings: s, j: j, provider: r1ollama.New(), active: map[string]context.CancelFunc{}}
	fail := func(e error) (*Pilot, error) { _ = j.close(); return nil, e }
	gen, err := entropy(32)
	if err != nil {
		return fail(err)
	}
	p.generation = gen
	if err = p.checkContinuity(context.Background(), Account{s.UID, s.GID}); err != nil {
		if errors.Is(err, inference.ErrUnknown) {
			p.frozen = true
			return p, nil
		}
		return fail(err)
	}
	// Unresolved prepares must not be silently reconstructed or redispatched.
	for _, e := range p.latest() {
		if e.Kind == "prepare" {
			p.frozen = true
		}
	}
	if p.frozen {
		return p, nil
	}
	if err = j.append(journalEntry{Kind: "generation", Generation: gen}); err != nil {
		return fail(err)
	}
	return p, nil
}
func (p *Pilot) Generation() string { return p.generation }
func (p *Pilot) Close() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.frozen = true
	for _, c := range p.active {
		c()
	}
	return p.j.close()
}
func (p *Pilot) latest() map[string]journalEntry {
	outcomes := map[string]journalEntry{}
	pending := map[string]journalEntry{}
	for _, e := range p.j.entries {
		if e.Token == "" {
			continue
		}
		switch e.Kind {
		case "prepare":
			pending[e.Token] = e
		case "outcome":
			outcomes[e.Token] = e
			delete(pending, e.Token)
		case "abort":
			delete(pending, e.Token)
		}
	}
	for token, e := range pending {
		outcomes[token] = e
	}
	return outcomes
}
func (p *Pilot) checkContinuity(ctx context.Context, a Account) error {
	if err := p.j.verify(); err != nil {
		return err
	}
	args := append(accountArgs(a), bytesArg(p.j.store))
	b, err := transact(ctx, p.settings, `SELECT r1_runtime.inventory($1::bigint,$2::bigint,$3,$4::bytea)::text`, args)
	if err != nil {
		return err
	}
	var inv inventory
	if json.Unmarshal(b, &inv) != nil {
		return inference.ErrContinuity
	}
	if inv.Store != "" && inv.Store != p.j.store {
		return inference.ErrContinuity
	}
	latest := p.latest()
	records := map[string]dbRecord{}
	for _, r := range inv.Requests {
		records[r.Token] = r
	}
	for token, e := range latest {
		r, ok := records[token]
		if e.Kind == "abort" {
			continue
		}
		if e.Kind == "prepare" {
			if err := pendingContinuity(e, r, ok); err != nil {
				return err
			}
			p.frozen = true
			continue
		}
		var old dbRecord
		if !ok || json.Unmarshal([]byte(e.Data), &old) != nil || !sameWitness(old, r) {
			return inference.ErrContinuity
		}
	}
	for token := range records {
		if _, ok := latest[token]; !ok {
			return inference.ErrContinuity
		}
	}
	if p.frozen {
		return inference.ErrUnknown
	}
	return nil
}
func (p *Pilot) mutate(ctx context.Context, op, token, sql string, args [][]byte, witness ...string) (dbRecord, error) {
	if p.j.verify() != nil {
		p.frozen = true
		return dbRecord{}, inference.ErrContinuity
	}
	data := ""
	if e, ok := p.latest()[token]; ok && e.Kind == "outcome" {
		data = e.Data
	}
	if len(witness) > 0 {
		data = witness[0]
	}
	if token != "" && data == "" {
		return dbRecord{}, inference.ErrContinuity
	}
	if err := p.j.append(journalEntry{Kind: "prepare", Generation: p.generation, Token: token, Operation: op, Data: data}); err != nil {
		p.frozen = true
		return dbRecord{}, err
	}
	b, err := transact(ctx, p.settings, sql, args)
	if err != nil {
		if errors.Is(err, inference.ErrUnknown) {
			p.frozen = true
			return dbRecord{}, err
		}
		if e := p.j.append(journalEntry{Kind: "abort", Generation: p.generation, Token: token, Operation: op}); e != nil {
			p.frozen = true
			return dbRecord{}, inference.ErrUnknown
		}
		return dbRecord{}, err
	}
	var r dbRecord
	if json.Unmarshal(b, &r) != nil {
		p.frozen = true
		return r, inference.ErrUnknown
	}
	if data != "" {
		var w dbRecord
		if json.Unmarshal([]byte(data), &w) != nil || w.Material == "" || w.Material != r.Material || w.Child != r.Child || w.Parent != r.Parent || w.Token != r.Token {
			p.frozen = true
			return dbRecord{}, inference.ErrUnknown
		}
	}
	if err = p.j.append(journalEntry{Kind: "outcome", Generation: p.generation, Token: token, Operation: op, Data: string(b)}); err != nil {
		p.frozen = true
		return dbRecord{}, inference.ErrUnknown
	}
	return r, nil
}
func (p *Pilot) Handle(ctx context.Context, a Account, r Request) (inference.Result, error) {
	if r.Version != 1 {
		return inference.Result{}, inference.ErrInvalid
	}
	if a.UID != p.settings.UID || a.GID != p.settings.GID {
		return inference.Result{}, inference.ErrDenied
	}
	service, err := inference.New(&boundPort{p: p, account: a})
	if err != nil {
		return inference.Result{}, err
	}
	return service.Perform(ctx, inference.Operation(r.Operation), inference.Intent{ParentRun: r.ParentRun, ExecutionConfig: r.ExecutionConfig, FixtureID: r.FixtureID, Prompt: r.Prompt}, r.Token)
}

type boundPort struct {
	p       *Pilot
	account Account
}

func (b *boundPort) record(ctx context.Context, token string) (dbRecord, error) {
	args := append(accountArgs(b.account), bytesArg(token))
	raw, err := transact(ctx, b.p.settings, `SELECT r1_runtime.lookup($1::bigint,$2::bigint,$3,$4::bytea)::text`, args)
	var r dbRecord
	if err != nil {
		return r, err
	}
	if json.Unmarshal(raw, &r) != nil {
		return r, inference.ErrContinuity
	}
	return r, nil
}
func (b *boundPort) Issue(ctx context.Context, i inference.Intent) (inference.Result, error) {
	p := b.p
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.frozen {
		return inference.Result{}, inference.ErrUnknown
	}
	if err := p.checkContinuity(ctx, b.account); err != nil {
		return inference.Result{}, err
	}
	token, err := entropy(32)
	if err != nil {
		return inference.Result{}, err
	}
	child, err := entropy(16)
	if err != nil {
		return inference.Result{}, err
	}
	args := append(accountArgs(b.account), bytesArg(strings.TrimPrefix(i.ParentRun, "run_")), []byte(i.ExecutionConfig), []byte(i.FixtureID), []byte(i.Prompt), bytesArg(token), bytesArg(child), bytesArg(p.j.store), bytesArg(p.generation))
	previewArgs := append(accountArgs(b.account), bytesArg(strings.TrimPrefix(i.ParentRun, "run_")), []byte(i.ExecutionConfig), []byte(i.FixtureID), []byte(i.Prompt), bytesArg(p.generation))
	previewRaw, e := transact(ctx, p.settings, `SELECT r1_runtime.preview($1::bigint,$2::bigint,$3,$4::bytea,$5,$6,$7,$8::bytea)::text`, previewArgs)
	if e != nil {
		return inference.Result{}, e
	}
	var preview dbRecord
	if json.Unmarshal(previewRaw, &preview) != nil || preview.Material == "" {
		return inference.Result{}, inference.ErrContinuity
	}
	preview.Token = token
	preview.Child = "run_" + child
	preview.Parent = i.ParentRun
	prepared, e := json.Marshal(preview)
	if e != nil {
		return inference.Result{}, inference.ErrInvalid
	}
	r, err := p.mutate(ctx, "issue", token, `SELECT r1_runtime.issue($1::bigint,$2::bigint,$3,$4::bytea,$5,$6,$7,$8::bytea,$9::bytea,$10::bytea,$11::bytea)::text`, args, string(prepared))
	if err != nil {
		return inference.Result{}, err
	}
	return r.result(false), nil
}
func (b *boundPort) Lookup(ctx context.Context, token string) (inference.Result, error) {
	p := b.p
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.j.verify() != nil {
		return inference.Result{}, inference.ErrContinuity
	}
	r, err := b.record(ctx, token)
	return r.result(true), err
}
func (b *boundPort) Cancel(ctx context.Context, token string) (inference.Result, error) {
	p := b.p
	p.mu.Lock()
	defer p.mu.Unlock()
	args := append(accountArgs(b.account), bytesArg(token), []byte("operator"))
	r, err := p.mutate(ctx, "cancel", token, `SELECT r1_runtime.request_stop($1::bigint,$2::bigint,$3,$4::bytea,$5)::text`, args)
	if err == nil {
		if c := p.active[token]; c != nil {
			c()
		}
	}
	return r.result(false), err
}
func (b *boundPort) Execute(ctx context.Context, i inference.Intent, token string) (inference.Result, error) {
	p := b.p
	p.mu.Lock()
	if p.frozen {
		p.mu.Unlock()
		return inference.Result{}, inference.ErrUnknown
	}
	if err := p.checkContinuity(ctx, b.account); err != nil {
		p.mu.Unlock()
		return inference.Result{}, err
	}
	args := append(accountArgs(b.account), bytesArg(token), bytesArg(strings.TrimPrefix(i.ParentRun, "run_")), []byte(i.ExecutionConfig), []byte(i.FixtureID), []byte(i.Prompt))
	raw, err := transact(ctx, p.settings, `SELECT r1_runtime.check_material($1::bigint,$2::bigint,$3,$4::bytea,$5::bytea,$6,$7,$8)::text`, args)
	var prior dbRecord
	if err != nil || json.Unmarshal(raw, &prior) != nil {
		p.mu.Unlock()
		if err == nil {
			err = inference.ErrContinuity
		}
		return inference.Result{}, err
	}
	if prior.State != "Created" {
		p.mu.Unlock()
		return prior.result(true), nil
	}
	stateArgs := append(accountArgs(b.account), bytesArg(token), bytesArg(p.j.store), bytesArg(p.generation))
	_, err = p.mutate(ctx, "admit", token, `SELECT r1_runtime.admit($1::bigint,$2::bigint,$3,$4::bytea,$5::bytea,$6::bytea)::text`, stateArgs)
	if err != nil {
		p.mu.Unlock()
		return inference.Result{}, err
	}
	claimed, err := p.mutate(ctx, "claim", token, `SELECT r1_runtime.claim($1::bigint,$2::bigint,$3,$4::bytea,$5::bytea,$6::bytea)::text`, stateArgs)
	if err != nil {
		p.mu.Unlock()
		return inference.Result{}, err
	}
	if claimed.State != "Running" || !validToken(claimed.Claim) || claimed.Deadline.IsZero() {
		p.frozen = true
		p.mu.Unlock()
		return inference.Result{}, inference.ErrUnknown
	}
	callCtx, cancel := context.WithDeadline(ctx, claimed.Deadline)
	p.active[token] = cancel
	p.mu.Unlock()
	stopped := make(chan struct{})
	pollDone := make(chan struct{})
	go func() {
		defer close(pollDone)
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-stopped:
				return
			case <-callCtx.Done():
				return
			case <-ticker.C:
				poll, c := context.WithTimeout(callCtx, 2*time.Second)
				args := append(accountArgs(b.account), bytesArg(token), bytesArg(p.generation))
				raw, e := transact(poll, p.settings, `SELECT r1_runtime.control($1::bigint,$2::bigint,$3,$4::bytea,$5::bytea)::text`, args)
				var r dbRecord
				if e == nil && json.Unmarshal(raw, &r) != nil {
					e = inference.ErrContinuity
				}
				c()
				if e != nil || r.Stop {
					// Persist the stop observation under the existing cancel right.
					// If current policy also denies that write, keep the dispatch
					// uncertainty and freeze; do not invent acknowledged stop data.
					stopCtx, stopCancel := context.WithTimeout(context.Background(), 2*time.Second)
					p.mu.Lock()
					stopArgs := append(accountArgs(b.account), bytesArg(token), []byte("revocation"))
					_, stopErr := p.mutate(stopCtx, "stop_observed", token, `SELECT r1_runtime.request_stop($1::bigint,$2::bigint,$3,$4::bytea,$5)::text`, stopArgs)
					if stopErr != nil {
						p.frozen = true
					}
					p.mu.Unlock()
					stopCancel()
					cancel()
					return
				}
			}
		}
	}()
	result, modelErr := p.provider.Generate(callCtx, i.Prompt)
	cause := callCtx.Err()
	cancel()
	close(stopped)
	<-pollDone
	// A bounded completion duty never sends new work and does not renew inference.
	finishCtx, finishCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer finishCancel()
	p.mu.Lock()
	defer p.mu.Unlock()
	delete(p.active, token)
	if cause != nil {
		stopCause := "shutdown"
		if errors.Is(cause, context.DeadlineExceeded) {
			stopCause = "deadline"
		}
		// A prior explicit cancel/revocation retains its original cause in SQL.
		stopArgs := append(accountArgs(b.account), bytesArg(token), []byte(stopCause))
		if _, stopErr := p.mutate(finishCtx, "stop_requested", token, `SELECT r1_runtime.request_stop($1::bigint,$2::bigint,$3,$4::bytea,$5)::text`, stopArgs); stopErr != nil {
			p.frozen = true
		}
	}
	outcome := "Succeeded"
	effect := result.Effect
	text := result.Text
	if effect == "" {
		effect = "not_sent"
	}
	if modelErr != nil {
		outcome = "Failed"
		text = ""
		if result.Attempted && effect != "response_observed" {
			outcome = "Indeterminate"
		}
	}
	if errors.Is(cause, context.DeadlineExceeded) {
		outcome = "TimedOut"
		text = ""
	} else if cause != nil {
		outcome = "Cancelled"
		text = ""
	}
	// Invalid observed counts are not valid usage. Preserve the failed protocol
	// outcome and represent untrusted usage as unknown, never zero or success.
	if ((result.InputTokens != nil && *result.InputTokens < 0) || (result.OutputTokens != nil && *result.OutputTokens < 0)) && outcome == "Succeeded" {
		outcome = "Failed"
		text = ""
	}
	result.InputTokens, result.OutputTokens = validUsage(result.InputTokens, result.OutputTokens)
	count := func(v *int64) []byte {
		if v == nil {
			return nil
		}
		return []byte(strconv.FormatInt(*v, 10))
	}
	finishArgs := append(accountArgs(b.account), bytesArg(token), bytesArg(claimed.Claim), []byte(outcome), []byte(effect), []byte(text), count(result.InputTokens), count(result.OutputTokens), bytesArg(p.j.store))
	r, err := p.mutate(finishCtx, "finish", token, `SELECT r1_runtime.finish($1::bigint,$2::bigint,$3,$4::bytea,$5::bytea,$6,$7,$8,$9::bigint,$10::bigint,$11::bytea)::text`, finishArgs)
	if err != nil {
		return inference.Result{}, p.finishRecordingFailure(err)
	}
	// READ is checked again before output; execute/finish duty never discloses.
	visible, err := b.record(finishCtx, token)
	if err != nil {
		return inference.Result{}, err
	}
	if visible.Child != r.Child {
		return inference.Result{}, inference.ErrContinuity
	}
	return visible.result(false), nil
}

func sameWitness(a, b dbRecord) bool {
	sameCount := func(x, y *int64) bool {
		if x == nil || y == nil {
			return x == nil && y == nil
		}
		return *x == *y
	}
	return a.Token == b.Token && a.Child == b.Child && a.Parent == b.Parent && a.Material == b.Material && a.Material != "" && a.State == b.State && a.Revision == b.Revision && a.Claim == b.Claim && a.Outcome == b.Outcome && a.Effect == b.Effect && a.TextDigest == b.TextDigest && a.Deadline.Equal(b.Deadline) && a.Stop == b.Stop && sameCount(a.Input, b.Input) && sameCount(a.Output, b.Output)
}

// A pending write permits an ahead database, never loss of an acknowledged
// predecessor. Issue previews have revision zero because no request existed yet.
func pendingContinuity(e journalEntry, current dbRecord, exists bool) error {
	var prior dbRecord
	if json.Unmarshal([]byte(e.Data), &prior) != nil || prior.Material == "" || prior.Token != e.Token || prior.Revision < 0 {
		return inference.ErrContinuity
	}
	if prior.Revision == 0 && e.Operation != "issue" {
		return inference.ErrContinuity
	}
	if !exists {
		if prior.Revision == 0 {
			return nil
		}
		return inference.ErrContinuity
	}
	if current.Token != prior.Token || current.Child != prior.Child || current.Parent != prior.Parent || current.Material != prior.Material || current.Revision < prior.Revision {
		return inference.ErrContinuity
	}
	if current.Revision == prior.Revision && !sameWitness(prior, current) {
		return inference.ErrContinuity
	}
	return nil
}

// A claimed effect without its mandatory final record cannot be represented as
// a safe ordinary failure. Freeze the writer even when SQL definitively aborted.
func (p *Pilot) finishRecordingFailure(_ error) error {
	p.frozen = true
	return inference.ErrUnknown
}
func validUsage(input, output *int64) (*int64, *int64) {
	if (input != nil && *input < 0) || (output != nil && *output < 0) {
		return nil, nil
	}
	return input, output
}
