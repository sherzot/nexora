# R0 operational delivery contract — A1

Date: 2026-12-17 (Asia/Tokyo). Baseline: `fad66cbcd440c79a4f4f2f043b9266cb3acee4a2`.

Status: **A1 DOCUMENTATION AUTHORIZED; R0 OPERATIONAL ACCEPTANCE NOT ESTABLISHED**.
The [Development Constitution](../../DEVELOPMENT_CONSTITUTION.md), [architecture](../architecture/ARCHITECTURE.md), [principles](../architecture/principles.md), [Accepted ADRs](../adr/README.md) and [delivery policy](../governance/delivery-driven-engineering-policy.md) govern this contract.

## Authority and exact delivery scope

The project owner instructed in this conversation on 2026-12-17:

> A1 batch’ni taklif qilingan uchta hujjat doirasida tasdiqlayman. R0 delivery contract’ni tayyorla, ADR-013 indexini to‘g‘rila va scope havolasini yoz. Kod, dependency, DB va Git publication amallari bilan davom et.
>
> Men barchasiga ruxsat beraman!

This authorizes the three-file A1 delivery and explicitly permits continuing code, dependency, DB and Git publication work. The permission is retained; do not ask again merely for those categories. Concrete architecture, dependency/image qualification, named resource safety and verification conditions still apply. This instruction is not an approval of a newly invented protocol, acceptance of scanner findings, a runtime Approval, proof of an authenticated operator, or permission to overwrite unexpected work. Constitution sections 3 and 9 and ADR-014 D5/D6 remain binding.

A1 changes exactly:

1. This contract.
2. `docs/adr/README.md`: add the existing ADR-013 to navigation without changing its decision.
3. `AGENTS.md`: add a dated reference and distinguish historical scope from this instruction.

Use isolated branch `codex/a1-r0-delivery-contract` based on the verified baseline. Local commit and ordinary feature-branch push are covered by the explicit Git publication instruction after verification. No main push, merge, auto-merge, deployment, force push, deletion or modification of other worktrees is part of this delivery. No source, dependency or database changes are needed to complete A1.

## Evidence reconciliation: main and unpublished work are different

Remote main was checked with `git ls-remote origin refs/heads/main` before A1 and matches the 2026-12-16 audit baseline above. The original checkout remains at `e4508969b58c8d61aa8587728016db1daa91a303` on `feat/c15-mission-orchestration-preview`; it is not current main. Fetching main and creating an isolated worktree preserves it.

Main contains pure Runtime values, health-only HTTP, diagnostic model utilities, read-only registry observations and synthetic C34–C37 conformance. It contains no ADR-015/016 or operational C38 source. The [Phase 5](phase-05-run-admission-prerequisites.md), [ADR-013](../adr/ADR-013-run-launch-attribution-creation-preconditions.md) and [ADR-014](../adr/ADR-014-local-run-admission-pilot.md) still describe open operational gates.

**New local evidence:** `git worktree list` revealed dirty branch `codex/c38-r0-pilot-contract`, based on `bd5dfee340f5b12b196d2eb2c669a3996cb120b1`. Its uncommitted/untracked files contain a proposed ADR-015, an ADR-016 acceptance record, C38 execution contract, owner decision record, partial owner/application/Runtime/adapter code, schema draft and pgx amendment. These were inspected read-only. They are not merged-main evidence, not freshly verified code and not abandoned work to replace.

The earlier A0 assessment correctly reported no ADR-015 on main but did not inspect this worktree. Its implication that the concrete local protocol/owner decision was wholly unknown is refined by the following evidence. Reconcile and reuse the C38 work; do not create a duplicate owner model or ADR number.

| Local artifact, relative to that separate worktree | SHA-256 observed at A1 inspection | Meaning and limit |
| --- | --- | --- |
| `docs/adr/ADR-015-local-admission-consistency-preflight.md` | `da94bf3429725074e47761131cb21929642737a20072ac4952a456b32a1aab61` | Proposed, not Accepted. Preserve draft and historical experiment evidence. |
| `docs/adr/ADR-016-bounded-local-r0-admission-protocol.md` | `3eefb9421cd32679e456908f9270bb6c5f5e31828208704109af8b73cc47d296` | Local record states explicit owner acceptance on 2026-12-04; activation gated. Not present on main. |
| `docs/governance/C38-r0-pilot-owner-decision.md` | `3ccc59fee5021d53b822c6c5287cb1eac367ba56ee6f83d161ccc79e528ddb77` | Records owner ratification and later security amendments. Earlier proposed ledger remains historical. |
| `docs/implementation/C38-r0-pilot-execution-contract.md` | `ef10f33b084a4509e1b237c9e2bd2a6f9b3ebc467655fc249839bc14b334a4a0` | Concrete manifest, allowlist, partial implementation and recorded image-security blocker. Historical proposed text is not its latest status. |

