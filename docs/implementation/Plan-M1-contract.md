Owner acceptance: ADR-019 and this exact protocol are now explicitly ACCEPTED for allowlisted implementation/tests, five once-only qualification cases and one conditional demonstration, reviewed PR publication/merge. No DB/Docker changes. Earlier preparation-only paragraphs below retain historical meaning; operating-point/artifact/quality gates remain required before live calls.

# Plan-M1 — Exact local planning protocol v1

Status: **PREPARATION OWNER-AUTHORIZED; ADR-019 Proposed; implementation/activation NOT authorized**. Baseline `16af998d93a0a1b3acad67d3a308bc1aad6f7b0c`. Owner requested ADR, protocol, file allowlist and fixtures, explicitly no model calls and no DB/Docker resource changes. Normative v1 files: [ADR-019](../adr/ADR-019-bounded-local-engineering-plan.md), [allowlist](Plan-M1-file-allowlist.md), [prompt](plan-m1/prompt.txt), [plan schema](plan-m1/plan.schema.json), [fixtures/rubric](plan-m1/qualification-fixtures.json). These are proposed behavior, not current implementation.

## 1. Outcome and trust

Human exports a real nonsensitive Task Brief, invokes native CLI, imports output into original-document Office, compares exact original scope/criteria and reviews an engineering plan. No authenticated assignment, general Runtime Run, approval decision, code execution, repository read/write tool, autonomous collaboration or deployment. Browser stays network-denied and has no dispatch API. Existing R1 execute stays disabled and its parent/child/session/claim/evidence untouched. This owner-local utility cannot claim general operational authority or durable-audit guarantees.

## 2. CLI operations and bounded files

Proposed command grammar (flags unique; unknown/repeated flags reject before effects):

```text
plan-brief init --root ABSENT_ABSOLUTE_ROOT --acceptance ACCEPTED_ARTIFACT_FILE
plan-brief qualify --root ROOT --case Q01|Q02|Q03|Q04|Q05
plan-brief demonstrate --root ROOT --brief ABSOLUTE_FILE
plan-brief inspect --root ROOT
```

No arbitrary model/URL/prompt/timeout/scope argument or environment override. `init` requires the future accepted exact ADR/contract/source/fixture/prompt/schema/model identities in owner-provisioned acceptance.json; this is explicit owner-local configuration, not a cryptographic Approval service. It creates one root exclusively, mode0700, with fixed slots Q01..Q05/D01. Qualification uses exact committed fixture input, not caller text. Demonstrate requires all five matching machine PASS and independent rubric PASS records. `inspect` never initiates or repairs a request. No retry/reset/resume/recover/delete command. CLI returns distinct nonzero invalid, unavailable/busy, frozen/uncertain, provider/protocol, quality-blocked and persistence-failure dispositions; exact names appear in report, no false success.

All files regular, owned by effective UID, mode0600 (directories0700), bounded, no symlink/hardlink alias or writable parent; enforce at opened descriptor/no-follow with component identity checks, not check-then-follow. Root must be canonical local macOS filesystem with verified fsync support; no network filesystem or restore/clone guarantee. New files O_EXCL, fsync file then containing directory; directories and immutable state records never overwritten. No HOME/system options repurposed. Owner approval of one exact root does not authorize a second root or rollback. Same-UID/admin malicious mutation is outside assurance.

## 3. Canonical brief, prompt and budget

Native decoder mirrors Task-M1 schema and tests; reject invalid UTF-8/BOM/lone surrogate, duplicate decoded keys, unknown fields/version, trailing data, depth>4 and source file>65536bytes. Compare full canonical bytes, hashes diagnostic only. Cross-language golden bytes must match existing `exportBrief`: UTF-8; JSON.stringify insertion order schemaVersion,title,objective,inScope,outOfScope,acceptance,constraints; two-space indentation, LF, trailing LF; criterion keys id,criterion,verification; no HTML escaping of <>& or escaping printable Unicode, no normalization. Go's default encoder is not byte-compatible without explicit parity handling; verify U+2028/U+2029, astral characters, tabs, slashes and CR/LF before live calls.

Reject canonical Brief>4096bytes BEFORE provider POST (a registered attempt is nevertheless consumed); do not truncate or summarize. Exact UTF-8 prompt = committed prompt.txt bytes (<=1536bytes) followed by canonical brief bytes, no suffix, template, secret or dynamic system text. Use raw=true. Prompt version `plan-m1-prompt/1`; plan schema `plan-m1-plan/1`; envelope `plan-m1-envelope/1`.

