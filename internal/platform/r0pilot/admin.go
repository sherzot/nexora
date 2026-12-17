package r0pilot

import (
	"context"
	"encoding/json"
	"github.com/sherzot/nexora/internal/admission"
	"github.com/sherzot/nexora/internal/r0security"
	"path/filepath"
	"strconv"
	"time"
)

func OpenAdmin(parent context.Context, s Settings, generation string) (string, error) {
	if !s.admin || !validToken(generation) {
		return "", ErrInput
	}
	account, e := localAdminAccount(s)
	if e != nil {
		return "", e
	}
	ctx, cancel := context.WithTimeout(parent, 10*time.Second)
	defer cancel()
	c, e := connect(ctx, s)
	if e != nil {
		return "", e
	}
	defer closeConnection(c)
	if _, e = c.Exec(ctx, "BEGIN").ReadAll(); e != nil {
		return "", e
	}
	defer rollback(c)
	args := append(sqlAccount(account), []byte("project_r0_pilot_01"))
	rows, e := query(ctx, c, `SELECT r0_runtime.admin_context($1::bigint,$2::bigint,$3)::text`, args...)
	if e != nil || len(rows) != 1 || len(rows[0]) != 1 {
		return "", admission.ErrDenied
	}
	f, e := sourceFacts(rows[0][0], account, false)
	if e != nil {
		return "", e
	}
	if r0security.Check(account, f.Binding, f.Policy, r0security.Admin) != nil || f.Scope.Check(f.Binding.Snapshot().Operator, f.Binding.Snapshot().Workload, "project_r0_pilot_01") != nil {
		return "", admission.ErrDenied
	}
	var current struct {
		DecisionRevision uint64 `json:"decision_revision"`
	}
	if json.Unmarshal(rows[0][0], &current) != nil || current.DecisionRevision >= 1<<63-1 {
		return "", admission.ErrDenied
	}
	id, e := storeID(s.StateRoot)
	if e != nil || id == "" && !s.test {
		return "", admission.ErrContinuity
	}
	if id != "" {
		if _, e = query(ctx, c, `SELECT r0_runtime.bind_store($1::bigint,$2::bigint,$3,$4)`, append(args, []byte(id))...); e != nil {
			return "", admission.ErrContinuity
		}
	}
	decision, e := entropy(16)
	if e != nil {
		return "", e
	}
	decision = "decision/" + decision
	body, e := json.Marshal(struct {
		Decision, Generation, Store string
		Revision, PolicyRevision    uint64
		UID, GID                    uint32
	}{decision, generation, id, current.DecisionRevision + 1, f.Policy.Snapshot().Revision, account.UID, account.GID})
	if e != nil {
		return "", e
	}
	// Durable attributable decision BEFORE its one-time DB consumption; files and
	// historical records survive failures. No automatic reopening or retry.
	if e = exclusive(filepath.Join(s.StateRoot, "decision-"+generation), body); e != nil {
		return "", admission.ErrContinuity
	}
	args = append(args, []byte(strconv.FormatUint(f.Policy.Snapshot().Revision, 10)), []byte(decision), []byte(generation), []byte(strconv.FormatUint(current.DecisionRevision+1, 10)))
	if _, e = query(ctx, c, `SELECT r0_runtime.open_gate($1::bigint,$2::bigint,$3,$4::bigint,$5,$6,$7::bigint)`, args...); e != nil {
		return "", admission.ErrDenied
	}
	if _, e = c.Exec(ctx, "COMMIT").ReadAll(); e != nil {
		return "", admission.ErrUnknown
	}
	return decision, nil
}
