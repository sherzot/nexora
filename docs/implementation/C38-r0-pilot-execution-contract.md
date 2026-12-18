# Verified C38 local outcome — 2026-12-17 Asia/Tokyo

Current execution state: one actual Created-only pilot was verified, then its listener stopped with all evidence retained. Run `run_14c151d52fbc75f8d232685c7ca5903e`, revision1; actual DB has one request, one Run and one mandatory evidence. Four-locale authorized lookup and repeated Create returned the identical association. No queue/model/Tool/Execution/Workflow dispatch occurred. See [the operational guide](../../dev/nexora/README.r0-pilot.md) for exact controls, checks, failures and remaining limits. The current owner's explicit C38-to-operational-result direction authorized the conditional local activation after verification; it is not a fabricated human runtime Approval or general gate closure.

The current exact image is `postgres@sha256:1d6abd16ad973dafeeb84abca29efe4eb195656139832eb2b968452a092c9d71`. Unsuppressed Scout scan retains145 findings/exit2; qualification is confined to the documented direct-nonroot Created-only input/process boundary, not image-wide vulnerability acceptance. GSS negotiation remains present; only TLS1.3/SCRAM is admitted for clients. No independent custody or hostile same-UID/host guarantee is claimed. The new logical-restore test database `nexora_r0_pilot_restore_test_20261217` was created only as a fresh isolated test target; no existing DB was restored over or deleted. All previous resources and failed fixtures remain.

Security compiler amendment under the owner's continuation/dependency permission: module minimum is now Go1.27.5, matching the qualified compiler, alongside pgx5.13.0. A comparison scan at Go1.27.1 produced symbol-level findings in JSON, TLS, x509 and os.Root paths (including fixes through1.27.5); a zero JSON-mode tool exit was NOT treated as absence of findings. The Go1.27.5 graph scan had zero findings. The module minimum prevents unqualified older builds; no language/topology change or unrelated dependency upgrade is made.

Store identity and scoped inventory continuity are enforced in the private adapter/owner SQL. Current source function bodies and ACLs were compared against the live pilot before activation. PUBLIC EXECUTE on late-created trigger helpers was corrected using owner-global default revokes and final explicit revokes. All historical/proposed/preflight paragraphs below remain historical evidence; they are not the current execution state and are not retroactively relabelled PASS. General O1–O5, D02 and historical GO-2026-5932 records keep their existing statuses; scoped import/reachability evidence is recorded separately.

# PostgreSQL image acquisition amendment — 2026-12-04 Asia/Tokyo

The project owner explicitly authorized acquisition and security qualification of
PostgreSQL17.12 ARM64 for NEW C38 resources only. Approved immutable reference:
`docker.io/library/postgres@sha256:e6bb6bb75193a073127c65d9b002789653507ef3db1dff4242c5a9a17cf3ed40`.
This authorizes qualification, not blanket vulnerability acceptance, provisioning,
DB initialization, activation, Git publication or changes to historical resources.

Acquisition completed with exit0. Independent data-only inspection of docker-save
bytes verified the approved manifest, config digest
`sha256:47b5f34bd8b21f6dc6afa82290109bf47a83cbbad692d1a819828140acee02da`,
all13 compressed layer hashes and all13 uncompressed rootfs diff IDs. The image
metadata and installed dpkg record agree on linux/arm64 and PostgreSQL
17.12-1.pgdg13+1; base distribution is Debian13.8. No image code was executed.

Docker Scout1.28.0 `cves --exit-code` completed with exit2 and125 matches across
25 vulnerable packages:4 CRITICAL,30 HIGH,34 MEDIUM,56 LOW,1 UNSPECIFIED.
All34 CRITICAL/HIGH matches identify Go stdlib1.24.6 in `/usr/local/bin/gosu`;
static binary bytes independently contain go1.24.6. The root entrypoint branch
invokes gosu, but affected-function reachability/exploitability is NOT VERIFIED.
63 matches carry a fixed-version field; this is not evidence all fixes are
available in the selected distribution. No match was suppressed or accepted.
The two PostgreSQL-specific advisories that prompted this amendment list17.12
as fixed; that does not establish whole-image freedom from vulnerabilities.