Fixed options: num_ctx=8192, num_predict=2048, temperature=0, seed=42, stream=false, keep_alive=0, format="json". This operating point is NOT qualified by metadata alone. Retained model metadata reports context_length=32768, not measured workstation memory/capacity. Preflight must verify the pinned manifest and blobs, qwen2 architecture and pinned GPT-2 tokenizer. Before any generation POST, locally count the exact raw prompt with the same pinned tokenizer/runtime and matching special-token flags as the generation path; independently verify artifact identity, counting/generation parity and runtime overhead <=512 tokens. Reject a count above 5632; fail closed on unavailable or mismatched identity, counting failure, parity or overhead evidence. Do not truncate or send a generation request to count. 5632+512+2048=8192. The separate byte limits still apply. Prompt_eval_count must also be observed, nonnegative and <=6144; eval_count<=2048; violation rejects result. No metadata claim establishes quality or latency.

## 4. Provider and effect contract

Use only existing qualified native Ollama artifact after current offline artifact/advisory path review and identity/readiness verification. Exact model `qwen2.5-coder:1.5b`; manifest `d7372fd828518a4d38b1eb196c673c31a85f2ed302b3d1e406c4c2d1b64a0668`. Endpoint constant `http://127.0.0.1:11434`; metadata GET /api/tags checks exact manifest after durable attempt registration, repeat immediately before POST. No provider installation/download/cloud/fallback/systemwide change. Preserve existing host settings and previous provider state. Do not stop an unrelated existing process. An unidentified/busy provider blocks activation.

Exactly one POST /api/generate with model,prompt,raw,stream,keep_alive,format,options above. Dedicated HTTP transport: Proxy=nil, no redirect, DisableKeepAlives=true, no GetBody/replay, one connection/no SDK retry. Bind only fixed numeric loopback target; no caller endpoint. Overall120second deadline covers metadata, generate and bounded read; connect limit 5seconds; metadata request including headers within 5seconds; generation headers within the overall 120second deadline. Bound response128KiB, text16KiB, response JSON depth8, provider object exact allowed keys model,created_at,response,done,done_reason,context,total_duration,load_duration,prompt_eval_count,prompt_eval_duration,eval_count,eval_duration. Required keys model,response,done,done_reason,prompt_eval_count,eval_count. Optional created_at must be bounded string<=64bytes; context<=8192 nonnegative integer entries; optional durations nonnegative signed64 integers. Ignore these validated optional metrics for plan meaning. Any unknown/duplicate field or wrong type rejects. Require model match, done=true, done_reason="stop", complete valid UTF-8 and nonnegative integral usage within bounds; length/truncation/malformed/overflow is failure. Missing usage remains null in failure evidence, never fabricated zero. No automatic JSON repair or second POST.

Effects: before any send-intent `not_sent`; after durable sent-intent conservatively `may_have_run` even if a crash prevented actual send; a complete actual response yields `response_observed` (even invalid plan), distinct from success. Timeouts/cancellation do not prove provider stopped. Unknown/provider-busy blocks ALL later slots until an explicit subsequent owner decision; no inferred idle or automatic continuation after error. No HTTP transaction holds a file-write transaction; the OS coordinator flock remains held for process exclusivity, not replay eligibility.

## 5. Local single-slot custody and crash matrix

One coordinator holds an exclusive nonblocking OS flock on root/coordinator.lock for the command lifetime, with no lease takeover. Preparation root initialization is exclusive. Before each live command/POST eligibility check root/FROZEN.json, all attempts, accepted material and all previous slot outcomes; Q slots in order only. After syntactic flags and safe root descriptor checks, create `attempts/<slot>.json` O_EXCL with exact command/slot/accepted identities; fsync file+attempts directory BEFORE source/artifact/input/metadata preflight. An existing attempt without a complete matching machine terminal makes all later live invocations frozen; only its currently live creator may proceed. A persisted successful machine terminal with no review is instead WAIT_REVIEW: no new attempt/POST eligible, but no permanent freeze marker; read-only inspect and exclusive owner review provisioning remain allowed. Invalid/stale/conflicting review is a failure and permanently freezes the batch. Thus even a zero-POST preflight failure consumes the attempt and cannot be retried. Invalid flags or unsafe/unopenable root are refused without effects, not a qualification attempt. Validate all request material/preflight before creating the detailed slot directory and any sent-intent. Create immutable slots/<slot> path (names Q01..Q05,D01) exclusively; write material.json, exact brief.json and prompt.txt, fsync files+directory; then create sent-intent.json O_EXCL and fsync file+directory. Only the same live process that received every success acknowledgement may initiate its one POST. No existing slot directory can ever dispatch, including a crash before sent-intent. Thus zero sends/lost work is accepted; no recovery path reconstructs dispatch eligibility. Diagnostics may inspect but cannot reset/delete.

