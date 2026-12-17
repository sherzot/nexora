# ADR-016 — Bounded local R0 admission protocol

- Status: **ACCEPTED — C38 CREATED-ONLY SCOPE; ACTIVATION GATED**.
- Date: 2026-12-04 (Asia/Tokyo).
- Baseline: main `bd5dfee340f5b12b196d2eb2c669a3996cb120b1`.
- Scope: one local human-initiated, non-dispatching Created-only pilot.
- Authority: the owner approved C38 contract preparation and subsequently directed
  the contributor to select necessary inputs under repository rules and start.
  That direction authorizes this concrete decision package. It is not represented
  as prior acceptance of this newly written ADR or proof that operational gates
  have passed. No approval date, source-owner attestation or closure is invented.
- Rationale: combine verified mechanisms into one usable vertical slice without
  promoting synthetic fixtures, test helpers or model output into authority.

## Execution update — 2026-12-17 (not a new architecture acceptance)

The owner-directed first local C38 Created-only result was verified and the listener stopped. See the [operational guide](../../dev/nexora/README.r0-pilot.md) and current [owner record](../governance/C38-r0-pilot-owner-decision.md). Session, security and custody conditions remain binding; R1 is not activated. Historical acceptance/proposal/preflight text below is preserved.

## Explicit acceptance record

On2026-12-04 Asia/Tokyo the project owner stated: “ADR-016 va C38 execution
kontraktini qabul qilaman; belgilangan shartlar va chegaralar doirasida
implementatsiyaga ruxsat beraman.” This explicitly accepts the protocol and
scoped decisions below and authorizes implementation under the execution
contract. The reviewed proposed ADR SHA256 was `808f228817258e0114c4a0a08e99c978e80739cc253e7c3ab04daf468eea5016`.
Rationale: deliver one real owner-bound Created-only vertical slice after the
synthetic mechanisms, while keeping activation and all execution effects gated.
Earlier proposed wording is retained as historical context; this record does
not turn unexecuted checks into PASS or generally close O1–O5.

## Context

ADR-013 is Accepted and explicitly says O1–O5 block affected operational
implementation. ADR-014 accepts the R0 direction, conditionally, not concrete
provisioning or operational activation. C33 supplies read-only observations;
C34–C37 are synthetic conformance, not a production admission subsystem.
`localpeer.Read` establishes an OS account, not a human, executable identity,
workload permission or delegation. Runtime has pure values/partial attribution,
not an authoritative creation repository. The C37 checkpoint source is asserted
by tests and has no real authenticated administrative custody implementation.

The existing untracked ADR-015 draft and historical failures remain untouched.
Neither this ADR nor a hash-chain silently accepts that draft or resolves it.

## Problem

Real Created requires ratified source owners, trusted binding, action policy,
acceptance consistency, immutable history and disposition/evidence custody.
Conversation direction cannot substitute for these runtime checks. Repeating
more isolated models alone does not deliver the desired usable admission flow.

## Decision drivers

1. At most one accepted Run per purpose/tenant/producer/token identity.
2. Current authority and exact source revisions at the acceptance point.
3. Explicit unavailable/denied/conflicting/unknown/accepted distinctions.
4. No universal principal, Shared Kernel or transaction handle in owner APIs.
5. No operational effects beyond durable Created and authorized result lookup.
6. Preserve historical data, no automatic recovery or destructive rollback.

## Considered options

| Option | Decision |
| --- | --- |
| Call Runtime.Start from model console | Reject: no admission authority, wrong lifecycle/effect boundary |
| Rename r0conformance to production | Reject: synthetic sources/checkpoints and incomplete guarantees |
| Treat C33 sequential observations as current permission | Reject: neither action authorization nor atomic freshness |
| Separate owner contracts, private same-store coordinator, bounded CLI pilot | Selected proposal, subject to acceptance and verification below |
| Distributed source stores and coordination | Defer; not the bounded local pilot |

## Decision — proposed exact R0 exception

If explicitly Accepted, this ADR ratifies ONLY the pilot dispositions below.
It supersedes the blanket operational-implementation prohibition in ADR-013
section1/sections6 and Phase5 OPEN-gate wording ONLY for the exact R0 action
AFTER these scoped decisions are accepted. It does not waive verification or
close general O1–O5, D02, GO-2026-5932 or any queue/execution/Tool obligations.
No implementation or activation may rely on that exception while this ADR is
Proposed. Architecture acceptance and actual runtime readiness are separate.

