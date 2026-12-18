# R1-M1-Q2 delivery checkpoint — acceptance complete

Owner explicitly approved the exact checkpoint label-prompt amendment and Q2 execution. This verified release candidate is on `codex/r1-m1-protocol` for [PR #56](https://github.com/sherzot/nexora/pull/56), based on `5949e4c5aeea14ba6594672690217010bc17b1a8`. This checkpoint precedes publication/conditional merge; exact resulting head/main SHAs and observed PR state belong to GitHub and the external publication record. Earlier checkpoints below are preserved history.

Only the approved label prompt changed to `Classify the input as TEXT. Reply with exactly TEXT and no other characters. Input: hello`; expected `TEXT`, model/digest and dispatch/custody limits stayed fixed. The superseded prompt and trailing-newline inputs are rejected. Q1 `qualification/qualification.json` remains FAIL (4/5), unchanged. Q2 `qualification-q2/qualification.json` is **PASS (5/5)**: each revised fixture ran exactly once, without retries. Qualified source identity: `ea41a73610148ced585694951ec79d17a7438c3363a75550ab5d007081a115cf`.

**A01–A14 PASS within the accepted bounded synthetic scope.** A03's preactivation SQL/HTTP evidence is separately hash-verified, while its actual-model component stayed PARTIAL until the completed demonstration. The actual CLI→kernel-peer Unix socket→TLS/SCRAM→SQL→pinned Ollama marker journey finished `Finished/Succeeded/response_observed`, output `NEXORA_R1_READY`. Two concurrent same-token Execute calls observed Running/Finished on one child and exactly one real provider POST. UZ/EN/JA/RU historical reads showed the same identity/output; changed material returned CONFLICT; current READ revoke returned DENIED without text, then authorized historical READ was restored. Child `run_8d6b3fd2b8ca9eec0df0f2005adedd46` is distinct from parent `run_14c151d52fbc75f8d232685c7ca5903e`.

Actual schema qualification compared all 37 source function bodies (zero mismatch), PUBLIC EXECUTE zero, and Q2 qualification hash matched the immutable configuration. Both historical R0 databases retain exact old row/function hashes. No new Docker container/image/volume/network was created; only the existing PostgreSQL container was used. Actual R1 retains one request/claim and no active dispatch; final policy execute=false/read=true. Listener stopped cleanly, provider/container stopped, files/sockets/resources retained. Intentionally frozen test fixtures remain untouched. Original C38 packet and accepted network-ID evidence limitation are unchanged.

Verification: targeted race/architecture, vet, both builds, 14 positive/negative bootstrap gate checks and final full Go suite PASS. Prior unchanged module/vulnerability verification is reused; no dependency/import/SQL/storage change in Q2. Independent AI code and final evidence reviews found no verified blocker. These are not GitHub human approval or hosted CI; absence of GitHub checks is not CI PASS. Bounded provider artifact qualification retains its raw scanner findings and trusted-local-host limits.

Evidence: `nexora-r1-m1-20261218/qualification-q2/{qualification.json,check-results.json,bootstrap-validation.json,full-go-result.json,demonstration/results.json,demonstration/source-acl-review.json,preservation-result.json,stop-result.json}` plus root acceptance/handoff/index. Two corrected external preflight errors are retained: initial A03 references selected a failed first harness log instead of its successful continuation (corrected before dispatch), and an observer query used the wrong qualification-column name (failed before listener initialization/dispatch). No qualification retry or source change concealed either error.

Exact next action: publish this verified finite diff, update PR #56 with final scope/evidence, confirm review/protection/head requirements, then use the owner's authorized normal merge if no blocker. No auto-merge, direct main push, branch/file deletion or deployment. No further feature batch is implicitly authorized by this completion.

---

# R1-M1 continuation checkpoint — qualification blocked

Latest batch implemented and verified on `codex/r1-m1-protocol`, based on published `daae512aa383e051e6b3c8b494773f58806fd9fd`; PR [#56](https://github.com/sherzot/nexora/pull/56) remains draft. R0 PR #55 is merged. Earlier checkpoint paragraphs below are historical.

Completed: exact signed native Ollama v0.40.24 and pinned `qwen2.5-coder:1.5b` manifest prepared, cloud disabled, one local provider process. Seven exact isolated DB fixtures use only the existing PostgreSQL container; no new container/image/volume/network. Authentic test parents were minted through unchanged R0 Issue/Create. Original actual/test R0 row and function hashes match. Original C38 evidence and accepted network-ID uncertainty remain intact. Same-key public TLS renewal retained original certificate/key/settings files; no secret rotation.

Actual race-enabled SQL tests passed: current-source denials, cancel before/during claim, 10 claims with 11th denied, transaction-local 101st-issue counter injection (rolled back, not 100 real issues), metadata constraints, claim COMMIT acknowledgement loss, real subprocess SIGKILL before/after loopback POST, no redispatch after restart, fixed 60-second timeout with unknown effect gate retained, and older DB clone rejected against current custody. Review found negative provider usage could strand completion; fixed nullable unknown usage and freezing/Unknown on mandatory final-write failure, with actual SQL regression PASS. Pending-prepare witnesses now reject loss/rollback of their acknowledged predecessor.

Final focused race, architecture, vet, full Go, module verification, both binary builds and scoped govulncheck passed on source identity `e045a7d8ae8e8144720e1ca636a8a9a7c9c22c78d008f1b45e46ed924df9398d`. The initial architecture denial for test receiver HTTP imports is retained; the narrow test-only import allowance fixed it. Independent agent reviews found no remaining verified blocker in reviewed storage/SQL/dispatch paths; these are AI reviews, not a GitHub human approval or CI result. GitHub has no reported checks.

Five real qualification fixture calls were executed exactly once: marker/copy/extract/count PASS; **label FAIL**, expected `TEXT`, received `hello`. Overall **FAIL (4/5)**. No retry, prompt substitution or candidate change. Actual R1 schema/activation, operational demonstration and merge were not performed. A10 and A12 remain blocked; A03 retains the limitation that operational concurrent real-model Execute has not been demonstrated. No claim of whole-batch completion.

Evidence is retained externally in `nexora-r1-m1-20261218`: `qualification/qualification.json`, `final-check-results.json`, per-case logs/results and `completion-handoff.json`. Some intentionally failed fault fixtures remain frozen; never reset/unfreeze/delete them.

Exact next bounded proposal, **not authorized by this checkpoint**: R1-M1-Q2 would preserve this FAIL and the model digest, replace only the ambiguous label prompt with `Classify the input as TEXT. Reply with exactly TEXT and no other characters. Input: hello`, keeping expected `TEXT`; update exact matching definition/qualification/SQL/bootstrap constants and protocol documents, review the finite diff, run targeted checks, then all five revised suitability fixtures once under a new exclusive evidence path. This changes an explicitly accepted fixture contract, so it requires the owner's concrete protocol approval under Constitution §§3/9. No new dependency or Docker resource is proposed. Only if all required gates pass may the one operational demonstration and reviewed merge follow under retained authorization. Do not weaken the expected result or relabel the retained failure.

---

# R1-M1 implementation checkpoint — 2026-12-18

Status: **IN PROGRESS; REAL MODEL QUALIFICATION AND ACTIVATION BLOCKED**.
Branch `codex/r1-m1-protocol`, implementation baseline `b73ec6e1d3c27337fca0b770353ebfceffa62e50`. Implementation commit `48f881c95bf5fe7944e92dd8b14849225c526f68` was pushed and is retained in [draft PR #56](https://github.com/sherzot/nexora/pull/56). Completed parent R0 was merged through [PR #55](https://github.com/sherzot/nexora/pull/55) as `56faaf955bc25c595a1442048623237c333e4209`; R1 remains unmerged and not activated. Existing owner-approved R1-M1 action permission remains valid; exact ADR-017/protocol/dispatch/custody acceptance is recorded. No repeated category approval is needed.

## Publication result — 2026-12-18

Owner authorized commit/push and conditional reviewed merge. C38/R0 passed independent focused review with no verified merge-blocking findings and was merged through PR #55. The R1 implementation was committed/pushed as draft PR #56 and retargeted to main. GitHub has no configured branch protection/rulesets or CI checks; absence of checks is not CI PASS. No self-approval, auto-merge, direct main push or branch deletion was used. Prior no-publication statements record the pre-publication checkpoint, not a missing current permission. Exact resulting SHAs/PR URLs are in Git/GitHub and the separate publication evidence; no self-referential commit SHA is invented here. R1 qualification and acceptance remain open.

## Completed implementation

Finite allowlist only: separate R1 security/definition values, child Runtime lifecycle, inference application, fixed local Ollama adapter, private TLS/SCRAM/strict codec/socket/custody/admin/DB coordinator, both four-locale CLIs, additive SQL and staged bootstrap. Canonical bytes are fsynced before mutation and compared byte-for-byte; terminal witness includes disposition/usage/output digest. A one-shot claim is never automatically retried. Current execute revocation is polled independently of historical READ and preserves stop/effect uncertainty. Actual activation requires exact model report/source identity and all prerequisite boundary criteria; a lone PASS string or synthetic test report is rejected.

## Actual verification and retained failures

- PASS: focused and -race owner/Runtime/application/adapter/CLI/architecture tests, `go vet ./...`, `go build ./...`, `go test -count=1 ./...`, `go mod verify`.
- PASS: inspected R1 `govulncheck -json` graph, exit0 and zero finding objects; not a universal vulnerability guarantee.
- PASS: explicit real PostgreSQL continuation with injected model — disabled grant/startup denial, restricted table denial, same-token arbitration, changed-material conflict, lost read-COMMIT acknowledgement Unknown, late cancel preserving success.
- PASS: additional real SQL -race test — READ revoke denial, mandatory evidence rollback, observed policy lock wait, revoke-before-claim denial, revoke-after-claim stopping the local injected wait, persisted revocation cause, unknown effect retaining the closed global gate.
- PASS: actual kernel-peer Unix CLI → TLS/SCRAM → test DB lookup in UZ/EN/JA/RU, same child identity. This reads an injected-model result, not real-model inference.
- PASS: 37 actual test schema function bodies match source; no PUBLIC EXECUTE. Existing R0 row hashes and old function bodies unchanged in actual and test DBs.
- PASS: offline bootstrap report validation, 8 shape/identity/usage/failure cases; no real model qualification implied.
- Retained FAILs: system Python TLS1.3 unsupported; alternate Python strict certificate compatibility failure; initial R0 projection uint32-vs-uint16 parsing mistake; deferred integrity invoker permission error at COMMIT; initial test-only missing import. Go certificate verification resolved compatibility without weakening trust or rotating certificates. SQL fixes were reviewed additive test-only amendments, with prior bodies and logs retained. Fixtures were continued explicitly, not reset; no failure was relabelled PASS.

## Current resources and evidence

Only existing `nexora-postgres-r0-pilot-1` used. New image/container/volume/network/database count=0. Three R1 schemas exist only in `nexora_r0_pilot_test`; six new restricted/NOLOGIN roles and exact test HBA/CONNECT grants are retained. Actual R0 DB has no R1 schema or child Run. Actual historical R0 remains one request, one Run, one mandatory evidence. R1 test DB retains two children: Finished/Succeeded/response_observed and Finished/Cancelled/may_have_run with stop cause revocation; global test dispatch gate remains frozen. Do not clear it from an elapsed timeout or client cancellation.

External packet: owner-only `Documents/nexora-r1-m1-20261218`. Public evidence excludes its `private` settings/password/HBA/journal trees. Key records: `verification-commands.json`, `security-scan-result.json`, `source-acl-preservation-verification.json`, `cli-test-read-four-locales.json`, `bootstrap-validation.json`, `acceptance-results.json`, model prerequisite status, source manifest/archive and handoff/index. C38 finalized packet remains separate and unchanged.

## Remaining criteria and exact next action

A04 claim-COMMIT loss/process crash, the remaining A06 cancel/deadline races, A07 DB/custody fault matrix, and A08 capacity thresholds are NOT closed. Existing two test-parent associations are consumed and must not be reset/reused. Prepare NEW authentic test parents through the unchanged approved R0 Issue/Create path and distinct retained test custody; do not fabricate R0 accepted rows or bypass owner APIs to obtain fixtures.

A10 is BLOCKED: `http://127.0.0.1:11434` version/tags requests fail; standard Ollama binary/model paths were absent. No model pull, server start, substitute provider or real generation occurred. The exact candidate/model digest remains fixed. Next bounded execution must establish/qualify the precise local provider artifact and configuration under the already granted resource permission, finish the remaining fault tests with fresh authentic parents, then run the five fixed suitability cases once. Only after these pass may the actual R1 schema/source activation and one marker demonstration proceed (A12). No guarantee of semantic quality, provider/GPU termination, physical-power-loss behavior or independent custody is asserted.

The qualification harness requires `NEXORA_R1_SOURCE_ID` equal to the current reviewed source-tree SHA and writes its report exclusively. Source changes require requalification/review; no silent hash amendment. Operational provisioning is gated by `acceptance-results.json` with A01–A11/A13/A14 PASS; A12 remains the post-activation demonstration, avoiding a circular prerequisite.

## Prior preparation checkpoint (retained history)

# R1-M1 preparation checkpoint

Date: 2026-12-18 (Asia/Tokyo). Status: **DESIGN PREPARED; ADR-017 PROPOSED**.

## Approved objective and scope

Owner approved R1-M1 and requested the exact R1 protocol, ADR draft, finite file allowlist and SQL draft first. Code, DB, Git and Docker action permission and necessary dependencies/resources are retained, subject to concrete architecture/security/resource checks. Current delivery is seven documentation/navigation/SQL-draft files only; no operational R1 code, dependency, DB or Docker change.

## Branch and baseline

`codex/r1-m1-protocol`, isolated worktree based on C38 `b73ec6e1d3c27337fca0b770353ebfceffa62e50`. Worktree attached to this chat. No commit, push, PR or merge performed. Existing original/C38/C38-contract worktrees preserved.

## Completed artifacts

- [ADR-017](../adr/ADR-017-bounded-local-r1-text-inference.md): proposed scoped exception, child Run lifecycle, separate current authority and new R1 custody disposition.
- [Execution contract](R1-M1-execution-contract.md): strict wire/canonical framing, SQL/HTTP effect gap, irrevocable claim, cancellation, restart, budgets, five-fixture suitability and A01–A14.
- [File allowlist](R1-M1-file-allowlist.md): exact preparation and subsequent implementation paths.
- [SQL draft](R1-M1-schema.draft.sql): three owned additive schemas, default-disabled policy, request/gate/event constraints, terminal immutability, bounded follow-ups, explicit missing entry-point requirements. Unconditional abort and final ROLLBACK; unapplied and not deployable.
- AGENTS.md and ADR index: dated R1 preparation scope and Proposed navigation, preserving historical authorization and Accepted ADR bodies.

## Verification

PASS (executed 2026-12-18): a read-only Python validation checked exact seven-file scope, no deletions, relative Markdown links/fences, whitespace/newlines, absence of private-home/private-key strings, SQL draft abort-before-DDL and final ROLLBACK, no executable GRANT/DROP/TRUNCATE, paired SQL dollar delimiters, A01–A14 coverage, unchanged prior ADR bodies and clean original C38 operational worktree. The finalized C38 evidence index was rehashed successfully without modification. `git diff --check` exited 0. These checks do not parse or execute PostgreSQL or prove SQL behavior. No model qualification, application test, DB parser/apply, live boundary test, build, vulnerability scan or Docker command is needed or claimed for this design-only batch. SQL procedure implementations, aggregate accounting/deferred invariants, role qualification and runtime behavior remain unverified. A draft SQL guard is not a tested operational control.

## Remaining gates and exact next action

1. Owner review/acceptance of the concrete ADR-017 + contract: specifically child linkage, permission linearization at acknowledged claim, no replay, synthetic-only fixtures and **new** owner-local R1 custody limitations. Broad batch/action permission is already granted; no repeated category approval is requested.
2. Once accepted, implement owner/Runtime/inference/adapter/CLI behavior behind disabled grants using the finite allowlist. Complete reviewed SQL entry points/provisioning manifest and actual cross-owner ACL tests before any DB apply.
3. Qualify current toolchain/dependencies/provider/model/resources for the changed workload. Current installed model/server state is UNKNOWN; no model pulled or daemon started here. Model quality may block activation; no substitute is auto-selected.
4. Execute A01–A14, then one scoped marker demonstration and a separate R1 evidence/handoff packet. Never rerun exhausted R0 one-shot fixtures, rewrite C38 evidence, promote its accepted network uncertainty, or declare independent custody.

Constitution §§3/9 supply the exact architecture acceptance gate; the skills do not add a separate approval requirement. R1 activation, general gate closure and production readiness are not asserted by this checkpoint.
