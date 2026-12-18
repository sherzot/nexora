package r0pilot

import (
	"context"
	"encoding/hex"
	"errors"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/sherzot/nexora/internal/admission"
	"github.com/sherzot/nexora/internal/r0security"
	runtime "github.com/sherzot/nexora/internal/runtime"
	"strconv"
	"sync"
	"time"
)

type Pilot struct {
	settings   Settings
	j          *journal
	generation string
	mu         sync.Mutex
	frozen     bool
}

func NewPilot(s Settings) (*Pilot, error) {
	if s.admin {
		return nil, ErrSettings
	}
	if _, e := tlsConfig(s); e != nil {
		return nil, e
	}
	j, e := openJournal(s.StateRoot)
	if e != nil {
		return nil, e
	}
	if j.store == "" && !s.test {
		j.close()
		return nil, admission.ErrContinuity
	}
	g, e := entropy(32)
	if e != nil {
		j.close()
		return nil, e
	}
	if e = j.append(journalEntry{Kind: "generation", Generation: g}); e != nil {
		j.close()
		return nil, e
	}
	return &Pilot{settings: s, j: j, generation: g}, nil
}
func (p *Pilot) Generation() string { return p.generation }
func (p *Pilot) Close() error       { p.mu.Lock(); defer p.mu.Unlock(); p.frozen = true; return p.j.close() }

type boundPort struct {
	p       *Pilot
	account r0security.Account
}

func (p *Pilot) Handle(ctx context.Context, account r0security.Account, r Request) (admission.Result, error) {
	if account.UID != p.settings.UID || account.GID != p.settings.GID {
		return admission.Result{}, admission.ErrDenied
	}
	op, e := operation(r.Operation)
	if e != nil {
		return admission.Result{}, e
	}
	service, e := admission.New(&boundPort{p, account})
	if e != nil {
		return admission.Result{}, e
	}
	return service.Execute(ctx, op, r.Intent, r.Token)
}
func query(ctx context.Context, c *pgconn.PgConn, sql string, args ...[]byte) ([][][]byte, error) {
	r := c.ExecParams(ctx, sql, args, nil, nil, nil).Read()
	if r.Err != nil {
		return nil, r.Err
	}
	return r.Rows, nil
}
func closeConnection(c *pgconn.PgConn) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	c.Close(ctx)
}
func rollback(c *pgconn.PgConn) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	c.Exec(ctx, "ROLLBACK").ReadAll()
}
func sqlAccount(a r0security.Account) [][]byte {
	return [][]byte{[]byte(strconv.FormatUint(uint64(a.UID), 10)), []byte(strconv.FormatUint(uint64(a.GID), 10))}
}
func bytearg(b []byte) []byte { return []byte("\\x" + hex.EncodeToString(b)) }
func contextFacts(ctx context.Context, c *pgconn.PgConn, a r0security.Account, i admission.Intent, full bool, custody bool) (admission.Sources, error) {
	args := append(sqlAccount(a), []byte(i.Project), []byte(i.Instance), []byte(i.Task), []byte(strconv.FormatBool(full)))
	rows, e := query(ctx, c, "SELECT r0_runtime.context($1::bigint,$2::bigint,$3,$4,$5,$6::boolean)::text", args...)
	if e != nil || len(rows) != 1 || len(rows[0]) != 1 {
		return admission.Sources{}, admission.ErrDenied
	}
	return sourceFacts(rows[0][0], a, custody)
}

type stored struct{ disposition, run, event, projection, evidence, prepare, issuePrepare, issueGeneration string }