The Delivery-Driven Engineering Policy operational prohibition remains binding
outside this accepted exception. Earlier source/history statements are retained
as history, not retroactively changed to PASS. Final C38 activation additionally
requires a recorded owner activation decision for the verified exact pilot.

### O1 — Runtime-owned request/disposition contract

Runtime issues 32 cryptographic bytes as token within a validated stable producer
namespace: purpose + trusted tenant + provisioned workload. Generation is not
part of logical request identity. Material intent binds exact project, instance,
configuration revision, task, assignment revision and fixed Created-only purpose.
Canonical versioned binary framing/full byte equality is authoritative, SHA256
is diagnostic content identity, never authorization. Unknown/duplicate JSON keys,
unsupported versions and caller authority fields reject at the transport edge.

Matching final delivery returns the original disposition/Run under current READ
permission. Changed material intent conflicts. Missing token never auto-issues.
Possible commit without acknowledged response is Unknown, never safe-to-retry
with a new token. Final rejection and accepted history are retained. No automatic
expiry/deletion/re-creation. Limit1000 retained pilot requests and64MiB owner
payload; refuse new creation at capacity, preserve authorized historical reads.

### O2 — concrete pilot owner boundaries

| Package/owner | Owns | Excludes |
| --- | --- | --- |
| r0security | Explicit account→operator/workload binding, action restrictions and admin eligibility | UID-derived default admin, executable attestation |
| r0scope | Organization/tenant/project membership and relationship revisions | Runtime launch decisions |
| r0definition | Exact instance/configuration relationship and eligibility | Runtime authority or model provider dispatch |
| r0assignment | Exact task/assignment/instance relationship and eligibility | Execution or task-text permission |
| Runtime | Creation identity, immutable Created record/projection, disposition | Source truth, credential issuance |
| private r0pilot infrastructure | Reviewed coordinated transaction and local evidence mechanics | New domain policy or universal repository |

These are proposed narrow R0 owner modules, not an assertion that they exist.
Public contracts expose immutable owner projections and operation-specific
validation; no SQL, repository/transaction handle or mutable entity crosses
owner APIs. The private coordinator implements the reviewed operation using
separate owner SQL entry points. Pure Runtime stays independent of platform,
pgx, filesystem, socket and provider imports. No r0conformance dependency enters
operational code. C33 records are neither copied nor promoted into grants.

### O3 — local acceptance protocol

The pilot uses one NEW PostgreSQL database with separate NOLOGIN schema owners,
not distributed atomicity. Private coordinator takes source locks in the fixed
order security binding/action policy, scope/project relationship, definition/
instance, task/assignment, then Runtime capacity and scoped request. Owner
mutation routines use conflicting locks and expected-revision CAS. Locks remain
through acceptance COMMIT/abort. Precommitted revocation denies new creation;
concurrent later revocation waits and is ordered after the acceptance attempt.

Only current permission, membership, relationship and pinned-source checks can
permit insertion. Required Approval or independent custody denies this pilot;
there is no implementation that satisfies those requirements. READ permission
is separately checked for historical lookup; creation revocation does not erase
history, bypass READ revocation or imply permission for execution.

Isolation READ COMMITTED, lock timeout2s, statement timeout5s, idle transaction
5s, whole operation10s. No automatic retry. Run/request/evidence/capacity write
atomically in one transaction with deferred association checks. Required evidence
failure aborts all acceptance writes. COMMIT acknowledgement alone is insufficient
if required local witness acknowledgement fails: caller sees Unknown/frozen.

### O4 — projection/privacy

Retain IDs and exact owner revisions for represented operator, actual provisioned
workload, organization/tenant/project, purpose, instance/configuration, task/
assignment, action-policy decision basis, decision/generation/evidence references,
request identity, canonical intent and Created attribution. Retain immutable
source revisions needed to interpret those references; separate current disabled
state from immutable historical content. No secrets, prompt, model output,
repository content or private reasoning. Historical correction is a separate
attributable supersession, never overwrite. No correction/delete API in C38.

The full existing Run/snapshot JSON contracts remain rejected (D02 unchanged).
A separately versioned creation-record projection is not a serialization waiver
for existing Run/snapshot types. Runtime's actual16-byte RunID format is used;
conformance32-byte synthetic Run IDs are not reused or relabelled.

### O5/D6 — local custody and restart

