# R1-M1 — exact proposed execution contract

Date: 2026-12-18. Status: **EXACT PROTOCOL OWNER-ACCEPTED 2026-12-18; IMPLEMENTATION AUTHORIZED; ACTIVATION CONDITIONAL**.
Baseline `b73ec6e1d3c27337fca0b770353ebfceffa62e50`; preparation branch `codex/r1-m1-protocol`.
Governing decision: [ADR-017](../adr/ADR-017-bounded-local-r1-text-inference.md). SQL: [unapplied draft](R1-M1-schema.draft.sql). [Finite allowlist](R1-M1-file-allowlist.md).

Owner acceptance on 2026-12-18 explicitly includes dispatch and R1 custody boundaries, allowlisted implementation, required tests and one real demonstration only after qualification. Reviewed draft SHA-256: `1d20a1f00b325c5ed099266405b8eb3a420d8b57ad963ebd9668ca73ee21de84`. Earlier proposed/preparation paragraphs below remain historical; they are not missing current acceptance.

## 1. Authority, evidence and outcome

Owner approved R1-M1 and expressly permitted code/DB/Git/Docker changes and necessary dependencies/resources, first requesting this exact design package. Acceptance of this not-yet-written protocol is not inferred. Current output is a reviewable design; no operational R1 implementation starts before ADR-017 acceptance. No reapproval merely for already permitted action categories.

VERIFIED external evidence: `completion-handoff.json`, `published-R0-result.json`, `network-evidence-limitation-owner-acceptance.json` and checksum index under the retained C38 external packet. Owner accepted only network evidence uncertainty, not replacement or general gate closure. The packet remains unchanged by R1 preparation.

Outcome after implementation/qualification: an authenticated operator submits one qualified synthetic text fixture through a private CLI; a new R1 child Run is created, independently admitted and dispatched at most once; current-authorized lookup returns its durable result/outcome. R0 parent `run_14c151d52fbc75f8d232685c7ca5903e` is the proposed demonstration reference, subject to current lookup and exact attribution verification, not an unconditional activation input. Test references come from preserved existing test data, not invented production facts. No parent or historical Run is rewritten.

## 2. Scope and owner boundaries

| Owner | Responsibility |
| --- | --- |
| Existing r0security/scope/definition/assignment | Trusted account mapping and current parent scope/source facts through their owned operations; old CREATE/READ never implies R1 execute |
| New r1security | Distinct execute, result-read, cancel, admin policy; generation, durable one-shot session opening, revocation and exact parent/execution binding |
| New r1definition | Immutable execution config, exact provider/model/digest, suitability report, fixture bytes and limits; active admission is separate from immutable version |
| Runtime | Child identity/lifecycle, request canonical bytes, one child per parent for M1, immutable parent projection, dispatch claim, outcome and usage disposition |
| New inference application | Issue/Execute/Lookup/Cancel use cases over inward operation-specific ports |
| Private r1pilot | Coordinated owner SQL, TLS/socket/codec, private journal/checkpoint and one dispatcher |
| Private r1ollama | Fixed local HTTP protocol, metadata check and one POST; reports send/effect uncertainty and partial usage |

No SQL handles cross public contracts. R1 owns its execution-binding facts rather than altering R0's fixed Created-only configuration. An owner-admin explicitly binds the exact parent attribution to one execution config; no instance/task name, model text or conversation grants runtime authority.

## 3. Exact wire and canonical identity

Version 1 operations: `issue(parent_run, execution_config, fixture_id, prompt)`, `execute(token, parent_run, execution_config, fixture_id, prompt)`, `lookup(token)`, `cancel(token)`. Each operation has an exact key allowlist; reject missing/extra/duplicate keys, invalid UTF-8, trailing JSON, noncanonical IDs/tokens and >16 KiB input before disclosure. Execute requires the full original material; lookup/cancel accept only version/operation/token. No caller-supplied UID, tenant, provider, endpoint, digest, policy, role or SQL. Four locales UZ/EN/JA/RU affect presentation only. Tokens are 32 nonzero cryptographically random bytes, lowercase 64-character hex; child/parent Run IDs use existing Runtime 16-byte identity.