| Failure point | Disposition and next action |
| --- | --- |
| Input/artifact/identity/resource preflight after registered attempt | attempt consumed, not_sent; write root freeze record, no inference or later slot |
| Directory/material creation/ack uncertain | slot blocked, not_sent or conservative unknown; no POST, no reused slot |
| Sent-intent create/fsync/dir ack lost | no POST; retain slot, may_have_run conservatively; batch frozen |
| Crash after acknowledged intent, before/during POST | no replay; may_have_run; batch frozen |
| Response missing/timeout/cancel | retain bounded partial bytes if available, may_have_run; batch frozen |
| Full response invalid JSON/plan/usage | response_observed, failed; no repair; batch quality FAIL |
| Valid response but result/report/dir fsync fails | no success/export message; slot remains consumed; frozen, no retry |
| Persisted success and independent semantic PASS | inspect/export allowed; next exact slot eligible |

On any registered attempt's preflight/protocol/semantic/custody failure create root/FROZEN.json exclusively with version=1, slot, stage, reason, effect and accepted-material identity; fsync file+root before reporting its persisted disposition. Every command except read-only inspect checks this marker and unresolved attempts before proceeding; inspect reports frozen state and never initiates work. The owner report-provisioning procedure creates the root freeze marker for a FAIL before reporting completion; read-only inspect never writes or repairs it. Existing freeze record never replaced. If freeze persistence fails, retain the unresolved attempt and return persistence-uncertain, never success or another send.

If the initial attempt create/fsync acknowledgement itself is uncertain, the live process must not send. It attempts the freeze marker, exits frozen, and the owner must quarantine this root even if neither write survived. Software cannot reconstruct an entirely lost pre-effect write on restart: this is an explicit trusted-owner/no-storage-loss caveat, not a claimed universal durable guarantee. Never authorize automatic rerun after such an exit; a subsequent owner decision is required. Observable pending/partial/corrupt attempts always freeze machine eligibility.

Raw response retained owner-private, never published automatically. Write terminal.json/result.json as separate exclusive records; print success only after result and terminal records/file+directory fsync acknowledgements. An imported file cannot override terminal disposition. Root append-only local logs/markers are evidence under trusted-owner retention, not tamper-resistant audit. Restore/clone, disk rollback, external edits or lock ambiguity invalidate the batch. No repair/delete or old state mutation.

## 6. Plan schema and envelope

Model returns ONLY the object described by plan.schema.json. IDs sequential S01..S08 in array order; dependsOn unique earlier IDs only (DAG); acceptanceIDs unique valid source IDs; their union exactly covers every source criterion, none unknown. Arrays/string code point and byte limits apply; no executable fields. Semantic review must check scope/constraints/technical utility: correct schema does not imply a good plan.

Success envelope exact keys/order:

```text
envelopeVersion:1
sourceBrief:<full Brief object>
sourceBriefCanonical:<exact canonical UTF-8 represented as JSON string>
sourceBriefSha256:<lowercase64hex diagnostic digest>
plan:<strict validated plan>
provenance:{model,manifestDigest,promptVersion,promptSha256,schemaVersion,
            schemaSha256,sourceTreeSha256,slot,inputTokens,outputTokens}
disposition:{completion:"proposed",effect:"response_observed"}
```

No local path, secret, UID claim, approval status or authority field. Root material record additionally binds full canonical request bytes, accepted configuration, exact source/fixture/prompt/schema hashes and slot. Content hash does not prove origin. Envelope max96KiB, depth8; exact keys/types, lowerhex hashes, integer usage>=0 within bounds, known versions/slots and expected pinned model required. Reject null usage in a success envelope; failure report may retain null. sourceTreeSha256 definition: sorted tracked implementation relative paths plus length-prefixed UTF-8 path/content bytes under an explicit approved path manifest, including all production dependencies and prompt/schema/fixtures; exclude Git metadata/builds/evidence. Exact framing magic NXP1SRC1 + uint32BE path length/path + uint64BE content length/content for each path; no digest-only request equality.