**Artifact integrity PASS; provisioning qualification BLOCKED pending evidence-
based disposition of the scanner findings.** No container/DB/network/volume was
created or started; existing11 containers,7 volumes and8 networks retained the
same compared identities/configuration/state. No old data was modified or deleted.
The image was retained locally and a checksummed external evidence packet was
created. Signed build provenance, live TLS/SCRAM, DDL and operational admission
remain NOT VERIFIED by this image-only inspection. All historical outcomes below
are preserved, not retroactively changed.

An initial inspector assertion incorrectly compared Docker containerd image.Id
with the config digest. It failed before scanning and is retained in evidence.
The observed ID/descriptor equals the approved manifest digest; independently
hashing actual saved config/layer bytes verified the distinct config identity.
No approved pin or integrity requirement was relaxed, and no pull was repeated.

# Security amendment execution — 2026-12-04

The owner replied “Hammasini tasdiqlayman!” to the explicit pgx5.13.0 security
qualification/module-delta/regression amendment. That authorizes ONLY this
security scope in addition to C38, not an unknown image upgrade or activation.

The pgx5.13.0 ZIP/module metadata passed Go's sum.golang.org verification in a
NEW external module cache. Module h1:Hl08k64maU0nrRyVUEbwCnK6/gT0EhMrtAqBHz9/gA4=;
GoMod h1:u2Fi6no03HCSBYE+ZVdLxbwdu3xyi2vU+K/YNJioSds=.
Source origin matches official tag commit1e38d71d74e94fd3b35cbe5b3415109a870d5b91.
Archive paths/entry types/size and MIT license were inspected as data. No install
or generate scripts were run. Existing reachable dependencies remain pgpassfile
1.0.0, pgservicefile fixed pseudo-version, x/text0.42.0. Full selected module graph
also changes unused puddle/v2 from2.2.2 to2.2.3; only metadata was acquired for that
selection, no puddle archive or pool import. No new reachable module is introduced.

Minimal source amendment: go.mod pgx pin, two new go.sum entries (old sums retained),
and internal/platform/postgrescheck/tlscheck_test.go. The certificate-valid rogue
server regression FAILED on5.11.0 (omitted authentication and binding-only cases)
and PASSED on5.13.0 for all3 cases. Baseline full Go/race/vet/build passed on the
candidate before C38 source work; this does not certify current live SCRAM/DB
operation or rerun historical one-shot C34/C35 fixtures.

C38 independent owner values, Runtime creation projection, application checks,
strict request codec, private versioned launch-projection codec and separate-role
private TLS configuration have been implemented locally with tests. A SQL draft
now exists at dev/nexora/r0-pilot-schema.sql; it has NOT been parsed or executed
on PostgreSQL and is not a verified migration. The gate integration, transaction/
storage adapter, admin/custody, CLI and provisioning paths are NOT implemented yet. No Created
pilot, server or resource was activated. The historical test evidence is not
substituted for C38 actual-boundary verification; see current run evidence.

## New image preflight blocker — provisioning STOP