func lookup(ctx context.Context, c *pgconn.PgConn, a r0security.Account, project, token string, material []byte) (stored, error) {
	tok, e := hex.DecodeString(token)
	if e != nil {
		return stored{}, ErrInput
	}
	args := append(sqlAccount(a), []byte(project), bytearg(tok), bytearg(material))
	rows, e := query(ctx, c, `SELECT disposition,encode(run_id,'hex'),encode(event_id,'hex'),encode(projection,'hex'),encode(evidence,'hex'),encode(prepare,'hex'),encode(issue_prepare,'hex'),issue_generation FROM r0_runtime.lookup($1::bigint,$2::bigint,$3,$4::bytea,$5::bytea)`, args...)
	if e != nil {
		return stored{}, errors.Join(admission.ErrUnavailable, e)
	}
	if len(rows) != 1 || len(rows[0]) != 8 {
		return stored{}, admission.ErrContinuity
	}
	r := rows[0]
	return stored{string(r[0]), string(r[1]), string(r[2]), string(r[3]), string(r[4]), string(r[5]), string(r[6]), string(r[7])}, nil
}
func (s stored) result(token string, replay bool) (admission.Result, error) {
	r := admission.Result{Disposition: s.disposition, Token: token, EvidenceRef: s.event, Replay: replay}
	if s.disposition == "Accepted" {
		id, e := runtime.ParseRunID("run_" + s.run)
		if e != nil {
			return r, admission.ErrContinuity
		}
		b, e := hex.DecodeString(s.projection)
		if e != nil {
			return r, admission.ErrContinuity
		}
		projection, e := decodeProjection(b)
		if e != nil {
			return r, e
		}
		r.Record, e = runtime.NewCreationRecord(id, token, projection)
		if e != nil {
			return r, e
		}
	} else if s.disposition != "Issued" && s.disposition != "Rejected" {
		return r, admission.ErrContinuity
	}
	return r, nil
}
func matches(v journalEntry, s stored) bool {
	if v.Disposition == "Issued" {
		return s.disposition == "Issued" && s.issuePrepare == v.Prepare && s.issueGeneration == v.Generation
	}
	return v.Disposition == s.disposition && v.Prepare == s.prepare && v.Run == s.run && v.Event == s.event && v.Projection == s.projection && v.Evidence == s.evidence
}

