# ADR-015 — Verify local admission consistency before provisioning R0 authority

- Status: **PROPOSED — NOT ACCEPTED**.
- Date: 2026-11-27 (Asia/Tokyo).
- Baseline: remote main `d05442b5dbf10646e033233b5ab1b5ffdaa64f70`.
- Scope: concrete D5 protocol and a separate, non-operational PostgreSQL experiment.
- Authority: owner said to continue R0 work. ADR-014 explicitly reserves concrete protocol, schema/provisioning and security decisions for review before writes. This document prepares that review; it neither applies a schema nor authorizes a container/database operation.

## Context

ADR-014 accepted the bounded R0 direction. Its real macOS system-library peer
identity probe passed four checks. A separate Go/Darwin mechanism diagnostic
is retained outside the repository; it is not an admitted authentication adapter.
No NEXORA Run, source-owner registry or current permission service exists yet.

Read-only Docker inspection found a retained Linux ARM64 image:
`sha256:858bb5e98eed02eb8cafbcdc007f9a65d1b613972028944a8ec2133ccaf80d27`,
recorded by stopped historical PostgreSQL 17.11 containers. No running container
matched `name=nexora`. This is local identity/availability evidence, not current
security approval, operational persistence or permission to reuse old storage.
No historical container, secret or data will be changed or attached.

## Problem

R0 needs a demonstrable ordering between source revocation, request deduplication,
Run creation and mandatory evidence. Independent pre-checks followed by an
unprotected commit are insufficient. A shared server does not automatically create
cross-owner consistency or permit a Shared Kernel.

## Decision Drivers

- Preserve source-owner authority and public inward contracts.
- Make every accepted request/disposition/evidence association atomic.
- Deny unknown, stale, conflicting and cross-scope facts without fabricated absence.
- Demonstrate behavior under real PostgreSQL locks and role privileges.
- Keep this first experiment disconnected from model, browser and operational API.

## Considered Options and Alternatives Analysis

| Option | Assessment |
| --- | --- |
| Read owners, then write Runtime independently | Reject: revocation can race the acceptance gap |
| Shared mutable Runtime-owned copies of all source facts | Reject: transfers owner authority and breaks ADR-002/013 |
| Signed short-lived permits without acceptance-point enforcement | Defer: TTL alone does not establish current authority |
| Source-owned lock/resolution functions plus one explicitly coordinated local database transaction | Recommend for this limited same-store experiment; must pass tests and owner review before R0 admission |
| Distributed owners/2PC/leases | Defer: unnecessary scope and unreviewed new infrastructure |

## Decision — Proposed protocol

The local pilot may use an explicitly coordinated PostgreSQL transaction across
separately owned schemas. This is a concrete exception to assuming independent
source observations, not a claim of distributed atomicity. Each source owner
retains its own records, revisions, mutation rules and callable persistence API.
No database handle, transaction or repository crosses public Go domain APIs.
Only a private infrastructure coordinator controls the shared connection.

### Logical schema and responsibility proposal

| Owner/schema | Exact experiment relations and durable keys | Mutation/access boundary |
| --- | --- | --- |
| Identity/Security `r0_security` | `operators(operator_id PK, os_uid UNIQUE, revision, enabled)`; `grants(operator_id, workload_id, tenant_id, project_id composite PK, revision, enabled, action)` | Owner validates OS-account mapping and exact non-dispatching action; no UID from payload |
| Scope `r0_scope` | `projects(tenant_id, project_id composite PK, revision, enabled)` | No caller-defined tenant relationship or cross-scope lookup |
| Definition/Instance `r0_instance` | `instances(tenant_id, project_id, instance_id composite PK, config_revision, revision, enabled)` | No model/provider call or latest-revision substitution |
| Task/Assignment `r0_task` | `assignments(tenant_id, project_id, task_id, assignment_id composite PK, instance_id, assignment_revision, revision, enabled)` | Exact task/instance/assignment binding, no task-text authority |
| Runtime `r0_runtime` | `requests(tenant_id, producer_id, request_token composite PK, canonical_intent bytea, intent_sha256 bytea, disposition, run_id UNIQUE nullable)`; `runs(run_id PK, request binding UNIQUE, launch_projection, revision=1, state=Created)`; `evidence(event_id PK, request binding, kind, projection)`; `capacity(singleton PK, retained_requests, retained_payload_bytes)` | Only Runtime persists its disposition/Run/evidence; no raw source/model text or secrets |