The retained pinned image metadata reports PG_VERSION17.11-1.pgdg12+2. Official
PostgreSQL security records identify versions before17.12 as affected by e.g.
[CVE-2026-120151](https://www.postgresql.org/support/security/CVE-2026-120151/)
(object-creator PL/pgSQL record type confusion, CVSS8.8) and
[CVE-2026-120152](https://www.postgresql.org/support/security/CVE-2026-120152/)
(module-loading/settings use-after-free). Application exploitability is NOT
claimed; current image qualification has not passed and no new resource is made.

A fixed17.12 image candidate was resolved from official library/postgres registry
metadata over verified TLS without redirects/retries/proxy or layer downloads:

- Index digest sha256:97fb53376be3e4fb1a8a61421daa69dcc3bf2fa39bda3259f5245f9a455af1a9
- Linux ARM64 manifest sha256:e6bb6bb75193a073127c65d9b002789653507ef3db1dff4242c5a9a17cf3ed40
- Config descriptor sha256:47b5f34bd8b21f6dc6afa82290109bf47a83cbbad692d1a819828140acee02da

These hashes verify metadata identity, NOT installed layer/binary identity,
complete OS-vulnerability disposition or a signed-build guarantee. No image was
pulled/executed. The accepted resource manifest pins the old exact digest and
pull_policy never; the pgx-only amendment does not authorize a different image.
A narrow image-qualification amendment is required before acquisition/provisioning.
Only NEW C38 resources may use a subsequently approved replacement. Existing
17.11 containers, volumes and data must remain untouched; no in-place upgrade,
recreate, prune, deletion or automatic rollback is permitted.

The earlier BLOCKED driver preflight below is preserved as historical evidence;
the pgx blocker is remediated locally, while image provisioning is currently BLOCKED.

# Security preflight outcome — 2026-12-04

Implementation is owner-authorized but **BLOCKED on pinned-driver qualification**.
No operational source, image/container/network/volume/DB/credential was created.
The exact unchanged pin in go.mod is pgx/v5 v5.11.0. Official upstream advisories:

- [GHSA-95fj-3fxw-g62g](https://github.com/jackc/pgx/security/advisories/GHSA-95fj-3fxw-g62g),
  HIGH: require_auth/channel_binding enforcement can be skipped when a server
  omits AuthenticationOk; affected >=5.9.0,<5.12.0, patched5.12.0. The pinned
  version falls in range and this directly concerns a required C38 boundary.
- [GHSA-j38q-h3ph-jjpq](https://github.com/jackc/pgx/security/advisories/GHSA-j38q-h3ph-jjpq),
  HIGH: simple-protocol batch SQL injection, affected >=5.0.0,<5.12.0. Dependency
  range applies; exploitability of a particular NEXORA query is NOT asserted.
- [GHSA-w9rp-vfrh-q8vv](https://github.com/jackc/pgx/security/advisories/GHSA-w9rp-vfrh-q8vv),
  LOW: baseRows.Values malformed-row panic, affected <=5.12.0, patched5.13.0.
  Reachability through C38's pgconn-only surface is NOT VERIFIED.

Proposed remediation candidate: exact pgx/v5 v5.13.0. Official tag metadata
resolves to commit1e38d71d74e94fd3b35cbe5b3415109a870d5b91; its module declaration
requires Go1.25.0 (current toolchain1.27.1). This is identity/metadata evidence,
not artifact, API, graph, advisory-free or operational qualification. The release
object endpoint returned404 although the tag exists; no release asset is claimed.
Declared module requirements differ for puddle/v2, x/sync and x/text; the actual
application graph/required archive delta remains to be assessed. Do not equate a
patched-version advisory field or existing tag with an approved installation.

Current contract explicitly pins5.11.0 and excludes go.mod/go.sum changes and new
dependency downloads. No silently patched, vendored or validation-weakened
workaround is authorized. A narrow security amendment must authorize candidate
qualification, exact graph/artifact/integrity review, necessary approved module
changes and affected authentication/regression tests before C38 resumes.
Go1.27.1, unrelated pins, native policies, C33–C37 data and operational exclusions
stay unchanged. No module/package archive was downloaded or executed by this
preflight; only official API/documentation metadata was read.

Historical tests remain historical observations, not current proof that the
advisory cannot apply. No prior BLOCKED/UNKNOWN result is rewritten.

# Acceptance addendum — 2026-12-04 Asia/Tokyo

The project owner explicitly accepted ADR-016 and this contract and authorized
implementation under all its conditions. Reviewed contract SHA256:
`80781e27350991b53477a018441a7b5a4c5c89cd7ee4dec14e4661355e9ba7f9`. The preparation/proposal text below is historical and preserved.
Source implementation and preflight are authorized. Resource writes still require
all stated security/DDL checks; exact-pilot operational activation remains a
separate owner decision AFTER actual verification. No Git publication or merge
permission is inferred. General O1–O5/D02/GO statuses are unchanged.

# C38 — integrated Created-only local R0 execution contract

Status: PREPARED / CONDITIONAL; operational implementation and provisioning are
BLOCKED until ADR-016 acceptance and scoped O1–O5 ratification. Baseline main:
`bd5dfee340f5b12b196d2eb2c669a3996cb120b1`. Date2026-12-04 Asia/Tokyo.

The owner delegated technical selection and preparation to the contributor. All
choices below are explicit proposals under that delegation. No technical fact,
new identifier, recorded proposal or test PASS is a runtime permission grant.
Constitution and Accepted ADRs retain precedence.

## Deliverable / exclusions

One CLI-initiated authenticated local request ends at a durable, attributable
Created record. Matching authorized same-token lookup returns that record.
No queue, Running transition, model/Ollama/OpenAI call, Tool/MCP, shell/repository
execution, worker, Workflow, browser admission, telemetry integration or deployment.
The existing model console, Virtual Office and main HTTP skeleton stay unchanged.

## Selected pilot records — new, initially disabled

| Field | Exact selected value |
| --- | --- |
| operator | operator_local_pilot_01 |
| workload / stable producer | workload_r0_cli_01 |
| organization | organization_local_pilot_01 |
| tenant | tenant_local_pilot_01 |
| project | project_r0_pilot_01 |
| definition | definition_created_only_01 |
| instance | instance_created_only_01 |
| configuration revision | configuration/r0-pilot/1 |
| task | task_record_created_only_01 |
| assignment revision | assignment/r0-pilot/1 |
| purpose | record-created-only |
| CREATE action | runtime.run.create-created-only |
| READ action | runtime.run.read-own-created-only |
| admin action | runtime.pilot.admin-own-created-only |
| initial owner/source/policy revisions | 1 |
| proposed peer account | UID501 / GID20, reverified from actual kernel connection before activation |

These names are selected new local pilot labels, NOT an existing legal entity,
real customer tenant, established human identity or synthetic-office assignment.
The proposed task is solely recording a non-dispatching Run, not model work.
The observed account tuple came from this preparation process; it is not peer
verification or an authority grant. Missing/mismatched actual kernel evidence
stops activation; never replace the configured tuple silently. No executable
attestation is claimed. C33 observations and frontend fixtures are not promoted.

Proposed policy: only this account's explicitly provisioned operator/workload
relationship may issue/create/read in this exact scope. Admin eligibility is
separately recorded, no UID0/default-admin shortcut. Approval is not required
ONLY if the accepted exact policy says so for this action; a missing policy,
required Approval or independent custody denies. No model or request field can
set an authoritative scope, source state or permission. Initial grants stay
DISABLED until owner-ratified activation prerequisites pass.

## Resource manifest — new only, never reused historical storage

- Docker project nexora; proposed new service postgres-r0-pilot; profile r0-pilot.
- Image sha256:858bb5e98eed02eb8cafbcdc007f9a65d1b613972028944a8ec2133ccaf80d27,
  pull_policy never. Current local identity/security disposition must be reviewed;
  historical transport approval is not current operational qualification.
- Fresh named volume nexora_r0_pilot_data; fresh ordinary bridge
  nexora_r0_pilot_host; no change to existing nexora networks/services.
- Only127.0.0.1 dynamic host-port publication. Inspect actual allocation and
  translated peer; HBA uses exactly that observed /32, never a guessed subnet.
  Ordinary bridge permits broader outbound reach; no OS egress-denial claim.
- DB nexora_r0_pilot for actual pilot; separate nexora_r0_pilot_test for destructive-
  outcome/fault SCENARIOS ONLY. No DROP/deletion/restore or destructive migrations
  against either; failed fixtures are retained. Test role cannot connect actual DB.
- Distinct NOLOGIN owners nexora_r0p_security_owner, nexora_r0p_scope_owner,
  nexora_r0p_definition_owner, nexora_r0p_assignment_owner,
  nexora_r0p_runtime_owner. Separate restricted LOGIN nexora_r0p_admit and
  nexora_r0p_admin; separate test LOGIN nexora_r0p_test. No owner memberships,
  arbitrary SQL, schema CREATE, DB CREATE/TEMP, superuser or bypass privileges.
- Client roles receive only exact DB CONNECT/schema USAGE and reviewed function
  EXECUTE. Admin functions allow expected-revision mutations of only seeded pilot
  records, not arbitrary tenant/account creation or broad grant widening.
- Same resource ceilings as reviewed local service proposal:1CPU,512MiB memory,
  no additional swap,128PIDs,64MiB shm, read-only rootfs, ALL capabilities dropped,
  no-new-privileges, bounded noexec/nosuid/nodev /tmp, no restart policy.
- Fresh dedicated local CA/server material and new private pilot credentials,
  outside Git, exclusive0600 in canonical0700 paths. No old key/password rotation,
  system trust change or plaintext fallback. TLS1.3 and SCRAM channel binding;
  server IP SAN127.0.0.1; certificates initially24h and explicit fail-closed expiry.
- Fresh canonical private state root; separate decision journal, checkpoint,
  witness and socket directories. No repository mounts or links to C33–C37 stores.
  Existing socket collision fails; do not unlink/delete historical socket files.

No resource is created by preparing this manifest. The bootstrap must preserve
before/after identities/configuration/hashes for existing app, containers, networks
and historical state; abort on any name collision or unexpected transformation.

## Protocol and transport

Go1.27.1 and existing pinned pgx5.11.0 only, offline dependency resolution.
No go.mod/go.sum or npm/dependency changes. No shell command supplied by a client.
Actual driver/image advisory qualification is a pre-provisioning gate; missing
current evidence is NOT VERIFIED, not a fabricated PASS.

One private Unix-stream service on Darwin ARM64 reads actual accepted kernel
peer BEFORE protected source lookup. One active request, no queue; busy returns
Unavailable. Fixed versioned request DTO: issue, create or lookup, strict size
16KiB, UTF8, duplicate/unknown-field rejection, exact pinned intent and token.
No UID, operator, permission, host, database, model, SQL, executable or provider
fields. Invalid input denies without mutation; no HTTP/CORS/browser endpoint.

Source owners return immutable operation-specific projections. Runtime owns
Created validation and creation-record projection; legacy Run/snapshot JSON
rejection is preserved. Runtime's actual run_16-byte ID is distinct from the
32-byte request token and synthetic conformance IDs. A private same-store
coordinator holds owner locks through COMMIT, as specified in ADR-016. Public
Go contracts expose no transaction/repository handle or mutable owner entity.

Admin opening requires kernel account PLUS current explicit admin policy and
exact scope. Decision consumption and expected checkpoint handling must be
implemented with real private-file provenance and fsync acknowledgements, never
by setting a C36/C37 fixture boolean. There is no automatic open at boot or
reconnect. Permission is checked again at actual use, not granted by the session.
No operational module imports internal/platform/r0conformance.

Persist Created/request/evidence/capacity atomically. Preserve current READ vs
CREATE distinction, pinned sources, full canonical intent equality and immutable
history. Unknown possible commit freezes the writer; same-token authorized
lookup/reconciliation never creates a replacement. No missing-prepare recovery.

## Exact future source allowlist — conditional, not currently enacted

The public contracts/schema/API below are proposed new architecture. ADR-016
acceptance must ratify them before source implementation; no wildcard expansion.

```
internal/r0security/policy.go
internal/r0security/policy_test.go
internal/r0scope/scope.go
internal/r0scope/scope_test.go
internal/r0definition/definition.go
internal/r0definition/definition_test.go
internal/r0assignment/assignment.go
internal/r0assignment/assignment_test.go
internal/runtime/creation.go
internal/runtime/creation_test.go
internal/admission/service.go
internal/admission/service_test.go
internal/platform/r0pilot/config.go
internal/platform/r0pilot/config_test.go
internal/platform/r0pilot/transport.go
internal/platform/r0pilot/transport_test.go
internal/platform/r0pilot/codec.go
internal/platform/r0pilot/codec_test.go
internal/platform/r0pilot/storage.go
internal/platform/r0pilot/storage_test.go
internal/platform/r0pilot/sources.go
internal/platform/r0pilot/sources_test.go
internal/platform/r0pilot/custody.go
internal/platform/r0pilot/custody_test.go
internal/platform/r0pilot/admin.go
internal/platform/r0pilot/admin_test.go
internal/platform/r0pilot/integration_test.go
cmd/r0-pilot/main.go
cmd/r0-pilot/main_test.go
cmd/r0-pilot/README.md
cmd/r0-admin/main.go
cmd/r0-admin/main_test.go
cmd/r0-admin/README.md
internal/architecture/dependencies_test.go
dev/nexora/compose.r0-pilot.yaml
dev/nexora/r0-pilot-schema.sql
dev/nexora/r0-pilot-bootstrap.py
dev/nexora/README.r0-pilot.md
```

Only exact reviewed import edges are added in architecture tests: pure owners
use approved stdlib; Runtime remains inward/pure; admission composes public owner
contracts; private platform/CLI composition may import the exact needed owners,
existing localpeer and pinned pgconn. No blanket stdlib/platform/package exception,
no disabled architecture/security test. A required extra path/import is surfaced
before use rather than silently added. Existing Runtime files, C33–C37, frontend,
Constitution, go.mod and go.sum are outside this source allowlist.

## Coherent batch sequence and verification

A. Ratify ADR-016, scoped O1–O5 decisions, purpose-specific D6/D8 policy and this
manifest. Preserve historic statuses; do not call a scoped decision general gate
closure. If affected restrictions remain unratified, operational code stays blocked.

B. Implement owner/public contracts and private coordinated adapter plus tests.
Review exact DDL/functions/search_path/revokes/grants, wire codec, checkpoint
provenance and fixed-target bootstrap BEFORE resource writes. No unresolved
security/protocol choice is delegated to a permissive runtime default.

C. After resource/security preflight, create NEW resources/disabled records only.
Verify real kernel positive/mismatch denial, TLS/SCRAM/wrong-CA/password/ambient-PG
rejection, restricted DML/DDL denial and source-owner mutation enforcement.
Fault scenarios run only in test DB/namespaces, not active pilot state.

D. Run focused/unit/race/full Go, architecture/vet/build and actual-boundary
integration: duplicate/conflict, precommitted/concurrent revocation ordering,
source revision mismatch, final rejected retention, capacity, mandatory evidence
failure rollback, unknown commit/same-token resolution, process restart/decision
replay, missing/stale checkpoint and witness continuity. Never fabricate a real
transport/restore result from injection. No old one-shot C34/C35 reruns or stress.

E. Only after actual evidence passes, record the exact owner activation decision
and enable ONLY the named account/workload/action/scope. Demonstrate one real
Created record and authorized same-token lookup returning identical Run ID;
no queue/model/Tool action. Stop the local pilot outside active inspection.

F. Final source/evidence review; preserve artifacts/failures. Git publication and
merge require separate explicit owner permission, do not infer from implementation.
No force push, branch/file/resource deletion, recovery promotion or deployment.

## Acceptance / STOP

At most one Run per logical request; exact immutable attribution and current
accepted-point authority; atomic disposition/evidence; honest Unknown; no automatic
re-enable/replay; reliable current authorized lookup. Every executed check has
command/tool version/exit/status and SHA-bound source/evidence record. No CI claim
without GitHub checks. No general exactly-once/security/custody/SLO guarantee.

STOP on baseline/scope drift, unresolved owner/Approval/custody authority,
unapproved image/import/resource, failing boundary/integrity check, unexpected
privilege or old-state mutation, unsafe certificate/secret path, possible data
loss or need to relax accepted controls. Stop affected work, preserve evidence,
no automatic cleanup/rollback or new-token workaround.

## Current state

This is a concrete execution PROPOSAL, not completed implementation. No source
allowlist above has been executed. Existing D02 NOT ACCEPTED, normative REVIEW
ONLY, O1–O5/GO-2026-5932 OPEN and operational restrictions remain unchanged pending
explicit normative ratification. The owner need not invent labels or technical
parameters; selected defaults and consequences are presented for one decision.