These hashes identify inspected mutable files, not signatures or independent approval proof. The recorded quotation is: “ADR-016 va C38 execution kontraktini qabul qilaman; belgilangan shartlar va chegaralar doirasida implementatsiyaga ruxsat beraman.” A1 does not re-accept or silently supersede ADRs. Publication/integration of those records must preserve their rationale and explicit scope; until integrated, a clean main checkout cannot infer an operational exception from missing files.

The local records report a qualified pgx 5.13.0 amendment and partial implementation, followed by a PostgreSQL 17.12 image scan with unresolved findings. These are **recorded historical results, not rerun A1 checks**. Main still pins pgx 5.11.0. Do not revert the local amendment, copy it blindly or treat either graph as currently qualified. The exact image digest and qualification evidence are retained in C38; no alternative image is selected here.

## One operational outcome and exclusions

R0 outcome: one authenticated local CLI request, within one explicitly provisioned operator/workload/organization/tenant/project and exact Instance/configuration plus Task/assignment, yields one durable `Created` Run at revision 1, immutable attribution, request disposition and required evidence. A current-authorized same-token lookup returns the same association.

R0 does not queue, enter Running, call a model, execute code, dispatch a Tool/MCP operation or create a Workflow. Browser/Virtual Office integration, voice, production deployment and R1 are outside this outcome. Runtime IDs, role names, conversation permission and synthetic checkpoints never become runtime authority.

## Owner boundaries and public operations

Reuse the locally recorded C38 boundaries after reconciliation; names below describe that candidate, not new main packages.

| Owner | Authoritative responsibility | Operation-specific inward contract |
| --- | --- | --- |
| `r0security` | Kernel-account mapping to provisioned operator/workload; current CREATE, READ and admin restrictions | Resolve admitted account and evaluate the exact action; no caller identity or implicit admin. |
| `r0scope` | Organization/tenant/project membership and relationship revisions | Validate the exact operating scope before disclosure; no default tenant. |
| `r0definition` | Instance/configuration pin and current eligibility | Resolve immutable configuration revision and validate the requested relation. |
| `r0assignment` | Task/assignment/Instance relation and eligibility | Validate the exact assigned revision/purpose; task text is not permission. |
| Runtime | Request identity, canonical binding, Created record, attribution/disposition | Issue token, validate creation projection, return current-authorized disposition. |
| Admission application | Compose the above owner contracts and limits | Issue/Create/Lookup use cases; no policy in CLI/controller. |
| Private `r0pilot` adapter | Exact admitted SQL protocol, transport, local custody and recovery mechanics | Implements inward ports; no SQL/pgx/transaction/repository handles in public domain contracts. |

Pure Runtime remains independent of OS, DB and provider mechanisms. Operational modules must not import `internal/platform/r0conformance`; its fixed synthetic database, 32-byte synthetic Run IDs, fixture decisions and historical witness format cannot be promoted. Actual Runtime Run IDs use the existing 16-byte format. Owner records stay separately owned even within one PostgreSQL transaction; no implicit Shared Kernel.

## D1–D8 and O1–O5 disposition

| Gate | Concrete contract / reconciliation | Required proof before operational acceptance |
| --- | --- | --- |
| D1 | Darwin ARM64 private Unix socket; kernel peer before sensitive lookup; unsupported denies | Actual socket/account checks, forged payload, unsafe path/mode and unsupported-platform negatives. |
| D2 / O2 | Separate owners above; C38 exact selected scope, all grants initially disabled | Administrative provisioning and trusted source relationships; no existing office fixture or UID-only grant. |
| D3 / O1 | Runtime-issued 32-byte cryptographic token in purpose/tenant/stable-producer namespace; canonical versioned typed bytes plus SHA-256 and full byte equality | Exact issuance, duplicate/conflict, final rejection, replay/current READ and retained disposition tests. |
| D4 | Runtime-owned PostgreSQL state behind inward ports; distinct restricted roles | Qualified exact image/driver, TLS/SCRAM, DDL/role review and actual restricted boundary checks. |
| D5 / O3 | C38 local ADR-016 records the same-store owner-lock protocol below | Reconcile scoped acceptance, inspect actual implementation and verify owner mutation/revocation ordering at the real DB. |
| D6 / O5 | Local ADR-016 records owner-local DB plus witness/checkpoint custody for this non-dispatching class only | Real admin provenance, durable writes/checkpoint retention and exact acknowledgement; no independent/hostile-host custody claim. |
| D7 / O4 | Retain history; no expiry re-creation/deletion; refuse beyond 1,000 retained requests or 64 MiB owner payload | Exact accounting, immutable reference meaning, capacity and restore-gap refusal; no performance claim. |
| D8 | C38 named Created-only policy can say no domain Approval only for its exact action | Current exact policy; if missing, required Approval or independent custody is not satisfied, deny. |