These are proposed representations, not applied DDL. Identifier encodings,
checks/foreign keys and projection field minimization must be included in the
reviewed DDL before any operational schema. Do not alter existing Runtime JSON
rejection or treat this representation as D02 acceptance. A response-suppressed
commit remains Unknown to the caller until authorized reconciliation.

### Lock order and acceptance

1. Resolve the authenticated account to the provisioned operator/workload/scope;
   reject unknown identity before protected lookup. The experiment uses explicit
   synthetic fixtures only and does not claim this admission layer exists.
2. `BEGIN` at READ COMMITTED with `lock_timeout=2s`, `statement_timeout=5s` and
   `idle_in_transaction_session_timeout=5s`; application deadline 10s. No retry.
3. Call source-owned routines in the fixed order Security operator, Security grant,
   project, instance, assignment. Each selects the uniquely addressed current row
   `FOR SHARE`, then returns only permitted typed facts. Missing rows deny; no
   source insertion is inferred from absence. Revisions/enabled/relationships must
   match after locks are acquired, not only in an earlier cache read.
4. Hold those locks through acceptance. All participating owner updates/revocations
   take conflicting row locks through their own mutation routines. Source relations
   are not directly writable by the admission role. No predicate, range or external
   source eligibility fact may be introduced without a matching concurrency design.
5. Lock Runtime's capacity row `FOR UPDATE`; serialize token issuance/consumption
   and new admission for this bounded pilot. Resolve the same scoped token first:
   matching canonical bytes return original disposition; different bytes conflict.
   A hash match alone is insufficient. A missing preissued token rejects, never
   creates a replacement token automatically.
6. For a new accepted preissued request, verify all preconditions and capacity;
   insert immutable Run revision 1, update request disposition and insert required
   evidence plus capacity accounting in one transaction. A mandatory evidence
   failure rolls back all those writes. Never delete or overwrite accepted history.
7. Only acknowledged COMMIT confirms Created. Timeout/disconnection during commit
   returns Unknown until same-token lookup. Lookup still requires current scoped
   read permission but must not require old launch revisions to remain eligible:
   revoked creation eligibility does not erase accepted history or authorize replay.

Revocation committing before lock acquisition must deny the new admission.
Revocation attempting after a relevant shared lock waits until creation commits
or aborts, placing it later in the ordering. This limited ordering does not grant
future enqueue/execution permission or promise remote-owner consistency.

PostgreSQL documents shared row-lock conflicts, lock lifetime and READ COMMITTED
handling of concurrent updates. The above application/privilege protocol is a
proposal inferred from those mechanisms, not verified NEXORA behavior.

### SQL privilege controls

Each schema belongs to a distinct NOLOGIN owner role. The synthetic admission
role is NOLOGIN for the disconnected experiment; no application credential is
created. It receives only required schema USAGE and EXECUTE on narrow routines,
not source or Runtime table DML. Owner mutation routines are granted only to an
experiment administration role, never the admission role.

SECURITY DEFINER routines must use fully qualified objects, fixed trusted
`search_path`, no dynamic SQL or untrusted helper calls, and no PUBLIC EXECUTE.
Create/revoke/grant atomically before use. Test actual denied direct DML and
unapproved function access with the intended role; a privileged test connection
must not be misrepresented as production authentication. Bootstrap superuser,
Docker daemon and host-admin compromise are outside this experiment's boundary.

## Security Considerations

This experiment proves only database behavior and mechanism feasibility. It
cannot authenticate a human, authorize a tenant, admit a model or satisfy hostile
code isolation. No production role, real task, secret-bearing input, network tool,
repo mount, external destination or credential scope is permitted. Log synthetic
identifiers, ordering and error classes only; never secrets or model reasoning.

Current image/driver vulnerability qualification remains separate. The official
GO-2026-5932 record concerns OpenPGP; current Go dependency inspection found no
listed OpenPGP imports, but OPEN status was preserved. Neither that observation
nor an old image digest is blanket security clearance.

## Operational Considerations — Exact future provisioning boundary