Propose owner-local durable acknowledgement ONLY for this non-dispatching class.
Owner must explicitly accept lack of independent custody, hostile same-UID/host
protection and coordinated DB+journal+checkpoint rollback detection. This grants
no exception for future tools, confidential workloads or model execution.

Actual admin eligibility is checked from the kernel peer plus current owner
policy, never JSON. Administrative decisions and consumption are scoped and
durable, with one writer, exact generation/revision/store identity and explicit
fresh decision on restart. A separately retained private checkpoint has exact
store/sequence/digest; do not derive expected head from the journal under test.
Admin-controlled checkpoint handling and its trust limitations must be implemented
and verified, not assumed from C37 fixtures. No bearer/CSRF token becomes Approval.

Same-token authorized investigation may append a missing outcome ONLY from an
existing identical prepare. No replacement Run, prepare reconstruction or silent
recovery. Missing/corrupt/stale checkpoint, witness mismatch, unknown write and
restore gap block admission. A new store/root cannot be an automatic fallback.
No live pilot restore, truncate, data promotion or automatic repair is included.

## Detailed design and source records

See the exact [execution contract](../implementation/C38-r0-pilot-execution-contract.md)
and [owner decision record](../governance/C38-r0-pilot-owner-decision.md).
Those proposed IDs are NEW pilot records selected under the owner's delegation,
not discovered facts about a human, company, existing tenant or real assignment.
All initial grants stay disabled until ratification and real-boundary checks.

## Alternatives analysis and consequences

The selected proposal has lower operational complexity than distributed sources
but couples availability/locking to one local DB. It preserves explicit source
ownership while requiring deeper SQL/privilege review. At most one created Run
is the pilot outcome; this is not an autonomous coding organization or an SLO.
Hash chains and private directories provide bounded local checks, not independent
custody or malicious-admin isolation. Capacity bounds are policy, not measurement.

## Security considerations

Unix kernel peer identity on Darwin ARM64; explicit separately provisioned
workload mapping; no executable/human attestation claim. Fresh isolated DB/roles,
TLS1.3 + dedicated CA + SCRAM channel binding. No generic DSN, external provider,
HTTP/browser admission, arbitrary SQL, shell runner or automatic startup. Secret
material only in new private external paths; no old key/password rotation.
Fixed-loopback Docker publication does not imply OS-level egress isolation.

## Security amendment implementation update

On2026-12-04 the owner approved the specific pgx5.13.0 qualification and minimal
module/test delta. The candidate was checksum/metadata reviewed and the new
omitted-authentication regression fails on the old pin and passes on the new.
The previous driver-preflight blocker below is retained as historical evidence,
not the current unremediated state. A later PostgreSQL17.11 image qualification
blocker is separately recorded in the execution contract; no image change,
provisioning or activation has occurred. Source implementation is partial, not
operational completion. All accepted normative requirements remain intact.

## Subsequent current security preflight

The owner-accepted architecture is not revoked, but execution qualification of
pinned pgx5.11.0 failed: upstream GHSA-95fj-3fxw-g62g affects its required auth/
channel-binding enforcement. No operational source/resource writes were made.
The approved no-dependency-change contract means a separate narrow security
amendment is required. Candidate5.13.0 is not installed/accepted by this record.
See execution contract for exact evidence and applicability limitations.

## Operational considerations

All actual image/driver, resource, TLS, privilege, file-boundary and current-policy
checks must pass immediately before provisioning/activation. Missing evidence
fails closed. No public deployment, unrelated services or historical stores are
changed. Local pilot is stopped outside its explicit inspection session; no
restart policy, launch agent, daemon registration or hidden background service.

## Evolution / exit strategy

Preserve all created records and evidence. Stop listeners/processes on failure;
retain new resources for investigation. Do not auto-delete, rollback or repair.
Queue/execution/model/Tool expansion requires a new reviewed owner decision.
Any distributed owner, custody-class or namespace change reopens this protocol.

## Development Constitution compliance

This is a concrete proposed architecture decision, not self-approved normative
acceptance. Source facts, implementation, verification, operational acceptance
and deployment are distinct. No operational code or resource changes are made by
preparing this record. Acceptance requires explicit human project-owner approval
with rationale; applicable approval/protection gates cannot be bypassed.

## Related decisions

ADR-001/002/003/005/009/010/011/012/013/014; Phase5 O1–O5; C33–C37.
Untracked ADR-015 remains unchanged. No historical blocked finding is resolved
merely by accepting this ADR.