General O1–O5 remain OPEN; local scoped ratification is neither universal closure nor fresh verification. D02 stays NOT ACCEPTED, normative obligations REVIEW ONLY and GO-2026-5932 OPEN until applicable evidence-backed disposition. Original forensic restrictions are not reconstructed or waived. PR #29's historical authorization finding has later reconciliation evidence; do not reclassify it as a fresh implementation defect or assert its thread resolved without checking.

## D5 consistency protocol and trade-offs

Compare three paths: (a) separate unlocked pre-checks then Runtime write is rejected because revocation can race; (b) leases/distributed stores would add unreviewed expiry/fencing/failure semantics; (c) the locally accepted C38 candidate uses narrow same-store coordination while source owners retain their own functions and mutations. Reuse (c), subject to reconciling its record and implementation. It couples extraction/availability to this local PostgreSQL boundary; moving an owner to another store reopens the protocol.

The C38 order is security binding/action policy → scope/project → definition/Instance → task/assignment → Runtime capacity → scoped request. Source-owned exact-row locks conflict with every participating mutation/revocation routine, held through COMMIT/abort. Recheck returned revisions, eligibility and relationships after locking. Source DML is unavailable to the admission role. Any additional eligibility predicate, bypass writer or mutable membership relation needs a corresponding lock/consistency analysis before use.

READ COMMITTED, 2-second lock timeout, 5-second statement/idle-transaction timeout and 10-second whole-operation deadline are the recorded candidate limits, not measured performance. No automatic retry. The acceptance linearization point is the acknowledged owner transaction committing Run, disposition, capacity and mandatory evidence, subject to required custody confirmation. If CREATE loses to a committed revocation, deny; if acceptance holds the required locks first, later revocation is ordered after that attempt. This orders only the participating records, not remote policy sources or future execution rights.

Matching accepted replay checks current READ independently of current CREATE and old source eligibility. It must return the immutable original association even if creation is subsequently disabled, provided READ remains permitted. If READ is revoked, deny without existence disclosure. Conflict never overwrites accepted history. Scope/session opening is not a reusable permission; actual use checks current policy.

## Request, canonical intent and recovery

The reconciled wire contract must pin operation (Issue/Create/Lookup), version, exact task/configuration references, bounded token representation and 16 KiB request cap. Reject unknown/duplicate JSON keys, invalid UTF-8, oversized/trailing input, authority/endpoint/SQL fields, unsupported versions and noncanonical typed values. Do not reuse synthetic encoding magic as the operational protocol without inspecting and reviewing the local operational codec.

Material identity is purpose + trusted tenant + admitted stable producer + issued token. Bind project, represented operator, pinned Instance/configuration and Task/assignment, limits and material policy basis. Actual authenticated workload/attempt observations are recorded separately; a retry cannot impersonate a changed principal or alter material bytes. Locale never changes identity, canonical bytes, digest or scope. Full byte equality is required even when digests match. Unknown or missing issued token never auto-issues a replacement.

Distinguish invalid input, unresolved source, denied policy, required Approval unusable, dependency unavailable, final rejected, conflicting, confirmed Created and Unknown. Confirmed Created requires all required acknowledgements. Commit/required-custody response loss freezes mutations and reports Unknown; same-token investigation requires current READ and retained identical prepare. Do not reconstruct missing prepare, replay under a new token, infer absence from an old restore, or invent a Run ID.

Restart begins closed with fresh generation/explicit authenticated admin decision and durable replay protection. Checkpoint expectation comes from the admitted custody path, not the journal being checked. Missing/stale/corrupt checkpoint, store mismatch, unknown fsync or rollback gap blocks mutation. A successful hash chain cannot detect coordinated DB/journal/checkpoint rollback by a privileged same-host actor. No silent repair, overwrite, resource recreation or cleanup.

## Historical projection, privacy, limits and locale