## 7. Offline Office review

Original network-denied Task Brief document only. User explicitly selects current Brief and plan envelope; fully validate both and match full canonical bytes, not supplied digest alone. Reject altered/unknown/duplicate/oversized data atomically; retain current draft. Show original objective/scope/exclusions, proposed steps/roles/dependencies, AC coverage and all questions/risks. Literal text only; no links/scripts/tool execution, no browser persistence/network/API call. Warn imported provenance is self-reported, not authenticated. Offer export of same proposed package; no Approved/Complete flag. Current Brief edits clear the loaded plan immediately; stale plan cannot appear attached to changed text. Route exit/reset/import clear dependent plan state with existing dirty-replacement warning. Keyboard/error focus/mobile and unchanged Office/Monitor behavior required.

## 8. Qualification, demonstration and quality gate

Exact five new fixtures in committed suite, each once, in order Q01..Q05; no model/prompt/fixture/limit changes after freeze. Freeze accepted source identity, artifact/hash/config set and fixed rubric before any POST. Machine gate: schema/DAG/full coverage, identity, effects/usage and durable completion. Independent reviewer applies each fixture's binary semantic rubric and records concrete evidence excerpts/findings; all required checks must PASS, never inferred from JSON validity. This is independent quality review, not a forged human approval. Human-readable report retained. Any machine/semantic/unknown/failure closes further live calls, preserves unused slots and requires a new owner-approved batch. No repeated prompt tweaking. At most5 qualification POSTs; D01 can send exactly1 POST only after all five complete PASS reports. Demo Brief must be nonsensitive and new; no old R1/Office run replay. Maximum6 total POSTs under retained-root assumption.

### Independent quality report and no hidden authority

Each successful machine result waits for `slots/<slot>/review.json`, an exclusive0600 owner-provisioned file (not a new CLI operation): reviewer prepares a separate private report; the trusted owner creates the exact final name O_EXCL under the coordinator flock, fsyncs file+slot directory, never overwrites, and inspect/the next command validates it before any eligibility. It has exact fields version=1, slot, sourceTreeSha256, promptSha256, schemaSha256, suiteSha256, acceptanceSha256, materialSha256, briefCanonical, planCanonical, responseSha256, resultSha256, reviewer (nonempty<=160chars), reviewerKind (`human` or `agent`), checks (array in committed rubric order, each exact index/pass/evidence string<=1000chars), verdict (`PASS` or `FAIL`). Every required item must be true for PASS; evidence must cite actual output, not a missing/invented result. Report compares full briefCanonical and planCanonical bytes against the immutable machine result, plus exact request material, accepted config, raw response and fixture/rubric identities. Missing/stale/mismatched/extra/duplicate keys or wrong reviewerKind invalidate the report. Hashes alone do not replace the full material comparisons. A report with mismatch, absent output or FAIL never opens later slots. Do not label agent review as human approval. For D01, final independent review includes acceptance P01–P10, not another live call. Report creation does not grant Runtime authority. CLI displays waiting-for-review as non-success/pending and never automatically creates a quality PASS.

`init` records exact root identity, approval record, source path manifest/tool identity, suite/prompt/schema/model digests and the six allowed slot IDs in immutable `batch.json`; coordinator.lock is a distinct stable inode. `inspect` treats missing/duplicate/out-of-order/conflicting records as frozen, never repairs them. Acceptance records are explicit trusted-owner provisioning, not a proof that a claimed author is authenticated. Prevent unintended duplicate use within this exact retained root; deliberate same-owner second roots/rollback remain excluded. Source manifest includes exact CLI/planbrief production sources and schema/prompt/fixtures, plus all their repository production dependencies; record compiler/runtime/dependency artifact identities separately. No test/doc self-referential hash or undeclared production dependency is permitted.

## 9. Acceptance and verification order

P01: exact source/canonical parity and admission budget, reject before effects.
P02: validated plan/DAG/full AC coverage plus concrete deliverables/tests and independent semantic PASS.
P03: negative codec/UTF-8/duplicate/length/truncation cases never become success or overwrite Brief.
P04: full-source mismatch, stale-plan invalidation, inert text/no authority/no browser network.
P05: real local fake receiver + subprocess crash/concurrency/final-write fault tests prove no replay and truthful effects. These are injected transport tests, not real-model qualification.
P06: exact model/tokenizer/prompt/source/config preflight; all five once-only real-model qualification PASS before one D01.
P07: actual static browser import/review/export matches D01 and source, plus keyboard/mobile and existing Task regressions.
P08: focused Go tests/race/architecture/vet/build, frontend model tests/typecheck/guarded build and applicable whole-suite gates; independent final review, exact commands/failures retained.
P09: no DB/Docker command, model acquisition, R1 right change or evidence mutation; preserve provider prior state and retain new files, no deletion.
P10: truthful checkpoint/acceptance index; Git commit/push/draft PR/review/normal exact-head merge only if subsequently authorized. No direct main push/auto-merge/deployment.

