# ADR-019 — Bounded local engineering-plan generation

- Status: **Accepted — exact Plan-M1 owner-local planning scope**.
- Baseline: main `16af998d93a0a1b3acad67d3a308bc1aad6f7b0c` (Task-M1 PR60).
- Owner direction: prepare this ADR, exact protocol, finite file allowlist and qualification fixtures; **no model call, DB/Docker action or implementation activation**.

## Context

Task-M1 creates real human-authored version1 Brief documents, without persistence or execution authority. Office-M1 observes retained Run data through read-only browser delegation. ADR-017 qualifies the local model only for five simple synthetic-text cases; a historical code-analysis quality failure is retained. Neither result demonstrates engineering-plan competence. Existing R1 grants, consumed parent/child, SQL custody and frozen fixtures must remain unchanged.

## Problem

Turn a small nonsensitive Brief into concrete, reviewable engineering steps without promoting browser input, generated text, a diagnostic process or an old Run into authority. Establish a bounded local inference disposition and truthful crash/effect evidence before any live call.

## Decision Drivers

Priority: preservation/current explicit owner direction; conservative no replay; exact input attribution; semantic quality rather than JSON-only success; no new infrastructure or dependency; usable human review. This is one trusted workstation/single owner, not multi-tenant or hostile-local-user security.

## Considered Options

| Option | Assessment |
| --- | --- |
| Extend existing read-only monitor with browser dispatch | Reject: new browser authority, larger attack surface, violates ADR-018 scope |
| Reuse R1 consumed parent/token or loosen its fixture checks | Reject: silent authority/custody expansion and historical evidence corruption |
| New SQL-backed operational planning Run | Defer: meaningful later product direction, but needs new owner/schema/authority design |
| Explicit native planning utility with bounded local job evidence and offline UI review | Recommend for this batch; narrow trusted-host exception, no operational Run claim |
| Pure fixture-generated plan | Useful test only; does not establish model planning quality |

## Decision

PROPOSE an owner-invoked native `plan-brief` utility, isolated `internal/platform/planbrief` adapter, one owner-private batch root and six permanently consumable slots (five qualifications and one conditional demonstration). Office only imports/reviews/exports the result on its original network-denied document. No model-facing endpoint/listener is added to NEXORA. Recommended role labels are document data, not Agent Instances or task assignments.

The local filesystem supplies a **bounded owner-local evidence disposition**, not general durable audit, a transactional Runtime, approved execution job or complete launch attribution. Same-UID/admin tampering, rollback/clone/restore, entirely lost pre-effect failure writes and deliberate second batch roots cannot be prevented by this design. The trusted owner must preserve the one exact accepted root. Do not present this local exception as closure of general O1–O5 or production custody obligations.

## Detailed Design

The [execution contract](../implementation/Plan-M1-contract.md) is normative for byte encoding, prompt, schema, limits, native transport, single-slot consumption, crash matrix, review import and verification. [File allowlist](../implementation/Plan-M1-file-allowlist.md) is finite. [Fixture suite](../implementation/plan-m1/qualification-fixtures.json), [fixed prompt](../implementation/plan-m1/prompt.txt) and [plan schema](../implementation/plan-m1/plan.schema.json) are reviewed bytes, never model-generated policy.

```text
Human Task Brief -> explicit file export -> owner native CLI
                                             |
                      private root + one-shot slot -> fixed loopback Ollama
                                             |
                         untrusted plan + source/effect envelope
                                             |
                         explicit file import -> offline Office review
```

No repository tools, shell capability, cloud endpoint, credentials or retrieval are supplied. No DB or Docker is involved. Native CLI input files are explicit; it cannot scan a repository or derive authority from a file's claimed owner. Existing R1 CLI/adapter/model constants remain unchanged.

## Alternatives Analysis

The selected exception delivers model-assisted planning with existing artifacts and offline browser controls. It sacrifices central identity, rollback resistance, authoritative Task storage and reliable automatic recovery. A later operational Task/Run capability must supply its own accepted authority/attribution/custody protocol; it may not reinterpret these planning files as prior admissions.

## Consequences

Positive: direct human Brief-to-plan journey, bounded provider calls, full source/criterion linkage and visible uncertainty. Negative: manual file transfer, small input budget, no automatic retry, model suitability may fail. Risks: a valid plan can be technically wrong, outside scope or injection-influenced; schema and text rendering do not solve semantic correctness. A model failure is an honest blocked result, not reason to relax acceptance or silently switch models.

## Security Considerations

Trusted macOS owner process and nonsensitive inputs only. Exact model/artifact identity, private non-symlink files, no network listener, exact fixed loopback endpoint, no proxy/redirect/replay, no credentials, literal rendering and no browser persistence. Hashes identify artifacts; they do not authenticate imported model output or grant permission. Human review is required for usefulness; review is not runtime authorization. Budget enforcement is meaningful under the retained-root/no-rollback trust assumption only.

## Operational Considerations

Candidate model `qwen2.5-coder:1.5b`, manifest `d7372fd828518a4d38b1eb196c673c31a85f2ed302b3d1e406c4c2d1b64a0668`. Retained offline metadata identifies qwen2 context_length32768; prior operation qualified only num_ctx2048/output256. Proposed num_ctx8192/output2048 is a **new unqualified operating point**, not a performance/availability claim. Its exact artifact/tokenizer preflight and five quality fixtures must pass before demonstration. Do not replace/download a model, purchase services or change systemwide setup. Preserve provider prior state; any provider left potentially busy after timeout blocks further calls.

## Evolution / Exit Strategy

Any qualification/schema/semantic/resource/identity failure closes the batch to further live POSTs. Preserve root, markers and failures; no repair, replay, deletion or fake fallback. New model, prompt revision, more calls, confidential inputs, browser dispatch, repository access, SQL/Runtime integration, root restore or multi-owner use requires a new explicit bounded owner decision. General implementation/deployment remains outside this exception.

## Development Constitution Compliance

This ADR is Proposed. Current permission covers preparation only. Constitution §§3/9 require explicit owner acceptance of the concrete local dispatch/custody disposition and exact contract before affected implementation. Future acceptance may authorize allowlisted implementation/tests and separate qualification/one demonstration under the stated gates. No Accepted ADR body is edited or superseded. No claim of executed qualification, working adapter or production readiness.

## Related Decisions

ADR-001/002 (Go, ownership), ADR-003 (Agent/Task/Run distinction and attribution), ADR-008 (execution separation), ADR-009/010 (authority/approval), ADR-011 (evidence), ADR-017 (unchanged R1 scope), ADR-018 (unchanged read-only browser delegation); Task-M1 contract and checkpoint.

## Explicit owner acceptance

The owner explicitly accepted ADR-019 and Plan-M1 protocol and authorized allowlisted implementation/tests, five once-only qualifications, one demonstration only if all pass, independent review and normal PR merge. DB/Docker resources must remain unchanged. Subsequent Docker clarification authorizes only a unification plan with all resources retained. This accepts the local custody/lost-work disposition and conditional feasibility/quality gates; it does not assert qualification passed or expand existing R1/browser authority. Earlier preparation wording remains historical.