| Retained fact | Source and purpose | Retention boundary |
| --- | --- | --- |
| Operator/workload, organization/tenant/project and exact revisions | Security/scope; explain who acted in what scope | Minimal owner refs/projections with historical meaning; no password, raw credential or inferred legal identity. |
| Instance/configuration and Task/assignment revisions | Their owners; preserve exact launch binding | Immutable historical revisions or permitted bounded projections, never mutable latest-only URLs. |
| Canonical bytes/digest, request/Run binding, policy/Approval disposition | Runtime plus current policy/Approval owners | Preserve matching/conflicting/final outcomes; digest alone cannot restore lost meaning. |
| Decision/generation, ordering, evidence and custody receipts | Runtime/admin/custodian | Append correction links; no rewriting/deleting history or storing private reasoning. |
| Payload counters and limits | Runtime capacity owner | Count issuance and retained rejection/evidence as defined by reviewed codec/DDL, serialize accounting before mutation, refuse overflow. |

Accounting must define which encoded owner bytes are counted; PostgreSQL physical disk/WAL/index overhead is not the 64 MiB policy measure. Preserve historical reads at capacity if authorized. No raw prompt/audio/repository content is needed for R0. No universal retention/legal compliance claim; unresolved personal-data policy is a blocker for its affected fields.

Every released R0 CLI status/error/help must have UZ/EN/JA/RU presentation coverage with stable machine codes. Validate missing keys and locale independence; do not label a partial translation 100%. Voice, browser sessions and Continue/Restart implementation remain later scope, with canonical IDs/intent preserved when added.

## Resource and security preflight

Reuse the exact C38 manifest only after reconciliation and current qualification: new `postgres-r0-pilot` service, `nexora_r0_pilot_data` volume, `nexora_r0_pilot_host` network, actual DB `nexora_r0_pilot` and separate fault-test DB `nexora_r0_pilot_test`. Name collision stops provisioning. No existing C33–C37 storage, credentials, data, checkpoints or services are migrated, attached, recreated or deleted.

Five separate NOLOGIN schema owners; restricted admission/admin/test logins; no owner membership, superuser, bypass-RLS, table DML, CREATE or TEMP. SECURITY DEFINER functions require qualified names, trusted fixed search_path, no PUBLIC EXECUTE and narrow grants. Domain owners determine invariants; functions enforce admitted storage contracts, not a universal policy engine. Actual ACL tests run as the restricted roles, not superuser.

Only reviewed loopback host-port publication, dedicated CA/IP SAN, TLS 1.3, SCRAM channel binding, bounded request/connection limits, no ambient libpq configuration or trust/plaintext fallback. Exact port and HBA peer are observed during safe bootstrap, not guessed. New secrets stay in private canonical external paths, never in this contract, Git, prompts or logs. Ordinary Docker bridge networking is not proof of egress isolation or hostile-code containment.

The local C38 record reports image integrity success and unresolved scanner findings including `gosu`; no affected-function exploitability is established here. Next security work must reproduce the image identity/evidence, assess actual entrypoint/function reachability and required mitigations, then record an evidence-backed qualification or a reviewable exact replacement. Broad action permission does not supply a risk waiver. Do not start the DB while qualification is blocked. GO-2026-5932 requires separate exact dependency/package reachability disposition; no conclusion follows merely from go.sum or the local pgx amendment.

## Implementation continuation and file boundary

The existing C38 dirty worktree is the continuation candidate. Preserve and inventory it, reconcile its current contents against main in an isolated integration branch, and inspect/test before publication; do not reset, stash, rebase, cherry-pick uncommitted work, overwrite it or initialize duplicate packages. A1 publishes none of that source or its untracked ADRs.

The inherited C38 candidate allowlist is finite:

```text
internal/r0security/{policy.go,policy_test.go}
internal/r0scope/{scope.go,scope_test.go}
internal/r0definition/{definition.go,definition_test.go}
internal/r0assignment/{assignment.go,assignment_test.go}
internal/runtime/{creation.go,creation_test.go}
internal/admission/{service.go,service_test.go}
internal/platform/r0pilot/{config.go,config_test.go,transport.go,transport_test.go,codec.go,codec_test.go,storage.go,storage_test.go,sources.go,sources_test.go,custody.go,custody_test.go,admin.go,admin_test.go,integration_test.go}
cmd/r0-pilot/{main.go,main_test.go,README.md}
cmd/r0-admin/{main.go,main_test.go,README.md}
internal/architecture/dependencies_test.go
dev/nexora/{compose.r0-pilot.yaml,r0-pilot-schema.sql,r0-pilot-bootstrap.py,README.r0-pilot.md}
```