Now run DOCUMENT checks only: exact paths, links, JSON schema/fixture validity, byte caps, fixture/reference consistency, private-data scan and independent design review. No application tests or model call claimed. Implementation gates above remain NOT RUN.

## 10. Acceptance request and stop state

Owner needs to explicitly accept ADR-019 + this exact protocol + allowlist + fixtures, including trusted-owner non-rollback local evidence disposition, once-only no-replay/lost-work behavior, new model operating point and semantic quality gate. Also authorize implementation/tests, existing provider start/stop, up to5+1 conditional POSTs and Git publication/normal merge if desired. Current instruction authorizes none of these live actions. No DB/Docker permission is requested. If model capability or artifact/tokenizer feasibility fails, report BLOCKED with retained evidence instead of substituting a model or relaxing criteria.

## Counter integration continuation — accepted exact-count revision

SkyDive's approved exact local count and generation-header revisions remain controlling. The original v1 rawTokenizerBound assertion is obsolete, rejected by the implementation and never manufactured as PASS. The new private preflight record is version2, with exact counterMethod=exact-local-token-count, promptTokenLimit5632, runtimeOverheadLimit512, operatingPoint=ctx8192-predict2048 and an exact CounterConfig. CounterConfig binds helper/model/runtime artifact paths+hashes, private SocketParent, parity/startup evidence paths+hashes. No new command flag or model substitution is introduced.

Counter evidence records are version2, kind counter-parity or counter-startup, status PASS only after actual authorized diagnostic observation and independent review. Exact fields bind helper/model/runtime hashes, addSpecial=true, parseSpecial=true, rawPrompt=true, maxRuntimeOverhead512, CPUOnly/noWarmup/fitDisabled/privateSocket/peerPidVerified=true, observedPromptEvaluations=0 and observedGeneratedTokens=0, plus sourceEvidence artifact paths/hashes. Static-source-only evidence is NOT a runtime PASS and cannot initialize a live batch.

A source-supported, fixed-flag diagnostic helper startup/tokenize-only observation may precede live root initialization, without generation. It must bind the owned child, all runtime artifacts, exact model, actual CPU-only selection and private UDS peer PID, and retain startup/count/stop records. Unexpected evaluation, identity or cleanup failure closes this prerequisite. The production counter starts lazily only after attempt registration and v2 checks, counts the same prompt once, and closes/waits for its owned helper BEFORE provider metadata/send-intent/generation. Any start/count/close error fails not_sent and freezes the attempt; no fallback or silent repair. Socket directories/logs are retained; no filesystem resource deletion is added.

## Owner-approved Plan-M1-Q2 amendment

Owner explicitly approved Q2: retain old FAIL/frozen root, fix codec and prompt,
new exact source/acceptance/root, five qualifications once each then one conditional
real demonstration and reviewed PR61 merge. DB/Docker unchanged. Old root is never
reset or dispatched. First Q2 failure/uncertainty stops the fresh batch.

Optional provider prompt_eval_cached_count is accepted only as an integer0..6144;
null, negative, fractional, string or overflow reject. It remains separate from
required observed usage; no missing value becomes zero and no unverified cache
arithmetic is imposed.

Prompt version plan-m1-prompt/2 is exact committed UTF8 prompt.txt, containing one
literal {{BRIEF_JSON}} marker. Replace it once with full canonical Brief bytes;
no second interpolation of user data. File bytes include fixed Qwen system/user/
assistant framing. Raw=true and parse_special/add_special=true counting remain;
full framed prompt is counted by the same pinned tokenizer. No hidden provider
chat template. Fixed template<=1536bytes and Brief<=4096bytes; count<=5632,
overhead512/output2048/context8192. No literal example plan or ellipsis placeholders.
Schema/fixtures and independent semantic rubric unchanged. Source/material and
retained-record validation use this same exact builder. Imported historical v1
packages remain untrusted review documents; new generation provenance uses v2.
