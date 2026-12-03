# C36 — synthetic session-opening gate model

Implementation baseline: main `bbc36f382f1e59c63c880d10cefa3c40ac07135d`.
Owner approval covers only this document, `session_gate.go` and its tests in
`internal/platform/r0conformance`. No operational admission adapter is supplied.

## Ownership and inputs

The private model owns only its in-memory diagnostic gate state and ordering.
It owns no identity, permission, custody decision, database or witness history.
All inputs in tests are synthetic assertions, not authenticated owner evidence.
Constructing `gateFacts` with allowed values is not proof of actual permission.
Neither the view nor its successful completion is a bearer permit.

The immutable scope comprises operator, workload, organization, project,
nonzero generation and nonzero policy revision. Opening requires an explicit
decision bound to every field, with a monotonically increasing nonzero decision
revision within that generation. Once an attempt starts, its decision revision
is consumed even if verification fails. Reopening requires a NEW explicit
decision and fresh verification. No automatic retry or re-enable exists.

The real identity adapter and `localidentity.Observation` remain observations,
not opening authority. Current authority must be revalidated at each actual
acceptance boundary. A prior open view cannot justify a subsequent Run.

## State and failure contract

| Event | Result |
| --- | --- |
| Construct model | Closed / no decision |
| Valid explicit decision | Checking, still not open |
| Exact current scope; permission, continuity and custody all allowed | Open / verified synthetic checks |
| Missing, stale or cross-scope decision | Closed |
| Scope or policy revision mismatch at completion | Closed |
| Unknown, denied or malformed permission/custody verdict | Closed |
| Unknown, denied or malformed continuity verdict | ContinuityBlocked |
| Revocation or scope change invalidation | Closed |
| Connection loss, unknown outcome or unrecognized invalidation | Frozen |
| Counter exhaustion | Permanently frozen in this model instance |

A mutex serializes begin, completion and invalidation. Every new begin or
invalidation supersedes earlier verification tickets. An old or duplicate
completion returns an error without changing the newer state. If revocation
races completion, it either prevents completion or closes its result; after
both finish the gate is closed. There is no background watcher: revocation is
an explicit synthetic event. This is not a real-time revocation guarantee.

Changing scope/policy requires a new binding; an old decision cannot satisfy
it. A new process model starts closed and must be supplied a NEW generation.
The model does not generate or persist generations or prevent an external
caller from incorrectly reusing one. Authentic fresh-generation establishment
and durable decision replay protection remain future adapter prerequisites.

## Exclusions and future integration prerequisites

Existing `Session.open`, `EnableConformance`, SQL routines, CLI commands,
identity/peer adapters and C33/C34/C35 fixtures remain unchanged. The model has
no callers in the admission path and performs no I/O, token issuance, model,
Tool, Workflow, persistence, network or witness mutation. It adds no dependency.

Actual integration still requires a separately reviewed authenticated admin
boundary, current owner policy and source consistency, durable attributable
decision/evidence semantics, restart generation/replay protection and an
explicit D6 custody disposition. The custody flag here does NOT enact the
owner-local-custody exception. No real Approval satisfaction is implemented;
conversation approval is not ADR-010 domain Approval.

D02 stays NOT ACCEPTED; normative obligations REVIEW ONLY; O1–O5 and
GO-2026-5932 remain OPEN. Historical restrictions remain unresolved. Proposed
ADR-015 is not accepted or changed. Operational admission, dispatch and
execution remain outside this batch. There is no provisioning, migration,
restore, recovery promotion, deployment or merge permission in this model.

## Verification

Use the existing approved offline Go toolchain and dependencies. Unset all live
settings before default tests; do not start technical databases or rerun the
retained one-shot C34/C35 fixtures.

```sh
go test -race -count=1 -run '^TestGate' ./internal/platform/r0conformance
go test -race -count=1 ./internal/platform/r0conformance
go test -count=1 ./...
go vet ./...
go build ./...
git diff --check
```

Tests cover scope fields individually, explicit decisions, unavailable/invalid
facts, consumed revisions, stale and duplicate completion, revocation ordering,
reopening with fresh checks, generation changes and counter exhaustion.
Their PASS demonstrates model behavior only, not a functioning owner-admin
service, authentic evidence, durable revocation or operational readiness.