Namespace = purpose `single-local-text-v1` + trusted tenant + stable provisioned workload. Material = versioned typed framing, trusted operator/organization/tenant/project, parent ID and complete immutable parent projection, execution config revision and digest, fixture ID, full exact prompt bytes, policy basis and fixed limits. Framing: magic `NXR1M001`; length-prefixed fields in order: purpose, operator, organization, tenant, project, workload, raw 16-byte parent ID, raw complete parent projection, execution config ID, model manifest digest, fixture ID, prompt bytes, policy basis; then uint64 big-endian values in order: execution config revision, R1 binding revision, input-byte limit, context units, output-token limit, output-byte limit, deadline seconds. Each string/byte field uses uint32 big-endian byte length then exact bytes. Full parent projection is the existing versioned R0 projection, including its immutable source revisions; the current R1 policy revision is dispatch evidence rather than a change to logical request bytes. Namespace uses the same length-prefix encoding after magic `NXR1N001`: purpose, tenant, workload. No JSON canonicalization or digest-only equality. Full stored material equality is required; SHA-256 is diagnostic identity only. Store canonical full bytes, including approved synthetic prompt; no secret/arbitrary prompt is admitted.

Issue checks current execute and read rights, current source relationships, fixture and execution binding, then creates a child Created Run and token atomically. One child per parent in M1, unique across all tokens; after any terminal result or unknown, another token cannot bypass this association. Same-token matching Execute returns current disposition; changed bytes conflict. Missing/foreign tokens return the same authorized-unavailable code without existence disclosure. No token expiry/recreation.

## 4. States, effect boundary and concurrency

Authoritative child transitions: Created → Queued (admission/reservation), Queued → Running (irrevocable dispatch claim), then Finished. Created/Queued can finish without dispatch on cancellation or known denial. Finished is terminal; no resume. Outcomes: Succeeded, Failed, Cancelled, TimedOut, Indeterminate; independent effect states `not_sent`, `may_have_run`, `response_observed`. Never introduce a parallel task-completion machine or mutate legacy Run/snapshot JSON contracts. R1 uses its own versioned projection.

One active dispatch globally; no background queue. Queued means a committed short-lived admission step before synchronous execution, not a broker. A DB singleton gate plus OS file lock admits one coordinator; process mutex alone is insufficient. No lease expiry takeover. A fresh generation starts closed; owner-admin must open it through a peer-authenticated durable decision. New R1 grants are initially disabled. Session rows bind operator/workload/project, exact generation and policy revision; repeated generation consumption fails.

Fixed lock order for mutating operations: existing security binding/policy → scope → parent definition → assignment → R1 policy → R1 execution binding/model config → R1 session → global Runtime gate/quota → parent-child association/request. Participating owner mutation functions use conflicting locks and revision CAS. No owner SQL updates bypass audited functions. READ uses current security/scope/R1 read rights and exact tenant+producer filter, not current execute or model eligibility.

Prepare: fsync a local journal entry with canonical bytes and expected store binding. In a short transaction revalidate current facts, reserve quotas, commit Queued and mandatory event; acknowledge independent local checkpoint. Missing acknowledgement means Unknown/frozen, never dispatch. Final dispatch transaction repeats current checks, locks sources and gate, commits Running, unique irreversible claim and event. Only its acknowledged live caller may perform one POST, after the claim has also been fsynced into the existing prepared local journal and its separately retained checkpoint acknowledged, followed by a final local cancellation/deadline check and a fresh pinned metadata check. Unknown claim-witness acknowledgement means no send and frozen admission. No HTTP I/O while DB locks are held.

**Ordering:** the acknowledged dispatch-claim COMMIT is the permission linearization point. Revocation/cancel committed before it prevents the claim; later revocation/cancel cannot retroactively revoke it, but requests stop and blocks later work. No atomic model-weight attestation or atomic SQL-to-HTTP send is claimed. The trusted single coordinator performs no additional scheduling between claim and invocation. If this bounded ordering is unacceptable, R1 remains blocked; a fenced receiver protocol is outside M1.