For a separately approved disconnected experiment only:

- Create one fresh container `nexora-r0-d5-preflight` and one fresh named volume
  `nexora-r0-d5-preflight-data`; STOP if either name already exists. No old storage.
- Use only the retained image ID above, `--pull=never`, Linux ARM64. No download,
  tag resolution, package manager, additional image, image rebuild or upgrade.
- `--network=none`, no published ports, no Docker socket/host repo mounts, no
  application endpoint and no new Docker network. Connect with the image's local
  PostgreSQL client through `docker exec`, not a host TCP path.
- Run as the image's PostgreSQL OS user, read-only root filesystem,
  `--cap-drop=ALL`, `--security-opt=no-new-privileges`, 1 CPU, 512 MiB memory,
  128 PIDs, writable fresh data volume and bounded temporary filesystem. Verify
  volume ownership and initialization compatibility before starting PostgreSQL;
  STOP rather than adding privilege or modifying another volume.
- Initialize the new empty cluster with local peer auth and host auth rejection,
  listen on a private container Unix socket only. No password or login role for
  an application. No `trust` auth fallback. Verify server identity and effective
  network/resource/configuration boundaries before applying experiment DDL.
- Apply only the reviewed synthetic schemas/fixtures above inside this new cluster;
  these are technical test data, not operational Run acceptance or migration of
  NEXORA data. Run exactly the concurrency/failure/ACL tests below.
- Record evidence outside the repository. Stop the new container after the test;
  preserve container, volume, SQL and logs. No `--rm`, removal, volume prune,
  automatic rollback/deletion, restart policy or startup service.
- Disk quota is not established by ordinary named volumes. Report actual retained
  usage; no operational disk or durability guarantee may be claimed. Refuse this
  experiment if storage/resource controls cannot be established as specified.

## Verification and implementation slices

| Slice | Required actual verification | Scope limitation |
| --- | --- | --- |
| G1 macOS peer mechanism | Go obtains kernel UID/GID from a real Unix socket; closed descriptor denies; forged payload ignored | Diagnostic only, not trusted operator/delegation mapping |
| G2 disconnected PostgreSQL | Retained image identity; no network/ports; constrained process; local peer auth; no old data | New environment requires explicit provisioning approval |
| G3 role/schema boundary | Admission role cannot SELECT/DML owner tables directly or call mutation routines | Synthetic roles are not production identities |
| G4 source revocation races | Revocation-before-lock denies; lock-before-revocation orders revocation after commit/abort | Real database concurrency, not sleep-only assumptions |
| G5 acceptance consistency | Concurrent same token gives one Run; conflict rejects; failed evidence leaves no Run; capacity cannot overrun | Technical fixture outcome, not authoritative operational creation |
| G6 reconciliation | Suppressed acknowledgement retains one association; authorized lookup returns original history without redispatch | No absence proof from missing/restored history |

Future production Go implementation needs an exact file allowlist and review of
public owner contracts, infrastructure coordination, schema/roles, D1 mapping,
D6 custody and actual end-to-end tests. No widening of the existing architecture
allowlist occurs in this document. Do not implement a broad repository interface
or put domain policy into transport/SQL for convenience.

## Consequences

Positive: one finite experiment can falsify the proposed consistency mechanism
before building operational authority on it. Negative: same-database source owners
are deliberately coupled to this acceptance protocol; future extraction requires
redesign and cannot preserve these guarantees by assertion. Failure/limits remain
visible. No assurance of cross-user OS isolation or host compromise containment.

## Evolution / Exit Strategy

Owner acceptance of this concrete experiment is required before container,
volume, schema or role creation. A successful experiment is supporting evidence,
not closure of all O1–O5 or permission for R1. Any required privilege, network,
image, dependency or protocol change beyond this boundary stops the experiment.
No evidence/objects are deleted during exit; all historical findings remain.

## Development Constitution Compliance

This proposal does not amend ADR-014 or earlier Accepted records. D02 NOT
ACCEPTED; normative REVIEW ONLY; O1–O5 and GO-2026-5932 OPEN. Historical forensic
and PR29 P1 restrictions remain. No operational admission/dispatch/persistence,
model invocation, deployment, branch deletion or force push is authorized here.

