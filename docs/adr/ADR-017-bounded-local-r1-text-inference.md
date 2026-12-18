# ADR-017 — Bounded local R1 text inference

- Status: **ACCEPTED — R1-M1 EXACT LOCAL SYNTHETIC TEXT SCOPE**.
- Date: 2026-12-18 (Asia/Tokyo).
- Baseline: `b73ec6e1d3c27337fca0b770353ebfceffa62e50`.
- Owner direction: R1-M1 batch approved; prepare the protocol, ADR draft, exact file allowlist and SQL draft first. The owner also permits code, DB, Git and Docker work and necessary new dependencies/resources. This is retained action permission, not acceptance of this newly authored normative protocol, a runtime Approval, or a vulnerability waiver.

## Explicit owner acceptance — 2026-12-18

The owner stated: “ADR-017 va aniq R1-M1 protokolini, jumladan dispatch va R1 custody chegaralarini tasdiqlayman. Fayl allowlisti doirasida implementatsiyani boshla, kerakli testlarni bajar va qualification o‘tgach bitta real demonstratsiyani yakunla.” The reviewed draft SHA-256 was `0c2e77ef30dd77034baa9c2b8837b8490f5d8f4d2bc4a5c4a272b166240b0520`. This accepts the exact proposed dispatch/custody boundaries and authorizes bounded implementation, tests and one conditional demonstration. Historical proposed wording below is retained. Activation remains conditional on actual qualification and verification.

## Context

VERIFIED: ADR-016 admits only Created-only R0, explicitly excluding model execution and extending its custody exception. The finalized external C38 handoff retains the second boundary FAIL, separate continuation PASS, and owner-accepted uncertainty for network `db1d3857aee8`; no network replacement is proven. `internal/platform/ollama/client.go` is a developer-only diagnostic adapter, not an admission boundary. Its pinned model failed a historical code-analysis quality fixture (see `cmd/model-probe/README.md`). ADR-003 requires owned lifecycle, present authority and honest effect/usage evidence.

## Problem

A local model invocation needs an owned durable dispatch boundary rather than promotion of a Created record, developer CLI or in-memory mutex into authority. Neither HTTP cancellation nor a lost response proves inference stopped. At-most-once initiation requires accepting lost work after an ambiguous send; no provider deduplication is established.

## Decision drivers

Current action/scope enforcement; one accountable inference; immutable attribution; no blind retry; bounded local resources and data; no general coding-agent claims; preservation of C38 and explicit architecture acceptance.

## Considered options

| Option | Assessment |
| --- | --- |
| Invoke the developer probe from the R0 CLI | Rejected: no distinct execution policy, durable dispatch claim or usage custody |
| Mutate the historical R0 creation record into an executing record | Rejected: rewrites Created-only attribution/meaning |
| R1 child Run with separate current authority and durable one-shot dispatch | Proposed: one process, same qualified DB container, explicit effect gap |
| Queue/Temporal/multiple workers | Deferred: no demonstrated need in this single local attempt batch |

## Decision

PROPOSED: permit only the exact R1-M1 protocol in the [execution contract](../implementation/R1-M1-execution-contract.md). A newly created Runtime-owned child Run references an immutable R0 parent and pins a separately admitted execution configuration. Parent identity/configuration never grants execution rights. The child follows Created → Queued → Running → Finished; the final outcome is Succeeded, Failed, Cancelled, TimedOut or Indeterminate, separate from effect state. The R0 record and its configuration remain unchanged.

If explicitly accepted, this decision narrows the blanket operational prohibition of ADR-013, ADR-014's unselected R1 boundary, ADR-016's R0-only scope and the delivery policy ONLY for this synthetic, local, one-inference class. It does not alter their meaning for other work, extend the R0 custody exception implicitly, accept ADR-015, or close general O1–O5/D02/security gates. Its proposed new owner-local R1 custody disposition must be explicitly accepted; a policy requiring independent custody or domain Approval denies this batch.

## Detailed design

The contract defines strict wire operations, source ownership, canonical bytes, policy locks, irrevocable dispatch claim, crash/restart behavior, cancellation races, quotas, data retention, SQL entry-point requirements and acceptance scenarios. The [SQL draft](../implementation/R1-M1-schema.draft.sql) is a deliberately blocked, unapplied schema design; it has no usable entry-point grants and is not a completed adapter.

A private R1 adapter coordinates separate security, definition, scope/assignment and Runtime owners. Domain contracts contain typed projections, never SQL/pgx/HTTP objects. R1 does not import `modelprobe` as its domain contract or promote `r0conformance`. Adapter code may reuse inspected protocol-neutral helpers only with narrow architecture edges. The existing diagnostic adapter remains diagnostic; a dedicated R1 Ollama adapter reports send uncertainty and observed usage that its existing success-only contract cannot preserve.

## Alternatives analysis

The child Run adds a small explicit aggregate but preserves historical attribution and ADR-003 lifecycle semantics. Same-store locking provides a defined local dispatch ordering, not a distributed transaction with Ollama. The irrevocable claim intentionally sacrifices availability: a crash after the claim but before sending may consume the entire attempt without any inference. No automatic worker takeover or new-token workaround is offered.

## Consequences

Positive: explicit ownership, one-shot initiation, observable unknowns and bounded synthetic data. Negative: a single unknown can close all new model dispatch until manual reconciliation; no transparent recovery or general-purpose text service. Risks: trusted local provider can lie about digest/usage; same-UID/admin can forge or jointly roll back stores; model can fail even simple qualification; current artifact qualification must be renewed for changed workloads.

## Security considerations

Darwin kernel peer plus provisioned mapping; separate execute/read/cancel/admin rights; exact current source relationships and execution binding; no request-supplied endpoint/model/authority. Approved literal synthetic fixtures only. Model text is untrusted, escaped on output, never evaluated or interpreted as a command. No filesystem/repository input, secrets, cloud fallback, Tool/MCP or shell. A hostile local provider/administrator is outside the proposed assurance; no sandbox or egress-isolation claim.

## Operational considerations

One existing `nexora-postgres-r0-pilot-1` container; no new image/container needed by this design. Additive R1 schemas in the existing actual and test databases only after acceptance, SQL/ACL review and current resource qualification. Do not reset old fixtures. Missing/expired TLS material fails closed and needs a concrete reviewed renewal. New roles and private R1 journal/checkpoint roots must be named, collision-checked and reviewed before provisioning. No secrets in Git/evidence. Runtime starts closed, no automatic session reopening. Required logs exclude secrets and arbitrary user content.

## Evolution / exit strategy

Stop the R1 listener and retain its data on failure. No DROP/TRUNCATE, deletion, down migration, automatic repair or historical replay. Further models, arbitrary prompts, higher limits, another provider, hostile-code execution, browser/Workflow integration, new custody class or concurrency require a reviewed amendment. Read-only historical evidence remains available under current rights; final results are never rewritten.

## Development Constitution compliance

This draft is design, not implementation/activation. Constitution §§3 and 9 require explicit acceptance of the concrete exception before affected operational implementation. Existing broad action permission is retained; routine tasks inside an accepted exact protocol do not need repeated permission. No skill independently adds an approval gate. Validation state is recorded in the checkpoint; source tests, live DB and real-model qualification have NOT RUN in this preparation.

## Related decisions

ADR-001/002 (Go, inward boundaries, no implicit Shared Kernel); ADR-003 (Runtime/model/lifecycle); ADR-005 (effects and replay); ADR-009/010 (current authority and Approval); ADR-011 (evidence); ADR-012 (topology); ADR-013/014/016 (admission gates). Existing Accepted ADR bodies remain unchanged.