Any lost claim COMMIT acknowledgement prevents sending even if DB later shows Running. A crash after claim may have sent zero or one POST; restart never sends it again. Running without final evidence becomes Finished/Indeterminate through append-only recovery evidence, keeping effect uncertainty and quota reservation. Lookup never dispatches. No SDK/HTTP retries, redirects, ambient proxy or fallback. HTTP transport must not transparently replay POST bodies (disable request body replay/GetBody); test actual receiver call count under faults.

## 5. Cancellation, recovery and quota

Cancel is authenticated separately and commits stop metadata under the same source/gate/request order. It must remain available while inference runs: the socket serves bounded concurrent control connections (maximum 4), not a single blocking handler. Before claim, cancel produces Finished/Cancelled with not_sent. After claim, signal the active context; finish Cancelled/TimedOut with may_have_run unless a complete provider response establishes more. Successful finalization and cancel serialize on the same request: first committed terminal result wins; late cancel appends a late-stop event and does not rewrite success. The dispatcher polls current stop/revocation state at most once per second using bounded short transactions; inability to establish current state stops the local wait and preserves may_have_run. This bounds observation only, not provider termination. Finalization may use an already claimed narrow completion duty after execute revocation; it cannot issue new work, disclose output without current READ or change scope. Cleanup allowance: 5 seconds; no unbounded background context.

At startup compare full retained request inventory, DB store identity, journal prepare/outcome entries and separately retained checkpoint. Missing/stale/corrupt/substituted stores block dispatch. Unacknowledged writes, crash gaps and unresolved local generation events freeze new writes pending explicit investigation; never repair/reset silently. A valid older DB/journal prefix must fail against retained latest witness. Joint DB+journal+checkpoint rollback and hostile same-UID/admin remain outside the proposed **new R1** owner-local custody class `owner-local-synthetic-text-v1`; this disposition requires explicit ADR-017 acceptance, not inheritance from R0. A single unresolved provider effect holds the global dispatch gate until actual provider quiescence is evidenced and a fresh admin decision recorded. HTTP cancel, keep_alive=0, elapsed deadline and process absence alone do not establish quiescence. No automated clear/unfreeze operation in M1.

Limits (proposed policy, not performance measurements): one active dispatch; 10 lifetime POST claims; 100 retained issued requests; 64 KiB reserved per issued request plus 1 MiB base metadata, total <=8 MiB encoded owner payload; input <=4096 bytes; num_ctx=2048; num_predict=256; output <=16384 UTF-8 bytes; response <=65536 bytes. Definition registration is bounded to exactly 1 config and 5 fixtures; <=64 administrative/source revisions and <=16 transition events plus <=4 append-only follow-up events per request; deny growth beyond reservations before mutation. These bounds cover encoded owner payload, not WAL/index/filesystem overhead.

Each claim irreversibly spends 1 attempt, 2048 context-capacity units and 256 output allowance units (totals <=10, 20480, 2560). Never refund on timeout, missing usage, cancellation or unknown. They are conservative admission allowances, not hard guarantees of server compute/input-token usage or financial cost. Observe nullable input/output token counts and source; missing counts stay unknown, never zero. Over-budget/missing counts cannot produce Succeeded. No paid/cloud provider, monetary charge or cost estimate. Admission pins the DB deadline to its transaction start plus 60 seconds. One 60-second execution deadline covers final preflight+POST; connect <=2 seconds; each SQL transaction lock<=2s, statement/idle<=5s, whole transaction<=10s. A crash cannot renew the original deadline; DB timestamps pin deadline and recovery never dispatches.

## 6. Model suitability and data policy

Candidate only: existing Ollama at `http://127.0.0.1:11434`, `qwen2.5-coder:1.5b`, manifest `d7372fd828518a4d38b1eb196c673c31a85f2ed302b3d1e406c4c2d1b64a0668`. Settings: temperature=0, seed=42, no stream, keep_alive=0, context/output caps above. No server start, model pull or provider switch is implied by candidate selection. Verify current installed artifact/server/config/cloud-disabled state before any real invocation. Local trusted-server metadata is not hostile-host weight attestation. The historical coding-quality FAIL remains a failure; this model is not admitted for code analysis.