## Related Decisions and authoritative mechanism sources

- [Constitution](../../DEVELOPMENT_CONSTITUTION.md)
- [ADR-002](ADR-002-architecture-style.md)
- [ADR-009](ADR-009-security-isolation.md)
- [ADR-011](ADR-011-observability-audit.md)
- [ADR-013](ADR-013-run-launch-attribution-creation-preconditions.md)
- [ADR-014](ADR-014-local-run-admission-pilot.md)
- [PostgreSQL 17 row locking](https://www.postgresql.org/docs/17/explicit-locking.html)
- [PostgreSQL 17 transaction isolation](https://www.postgresql.org/docs/17/transaction-iso.html)
- [PostgreSQL 17 function security](https://www.postgresql.org/docs/17/sql-createfunction.html)


## Subsequent execution evidence and next operational-topology decision

Recorded 2026-11-27 after PR #46 merged as
`484e174f73217ac5f97985743a18aac509a7f59a`. This appendix preserves the preceding
proposal and its historical SHA-256
`f17429b8bc0a7952381f397137a02e3c8be3afa16471d82d4cc7b0520a6bad2b`.
The bounded technical experiment was separately owner-authorized in conversation;
that is not acceptance of the complete operational protocol or closure of O1–O5.

The first standalone container initialized successfully, but its observer missed
stderr readiness and stopped it. Evidence/data were preserved. The owner then
approved management under project nexora: db-test reused only that initialized
experiment volume. Actual SQL/readiness/configuration and ten technical
ACL/concurrency/revocation/rollback/replay/counter checks passed; the test service
was subsequently stopped, preserving its data. No operational registry or Run
was established. Real connection-loss/crash/restore, full issuance and byte-limit
accounting, current authorization and owner-local custody remain unverified.

The merged Go libraries read kernel peer-account facts and compose two injected
owner observations. The sources in tests are fixtures; neither a real owner
registry nor an operational endpoint is installed. Public observations are not
permissions or authenticated principals. No historical gate changes status.

### Verified topology gap

The admitted peer mechanism supports only Darwin ARM64. The retained existing
app image runs Linux ARM64 and therefore cannot use this adapter as-is. Both
app and experimental db-test use network none; the database publishes no host
port. A host Darwin R0 service cannot simply reuse that isolated database as an
operational connection, and an existing health-only container is not an R0 API.
This is a concrete integration gap, not evidence that Linux or PostgreSQL cannot
support a future separately admitted implementation.

### Proposed next choice — not enacted

Prefer the already verified Darwin peer boundary for the first CLI pilot:

1. Run a bounded R0 process on the local Mac, listening only on its private Unix
   socket. Do not add an HTTP/public agent endpoint or invoke a model.
2. Keep the application/test services unchanged. Define an explicit new R0
   PostgreSQL profile within the same nexora project with a fresh separately
   approved data volume; do not promote the synthetic db-test registry/data into
   operational authority. Keep db-test stopped outside technical tests.
3. A host-to-database connection requires a separately reviewed loopback-only
   transport, server identity verification, secret delivery and least-privilege
   owner/runtime roles. No plaintext/trust/wildcard network fallback, credential
   provisioning, port publication or database creation is authorized by this
   proposal. Exact TLS/endpoint/role/schema parameters and current image/driver
   qualification must precede apply.
4. Provision operator/workload/organization/project records only through the
   explicitly reviewed administrative owner boundary. Do not infer human identity,
   membership, permission or real assignments from an OS UID, Git repository,
   conversation, test IDs or a model reply.
5. Keep the complete D5 acceptance protocol and real unknown-outcome/custody/
   retention tests as prerequisites. R0 still ends at Created; R1 is a later gate.

Alternative: implement and separately verify a Linux peer mechanism and its
client/host identity propagation, then review a container-native R0 topology.
Do not weaken fail-closed unsupported-platform behavior or claim Docker Desktop
identity forwarding without real-boundary evidence. This alternative changes
more verified boundaries and is not selected here.

Owner decision required: select the host-Darwin R0 direction or Linux-native
alternative and authorize the exact reviewed transport/provisioning contract
before deployment/schema/network changes. This draft does not authorize those
changes or automatically select a model. Operational activation remains blocked.
