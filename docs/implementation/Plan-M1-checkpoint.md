# Latest stop — Q2 Q01 PASS, Q02 FAIL/FROZEN; merge blocked

Owner-approved Q2 codec/prompt revision is implemented. New root only: Q01 passed
machine and independent semantic gates; Q02 failed schema. Q03–Q05/D01 not run.
Provider stopped normally, host keys unchanged, no DB/Docker change. PR61 remains
draft. Older Q1 FAIL and all historical text below are preserved.

# Current stop state — Plan-M1 accepted, qualification FAIL/FROZEN

Counter/preflight integration and reviewed implementation are retained. Q01 was
attempted once and failed; Q02–Q05 and D01 were not run. Provider is stopped.
P06/P07 remain unclosed: draft publication only, **merge blocked**. Historical
preparation status below is superseded by the owner's acceptance and the latest
qualification-stop section. No silent codec/prompt fix or replay is authorized.

# Plan-M1 preparation checkpoint

Status: **PREPARATION COMPLETE; independently design-reviewed, owner acceptance pending; ADR-019 Proposed, NOT Accepted**.
Approved objective: prepare ADR019, exact protocol, file allowlist, fixed prompt,
plan schema and five new qualification fixtures. No model call, DB/Docker action
or implementation activation. No commit/push/PR/merge authorized for preparation.

Branch `codex/plan-brief-m1`, baseline main
`16af998d93a0a1b3acad67d3a308bc1aad6f7b0c`. Separate worktree; older source,
branches and evidence preserved. Only nine preparation paths in the
[file allowlist](Plan-M1-file-allowlist.md) are changed/new.

## Concrete package

- [ADR-019](../adr/ADR-019-bounded-local-engineering-plan.md): native owner-local planning exception; no general Runtime/approval authority.
- [Contract](Plan-M1-contract.md): exact canonical Brief/prompt, input/context/output limits, fixed transport, permanent slots, crash/failure/effect matrix, offline plan envelope/UI, quality and publication gates.
- [Allowlist](Plan-M1-file-allowlist.md): preparation versus post-acceptance implementation paths.
- [Prompt](plan-m1/prompt.txt):1317 UTF-8bytes, fixed, no dynamic system policy.
- [Schema](plan-m1/plan.schema.json): strict plan fields; dynamic DAG/source-criterion validation explicitly additional.
- [Five fixtures](plan-m1/qualification-fixtures.json): UI, scope/coverage, ambiguity, multilingual and instruction-like data; explicit semantic rubric and hand-authored structural examples, not model results.

## Verified versus unknown

Document checks passed: JSON structure; all five Brief field/length/ID rules;
699–965 canonical Brief bytes and2016–2282 combined prompt bytes; examples match
schema constraints/DAG/full AC coverage; prompt<=1536 and Brief<=4096 limits.
Relative links/finite-path/private-data/diff checks and final design review are
recorded externally. These checks do not establish provider correctness or model
quality. Application tests, provider start, inference, qualification and real
demonstration are **NOT RUN** in this preparation.

Retained offline model metadata says qwen2 context_length32768. No live metadata
request made. New context8192/output2048 feasibility, byte-level tokenizer bound,
current qualified provider identity/advisory path and planning suitability remain
future fail-closed preflight/qualification gates. General model coding quality is
not established. Old R1 qualification is not reused as planning acceptance.

Local root/slots are a trusted-owner retention exception, not rollback/tamper
resistant authoritative custody. Unknown send, invalid plan or a failed semantic
rubric stops the batch; no silent repair/retry/model substitution.

## Exact next action / owner gate

Present exact ADR019/contract/allowlist/fixtures for owner acceptance. If accepted,
implement the enumerated files behind a disabled live gate, run injected/offline
boundary tests, establish artifact/tokenizer/context prerequisites, then only
under explicit operational permission run five qualification cases once and one
conditional fresh demonstration. Git publication/normal merge needs explicit
batch permission. No DB/Docker permission requested. No code/model work starts
merely because preparation is complete.

External packet `nexora-plan-m1-preparation` stores document checks, read-only
design review findings/resolution, exact hashes/source snapshot and handoff.

Design review found two protocol gaps: pre-slot failure persistence and exact semantic report binding. The contract now registers immutable attempts before preflight, freezes all later eligibility on failure, states the entirely-lost-write trust limitation, and defines exclusive/fsynced full-material-bound review ingestion. Final review disposition is retained externally.

Final independent read-only design review closed both findings and found no concrete blocker to presenting this Proposed package. Normal WAIT_REVIEW is explicitly separated from permanent failure freeze. This is not architecture acceptance, implementation verification or model qualification.

## Counter integration continuation checkpoint

SkyDive work and informational CODEX_HANDOFF_2026-12-21.md preserved. Its starting
source snapshot is retained in counter-integration/skydive-starting-state.tar.
V2 exact-count preflight and lazy production StartCounter/Count/Close integration
implemented; old v1 rawTokenizerBound is rejected. Fixed owned CPU helper,
private UDS peer PID, retained logs, metrics and cleanup-error visibility added.
Focused integrated Go/race gates passed before diagnostic. No DB/Docker action.