M1 is deliberately limited to five literal synthetic fixtures; operator supplies text that must match a registered fixture byte-for-byte. This narrows exposure and suitability; arbitrary prompts require a subsequent amendment. Fixed qualification cases (trailing newline forbidden):

| ID | Exact prompt | Expected trimmed response |
| --- | --- | --- |
| marker | Reply with exactly: NEXORA_R1_READY | NEXORA_R1_READY |
| copy | Copy exactly this word, with no other text: orchard | orchard |
| extract | From red, blue, green, return only the second word. | blue |
| label | Return only TEXT for this input: hello | TEXT |
| count | Return only the number of items in this list: apple, pear, plum | 3 |

Qualification sends each fixed fixture once, no prompt tweaking/retries; all 5 must pass exact expected trimmed output, usage/finish/size/identity checks. Report all failures; no live activation if any fails. This proves only these fixtures, not general reasoning, code quality, Japanese/Uzbek proficiency or semantic reliability. Qualification invocations are separately counted as 5 explicit developer diagnostics, not operational child Runs; do not conflate with the 10 operational claim budget. First operational demonstration uses marker only, under real R1 authority and its own claim.

Retain exact fixture prompts/outputs, canonical bytes, immutable parent projection, model/config/policy/decision refs, revisions, usage presence, latency, disposition and evidence under owner-only DB/0700 roots/0600 files. Scope is synthetic/nonsecret only. No arbitrary user content, credentials, repository text, private reasoning or server error bodies in logs. No automatic deletion/expiry; capacity blocks new work, authorized reads remain. Hashes alone do not reconstruct a discarded result. If current READ fails, do not emit the output. Future real/personal data needs an explicit retention/access review.

## 7. SQL, provisioning and rollout

Existing target container only: `nexora-postgres-r0-pilot-1`. Add three R1-owned schemas `r1_security`, `r1_definition`, `r1_runtime` to existing `nexora_r0_pilot` and separate `nexora_r0_pilot_test`; do not rerun/reset old one-shot tests or change historical rows. Fresh R0 parents needed for R1 test capacity scenarios may be appended through unchanged R0 Issue/Create APIs with NEW tokens and separate private test roots; record baseline row identities and new associations explicitly. Never re-execute the exhausted R0 test harness or insert fabricated accepted parents directly. New R1 tables reference parent IDs through owner operations, not a cross-context foreign key or copied authority. The only new R0-owned SQL entry point is `r0_runtime.r1_parent(bigint,bigint,text,bytea)`, implemented in the R1 schema source under the existing R0 Runtime owner: current authorized READ, exact namespace/project/parent filtering, immutable projection export and owner source locks. It grants EXECUTE only to the R1 Runtime NOLOGIN owner; no direct R0 table access or existing function-body change. Existing source-owner lock functions receive narrowly enumerated EXECUTE grants for that coordinator only. These additive grants are part of DDL review, not blanket schema access. New roles: three NOLOGIN owners and restricted LOGINs `nexora_r1m_admit`, `nexora_r1m_admin`, `nexora_r1m_test`; no R0 ownership, superuser, BYPASSRLS, CREATE, TEMP, role membership or direct table/sequence access. Exact CONNECT/TLS/HBA additions and new secrets require a reviewable provisioning manifest before execution. Existing R0 login rights remain unchanged.

The draft deliberately aborts before DDL; contains tables/constraints/append-only and revision guards, but no callable authorization procedures. The implementation must add parameterized operation entry points, fixed search_path, default and final PUBLIC revokes, least-privilege grants and actual role-boundary tests. SQL shape alone is not qualification. Operational DB apply follows successful isolated R1 tests and exact DDL/ACL/source review; no image rebuild/download or additional container is needed. Necessary dependencies/resources have owner category permission, but each actual addition still needs concrete purpose/qualification, never a speculative install.