// Every retained local outcome must agree with the authorized database view.
// Missing history is a continuity failure, never permission to recreate it.
func (p *Pilot) continuity(ctx context.Context, c *pgconn.PgConn, a r0security.Account, project, reconciling string) error {
	if e := p.j.verify(); e != nil {
		return e
	}
	latest := map[string]journalEntry{}
	for _, v := range p.j.entries {
		if v.Token != "" {
			if current, ok := p.j.latest(v.Token); ok {
				latest[v.Token] = current
			}
		}
	}
	for token, v := range latest {
		if v.Kind == "abort" {
			continue
		}
		if v.Kind == "prepare" && token != reconciling {
			return admission.ErrUnknown
		}
		material, e := hex.DecodeString(v.Intent)
		if e != nil {
			return admission.ErrContinuity
		}
		s, e := lookup(ctx, c, a, project, token, material)
		if e != nil {
			return admission.ErrContinuity
		}
		if v.Kind == "outcome" && !matches(v, s) {
			return admission.ErrContinuity
		}
	}
	if p.j.store != "" {
		rows, e := query(ctx, c, `SELECT r0_runtime.retained_count($1::bigint,$2::bigint,$3)::text`, append(sqlAccount(a), []byte(project))...)
		if e != nil || len(rows) != 1 || len(rows[0]) != 1 {
			return admission.ErrContinuity
		}
		n, e := strconv.Atoi(string(rows[0][0]))
		if e != nil || n != len(latest) {
			return admission.ErrContinuity
		}
	}
	return nil
}
func (b *boundPort) Execute(parent context.Context, op admission.Operation, i admission.Intent, token string, check func(admission.Sources) (admission.Checked, error)) (result admission.Result, err error) {
	p := b.p
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.frozen && op != admission.Lookup {
		return result, admission.ErrUnknown
	}
	if e := p.j.verify(); e != nil {
		return result, e
	}
	ctx, cancel := context.WithTimeout(parent, 10*time.Second)
	defer cancel()
	c, e := connect(ctx, p.settings)
	if e != nil {
		return result, e
	}
	defer closeConnection(c)
	if _, e = c.Exec(ctx, "BEGIN").ReadAll(); e != nil {
		return result, admission.ErrUnavailable
	}
	defer rollback(c)
	material, e := canonicalIntent(i)
	if e != nil {
		return result, e
	}
	facts, e := contextFacts(ctx, c, b.account, i, false, false)
	if e != nil {
		return result, e
	}
	if _, e = admission.CheckSources(admission.Lookup, i, facts); e != nil {
		return result, e
	}
	if p.j.store != "" {
		rows, checkErr := query(ctx, c, `SELECT r0_runtime.check_store($1)::text`, []byte(p.j.store))
		if checkErr != nil || len(rows) != 1 || len(rows[0]) != 1 || string(rows[0][0]) != "true" {
			return result, admission.ErrContinuity
		}
	}
	if e = p.continuity(ctx, c, b.account, i.Project, token); e != nil {
		return result, e
	}
	if op != admission.Issue {
		previous, ok := p.j.latest(token)
		if !ok {
			return result, admission.ErrContinuity
		}
		if previous.Intent != hex.EncodeToString(material) {
			return result, admission.ErrConflict
		}
		state, e := lookup(ctx, c, b.account, i.Project, token, material)
		if e != nil {
			return result, e
		}
		if previous.Kind == "prepare" {
			// Reconcile only that existing identical prepare; never synthesize one.
			valid := previous.Disposition == "Issued" && state.disposition == "Issued" && state.issuePrepare == previous.Prepare || previous.Disposition == "Accepted" && state.prepare == previous.Prepare && state.event == previous.Event && (state.disposition == "Accepted" && state.run == previous.Run && state.projection == previous.Projection || state.disposition == "Rejected" && state.run == "")
			if op != admission.Lookup || !valid {
				return result, admission.ErrUnknown
			}
			previous.Kind = "outcome"
			previous.Disposition = state.disposition
			previous.Run = state.run
			previous.Event = state.event
			previous.Projection = state.projection
			previous.Evidence = state.evidence
			if e = p.j.append(previous); e != nil {
				return result, e
			}
		} else if previous.Kind != "outcome" || !matches(previous, state) {
			return result, admission.ErrContinuity
		}
		if op == admission.Lookup || state.disposition != "Issued" {
			return state.result(token, true)
		}
	}
	facts, e = contextFacts(ctx, c, b.account, i, true, true)
	if e != nil {
		return result, e
	}
	if facts.GenerationRef != p.generation {
		return result, admission.ErrDenied
	}
	checked, e := check(facts)
	if e != nil {
		return result, e
	}
	projection, e := encodeProjection(checked.Projection())
	if e != nil {
		return result, e
	}
	prep, e := entropy(32)
	if e != nil {
		return result, e
	}
	if op == admission.Issue {
		token, e = entropy(32)
		if e != nil {
			return result, e
		}
	}
	frame := journalEntry{Kind: "prepare", Generation: p.generation, Token: token, Intent: hex.EncodeToString(material), Prepare: prep, Projection: hex.EncodeToString(projection), Disposition: "Issued"}
	var runID, event string
	if op == admission.Create {
		frame.Disposition = "Accepted"
		runID, e = entropy(16)
		if e != nil {
			return result, e
		}
		event, e = entropy(32)
		if e != nil {
			return result, e
		}
		frame.Run = runID
		frame.Event = event
	}
	if e = p.j.append(frame); e != nil {
		return result, e
	}
	tok, _ := hex.DecodeString(token)
	pr, _ := hex.DecodeString(prep)
	args := append(sqlAccount(b.account), []byte(i.Project), []byte(i.Instance), []byte(i.Task), bytearg(tok), bytearg(material))
	if op == admission.Issue {
		_, e = query(ctx, c, `SELECT r0_runtime.issue($1::bigint,$2::bigint,$3,$4,$5,$6::bytea,$7::bytea,$8::bytea)`, append(args, bytearg(pr))...)
	} else {
		run, _ := hex.DecodeString(runID)
		ev, _ := hex.DecodeString(event)
		rows, qerr := query(ctx, c, `SELECT disposition,encode(evidence,'hex') FROM r0_runtime.finish($1::bigint,$2::bigint,$3,$4,$5,$6::bytea,$7::bytea,$8::bytea,$9::bytea,$10::bytea,$11::bytea)`, append(args, bytearg(run), bytearg(ev), bytearg(projection), bytearg(pr))...)
		e = qerr
		if e == nil {
			if len(rows) != 1 || len(rows[0]) != 2 {
				e = admission.ErrContinuity
			} else {
				frame.Disposition = string(rows[0][0])
				frame.Evidence = string(rows[0][1])
				if frame.Disposition == "Rejected" {
					frame.Run = ""
					frame.Projection = ""
				}
			}
		}
	}
	if e != nil {
		// Server-side statement failure before COMMIT establishes an aborted attempt.
		// Transport loss does not: preserve pending prepare and require reconciliation.
		var pgerr *pgconn.PgError
		if errors.As(e, &pgerr) {
			rollback(c)
			frame.Kind = "abort"
			if ae := p.j.append(frame); ae != nil {
				return result, ae
			}
			return result, errors.Join(admission.ErrDenied, e)
		}
		p.frozen = true
		return result, admission.ErrUnknown
	}
	if _, e = c.Exec(ctx, "COMMIT").ReadAll(); e != nil {
		p.frozen = true
		return result, admission.ErrUnknown
	}
	frame.Kind = "outcome"
	if e = p.j.append(frame); e != nil {
		p.frozen = true
		return result, e
	}
	result = admission.Result{Disposition: "Issued", Token: token, EvidenceRef: prep}
	if op == admission.Create {
		return (stored{disposition: frame.Disposition, run: frame.Run, event: event, projection: frame.Projection, evidence: frame.Evidence, prepare: prep}).result(token, false)
	}
	return result, nil
}