Diagnostic01 failed before helper start because the HOME0775 ancestor is rejected
by the existing strict private path guard; no guard or HOME permission was changed.
Diagnostic02 passed but its temporary detailed evidence was unavailable on resume;
its PASS log alone was not accepted as preflight evidence. Diagnostic03 therefore
repeated ONLY tokenizer/health/metrics, not generation or qualification. It passed:
exact Q01 raw prompt counted474 tokens; four evaluation counters were present
once and zero before/after; owned child stopped. Full raw records archived with
byte comparison in central counter-integration/diagnostic-03/retained immediately.
No qualification slots initialized or consumed; generation POST count remains0.

Remaining gate: independent review of actual diagnostic identity/CPU startup/source
parity/overhead evidence, then provision truthful v2 PASS records and fresh source/
acceptance identities. Do not start five qualifications merely on this diagnostic
PASS. Q01–Q05/D01, final browser journey, final review and PR merge remain pending.
Docker grouping is PLAN ONLY at central proposals/Docker-nexora-grouping-plan.md;
no resources changed. Current source remains uncommitted on codex/plan-brief-m1.

## Actual qualification stop — Q01 FAIL / batch FROZEN

Counter v2 integration, final focused race and vet passed. Reviewed counter-only
startup/parity evidence was provisioned with explicit trusted-official-artifact,
fixed-flags/source and zero-metric limits; no measured loaded-backend map claimed.
Source/tool/contract/prompt/schema/fixture identities were frozen and the native
batch initialized once. The owned0.40.24 provider was verified on127.0.0.1:11434,
cloud disabled, exact tags digest, no prior listener. Current scoped OSV review
retained the same nine matches; no CVE-free or patched claim.

Q01 sent exactly one generation request. Observed prompt474/output64 tokens,
done=true/stop, effect=response_observed. Primary failure: extra
prompt_eval_cached_count field is outside the accepted provider response keys.
The preserved root is FROZEN at provider; no terminal success or review PASS.
Independent additional offline assessment: response repeats literal `...` scaffold
and covers onlyAC-01, missingAC-02, so a codec-only fix would still fail quality.
No Q02–Q05 or D01 request occurred. Do not reset/retry/repair the root or reinterpret
counter diagnostic PASS as planning qualification. Provider stopped normally,
no forced kill, original host-key hashes unchanged. DB/Docker untouched.

P06 five-fixture gate and P07 real-demonstration gate remain OPEN/BLOCKED; merge
is not permitted for this failed batch. Ready implementation may be retained in
a draft PR with failure evidence, not relabelled as complete qualified delivery.

Next bounded decision: propose a fresh protocol/prompt revision accepting the
optional cached-count field only as a bounded nonnegative integer and avoiding
literal-placeholder echo, with exact reviewed input/framing/quality criteria.
Requires owner approval/new source+acceptance/root and fresh once-only qualification.
No model substitution, old slot reuse, silent prompt fix or further call is implied.

## Q2 observed result and next boundary

Optional prompt_eval_cached_count strict0..6144 and exact Qwen prefix/Brief/suffix
builder added; fixed template1251bytes, promptVersion2, no placeholder example.
Same builder is used for dispatch, retained material verification and diagnostic.
Only fixture promptVersion metadata changed; semantic rubrics/case content stayed.
Old Q1 source/root/rawFAIL remain immutable. Fresh source/acceptance/root initialized.

PASS: focused Go race/architecture, vet, non-live full Go suite (Live/Integration
excluded), TypeScript,53 focused frontend tests,133 full frontend tests, fixture
integrity and guarded build(2 native loads/1 expected denial). One TypeScript
narrowing issue/wrong-workdir correction was retained before finalPASS. Existing
renderer chunk warning remains. No new dependency or DB/Docker command.

Q2 Q01: exactly1POST, prompt437/output456 tokens, machinePASS/WAIT_REVIEW then
independent3/3 rubricPASS, exact report provisioned under coordinator lock+fsync.
Concrete reset and keyboard/focus work, bothACIDs, proposed-only disposition.
Q2 Q02: exactly1POST, prompt493/output617, response_observed, planFAIL/FROZEN.
S02/S03/S05/S06 acceptanceIDs=[] violates min1. Additional independent rubricFAIL:
no explicit filtered-row comparison, comma/quote/newline escaping roundtrip or
keyboard download test; deliverables too generic. No DB/upload/background scope
violation proved; backend role alone is not forbidden by this case. Raw response
and frozen root retained. No silent schema relaxation, prompt repair or retry.

P06/P07 remain unclosed; no conditional real demonstration/browser journey or merge.
Owned provider stopped with no forced kill and unchanged keys. Fresh-root archive,
source/tool hashes, all invocations/reviews and test logs are in central plan-m1-q2.
After two failed batches, reassess model suitability/structured-planning strategy
through a separately approved concrete batch; do not automatically run a third
prompt cycle or substitute/download a model. Source remains reviewable in draftPR61.