Rollout: accept ADR-017 → implement behind disabled grants → isolated R1 tests → exact resource/model qualification → review current schema/ACL/body hashes → initialize distinct R1 custody → explicitly enable scoped policy/config → fresh admin session → one marker demonstration → stop listener, retain all resources/evidence. Do not rewrite R0 handoff/index; R1 gets its own evidence root with source/tool/resource identity and checksum index. No deployment, merge, main push, force-push or deletion. Local feature commits are covered by current Git permission after verification; remote feature publication waits for an exact reviewed branch/publication target in the implementation manifest.

## 8. Acceptance and verification plan (NOT RUN)

| ID | Required behavior and closing evidence |
| --- | --- |
| A01 | Actual kernel peer + separate policy; forged account, absent/disabled grant and foreign scope deny before model disclosure |
| A02 | R0 Created/CREATE/READ alone never dispatches; absent current assignment/instance/execution binding denies |
| A03 | Strict codec/canonical equality; same-token concurrency yields one child and <=1 actual POST; changed bytes conflict |
| A04 | Lost DB claim acknowledgement, process crash before/after send, restart and repeat Execute never send again; unknown preserved |
| A05 | Real SQL lock barriers demonstrate revoke-before-claim deny and claim-before-revoke ordering; no network I/O under SQL locks |
| A06 | Cancel before claim, during call and racing success; responsive control path, retained stop metadata and truthful effect state |
| A07 | Mandatory event/custody failure prevents acknowledgement/dispatch; older prefix, substituted store and missing checkpoint block |
| A08 | 11th claim/101st issue/metadata overflow deny without releasing unknown budget; historical authorized reads work at capacity |
| A09 | Model drift, redirect/proxy/replayed POST, oversized/invalid/truncated output, absent/negative usage and late response never succeed |
| A10 | All 5 exact live suitability fixtures pass once or activation remains blocked; coding-quality historical FAIL retained |
| A11 | Restricted DB roles cannot read/write tables, call admin entry points or bypass scope; actual function bodies and ACLs match source |
| A12 | Exact operational marker journey, four locales same identity, current READ revoke suppresses output; child lifecycle/projection valid |
| A13 | Historical R0 rows and existing schema/function definitions remain unchanged; only documented new test-parent associations and reviewed additive owner export/grants/HBA are allowed; no R0 test rerun |
| A14 | Focused unit/architecture/race → vet/build/full Go only for changed impact; real tests explicit and separate from mocked HTTP |

Expected commands after implementation: qualified offline Go toolchain, focused new owner/Runtime/inference/adapter/CLI tests, relevant -race, go vet/build, architecture tests, then full Go suite. Missing cache is BLOCKED, not permission for silent download. Live test names/settings are taken from the implemented harness; no invented executable command now. Capture source SHA/tree hash, exact command/exit, tool versions, fixture/resource IDs, PASS/FAIL/SKIP/NOT RUN. No native-speaker review or physical-power-loss guarantee is implied. No model/DB/application tests run for this draft.

## 9. Concrete acceptance requested

Accept ADR-017 and this exact R1-M1 protocol, including the separate owner-local synthetic-text custody disposition, dispatch-claim permission ordering with possible lost work, child Run linkage, five-fixture suitability restriction, conservative usage allowances and no automatic replay/recovery. Existing category permissions remain; exact new architecture acceptance is needed under Constitution §§3/9. If accepted, next action is implementation of A01–A09/A11 behind disabled grants using the finite allowlist, followed by qualification and the one-shot demonstration only when A10 passes.

## 10. Publication authorization — 2026-12-18

The owner explicitly requested committing/pushing the ready work and conditional PR merge if no issues are found. This permits publication of completed parent C38/R0 to `codex/c38-r0-operational` and its reviewed main PR, and draft publication of `codex/r1-m1-protocol` stacked on that parent (main after parent merge). Earlier no-merge/unspecified-target wording above is historical to the implementation batch; this is the concrete publication amendment. R1 remains incomplete and draft while its qualification and acceptance criteria are open. No deployment, automatic merge, direct main push, branch deletion, synthetic evidence promotion or operational gate closure is authorized.