Brace entries enumerate exact files, not arbitrary globs. Reconcile the recorded pgx amendment in `go.mod`, `go.sum` and `internal/platform/postgrescheck/tlscheck_test.go`; do not perform unrelated upgrades. C38 governance records ADR-015/016, owner decision and execution contract require preserved integration history; they are separate from this three-file A1 publication. New import edges must be explicit and inward; no blanket architecture allowlist or disabled tests. Keep the existing health executable, legacy Run JSON rejection, frontend and conformance mechanisms unchanged.

Proceed on already granted action permission where concrete ratified scope and checks permit. Stop only the affected portion for security qualification failure, unresolved architecture/ownership, overlapping unexpected edits or unnamed consequential targets. Completing independent document/review work does not require repeatedly requesting the same category permission.

## Requirement-to-test and release evidence

FR/TC identifiers below refer to the owner's 2026-12-17 master specification, an external planning input not committed by A1. Descriptions are embedded so this contract remains usable without that file. These are planned checks, not execution results.

| Requirement | Planned scenarios | Actual boundary and closing evidence |
| --- | --- | --- |
| FR-001–002,043: trusted caller/scope | TC-001–003,058 | Real Darwin socket peer, restricted source/admin identities, cross-scope/unsupported denial without existence leak. |
| FR-003–004: token, bytes, Created | TC-004–007 | Strict codec/unit/fuzz plus real DB concurrent same-token, changed-byte conflict, mandatory evidence rollback, exactly one immutable Run association. |
| FR-005,029–030,047: current policy/review | TC-008–009,039–040,062 | DB barriers demonstrate revoke-before/after lock order; CREATE vs READ, stale policy/admin decision and required Approval denial. |
| FR-006,044: Unknown/recovery | TC-010–011,059 | Actual lost-ack transport cases plus explicit injected cases labelled separately; same-token authorized lookup, process restart, checkpoint/restore gap refusal. No actual-pilot restore. |
| FR-007: lifecycle and attribution | TC-012 | Existing pure tests plus creation projection/revision checks; no implicit queue, Running or serialization waiver. |
| FR-037,045: presentation/privacy | TC-051–052,060 | Four-locale CLI key/help/error coverage; stable IDs/bytes, secret-free output/evidence. No voice claim. |
| FR-049: reproducibility/release | TC-064–065 | Qualified exact toolchain/dependency/image, narrow import graph, exact diff/SHA, scope preservation and recovery plan. |

Candidate offline Go verification after source integration: focused owner/admission/adapter tests, `go test -count=1 ./...`, relevant `go test -race -count=1` packages, `go vet ./...`, `go build ./...` and architecture checks. Set `GOTOOLCHAIN=local`, `GOPROXY=off`, `GOSUMDB=off` only in an already qualified complete cache; missing artifacts are NOT RUN/BLOCKED, not an invitation to silently fetch. Security qualification/download work uses its own explicit reviewed graph rather than weakening verification. Never rerun exhausted one-shot C34/C35 fixtures.

Real integration resource/settings paths and executable test names must be taken from the reconciled implemented harness before execution, not invented now. Test DB only: failed fixtures/evidence retained; no DROP/TRUNCATE or restore over existing data. Capture exact command, source SHA/tree digest, tool versions, test/resource identity, PASS/FAIL/SKIP/NOT RUN and evidence path. Logs, unit mocks and source counts are not actual-boundary proof. Main's zero GitHub checks cannot be called CI PASS.

R0 acceptance requires all required real-boundary evidence, current source/admin/custody policy, qualified resources and the exact verified pilot activation decision recorded by C38. New grants start disabled. Demonstrate one Created plus identical authorized lookup; preserve evidence and stop the pilot outside inspection. R1 remains closed until a separately admitted model/config, quality, authority, budget, timeout/cancel and usage contract is satisfied.

## A1 verification and completion boundary

A1 verification consists of exact three-file/no-deletion diff, relative-link checks, ADR-013 index status against its source, preservation of historical AGENTS text and Accepted ADR bodies, D1–D8/O1–O5 and FR/TC coverage, explicit local-versus-main evidence, and before/after preservation of inspected C38 files. Publish only the verified A1 feature branch. Application tests, dependency installation, SQL application and live DB/model/peer tests are not relevant to this documentation-only diff and are not claimed.

A1 can finish with this reviewable, evidence-linked continuation contract while R0 remains incomplete. The current actionable continuation is C38 source/security reconciliation, especially the recorded image qualification blocker, not asking the owner to accept an already recorded ADR again. General gates and any unresolved factual uncertainty remain visible. This contract grants no new architecture acceptance by its own existence.
