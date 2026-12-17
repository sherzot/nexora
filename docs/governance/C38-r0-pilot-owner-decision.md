# Verified C38 local outcome — 2026-12-17 Asia/Tokyo

Current execution state: one actual Created-only pilot was verified, then its listener stopped with all evidence retained. Run `run_14c151d52fbc75f8d232685c7ca5903e`, revision1; actual DB has one request, one Run and one mandatory evidence. Four-locale authorized lookup and repeated Create returned the identical association. No queue/model/Tool/Execution/Workflow dispatch occurred. See [the operational guide](../../dev/nexora/README.r0-pilot.md) for exact controls, checks, failures and remaining limits. The current owner's explicit C38-to-operational-result direction authorized the conditional local activation after verification; it is not a fabricated human runtime Approval or general gate closure.

The current exact image is `postgres@sha256:1d6abd16ad973dafeeb84abca29efe4eb195656139832eb2b968452a092c9d71`. Unsuppressed Scout scan retains145 findings/exit2; qualification is confined to the documented direct-nonroot Created-only input/process boundary, not image-wide vulnerability acceptance. GSS negotiation remains present; only TLS1.3/SCRAM is admitted for clients. No independent custody or hostile same-UID/host guarantee is claimed. The new logical-restore test database `nexora_r0_pilot_restore_test_20261217` was created only as a fresh isolated test target; no existing DB was restored over or deleted. All previous resources and failed fixtures remain.

Security compiler amendment under the owner's continuation/dependency permission: module minimum is now Go1.27.5, matching the qualified compiler, alongside pgx5.13.0. A comparison scan at Go1.27.1 produced symbol-level findings in JSON, TLS, x509 and os.Root paths (including fixes through1.27.5); a zero JSON-mode tool exit was NOT treated as absence of findings. The Go1.27.5 graph scan had zero findings. The module minimum prevents unqualified older builds; no language/topology change or unrelated dependency upgrade is made.

Store identity and scoped inventory continuity are enforced in the private adapter/owner SQL. Current source function bodies and ACLs were compared against the live pilot before activation. PUBLIC EXECUTE on late-created trigger helpers was corrected using owner-global default revokes and final explicit revokes. All historical/proposed/preflight paragraphs below remain historical evidence; they are not the current execution state and are not retroactively relabelled PASS. General O1–O5, D02 and historical GO-2026-5932 records keep their existing statuses; scoped import/reachability evidence is recorded separately.

# C38 continuation authorization — 2026-12-17 Asia/Tokyo

The owner explicitly instructed: “C38 ishlarini davom ettir. Avval PostgreSQL image security qualification to‘sig‘ini tekshir va hal qil, mavjud kodni saqlagan holda R0’ni operatsion natijagacha yetkaz. Berilgan ruxsatlar doirasida mustaqil davom et.” This continues the previously accepted ADR-016/C38 batch, including qualification, completing existing code, new isolated resources, actual-boundary verification and the exact Created-only demonstration after prerequisites pass. Routine permitted tasks do not require another category approval. It grants no vulnerability waiver, destructive resource change, model/Tool dispatch, general gate closure or production deployment. Historical records below are preserved.

A new current official ARM64 PostgreSQL17.12 candidate was resolved from registry metadata: `postgres@sha256:1d6abd16ad973dafeeb84abca29efe4eb195656139832eb2b968452a092c9d71`, built2026-12-16, source revision `5f4fd2610c1a678ef1bc7ec2962e39f32d895387`. Under the explicit qualification/dependency permission it was acquired without changing existing images/resources. Diagnostic non-root inspection found glibc2.41-12+deb13u6, OpenSSL3.5.10 and zstd1.5.7+dfsg-1+deb13u1. Full unsuppressed Scout1.28.0 scan returned exit2/145 findings. This is a CONDITIONAL candidate, not CVE-free approval: the per-advisory matrix and direct-postgres/non-root/TLS-SCRAM/no-arbitrary-code restrictions must be verified before operational qualification. The older image and all failed/historical evidence remain retained. New evidence is outside Git; no secrets are recorded here.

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

# pgx security amendment and current execution state — 2026-12-04

The owner explicitly approved the requested pgx5.13.0 qualification/update scope
with “Hammasini tasdiqlayman!”. The pin and regression amendment was executed
locally after artifact/checksum/license/graph review. No Git publication or
operational activation permission is inferred. Only isolated external module
cache metadata/artifacts and synthetic unit-test files were used.

Independent C38 owner/Runtime/application/config/codec code is now local; no
production Run or database was created. A subsequent actual image qualification
found the pinned PostgreSQL17.11 version affected by fixes in17.12. Image
acquisition/provisioning is BLOCKED pending its own exact-digest qualification
amendment. This is distinct from the now-remediated pgx blocker. See the execution
contract's current section for evidence, exact candidate and applicability limits.

# Explicit owner acceptance — 2026-12-04 Asia/Tokyo

Owner statement: “ADR-016 va C38 execution kontraktini qabul qilaman;
belgilangan shartlar va chegaralar doirasida implementatsiyaga ruxsat beraman.”
This ratifies the exact proposed C38 protocol, scoped dispositions and execution
manifest, with its D6/D8 conditions and STOP rules. Implementation is authorized;
operational activation/Git publication remain separately gated as specified.
Historical preparation ledger below is preserved and is not the current
acceptance state. No test result or actual operational readiness is invented.

# C38 — owner direction, selected inputs and ratification boundary

Prepared2026-12-04 Asia/Tokyo. Baseline main
`bd5dfee340f5b12b196d2eb2c669a3996cb120b1`.

## Current implementation preflight

ADR-016 acceptance is recorded above. The first real security qualification
found pinned pgx5.11.0 in the upstream affected range of a HIGH authentication-
enforcement advisory. Source implementation/resource writes stopped before
provisioning. The accepted contract's dependency exclusion prevents an automatic
upgrade. See the current security section of the execution contract. This is a
new technical blocker, not another missing architectural acceptance decision.

## Verified direction

The owner approved preparing the C38 integrated R0 contract. Latest direction:

> Taklif va tartibing asosiba qil, Mendan kerak bo‘ladigan aniq ma’lumotlarni
> seno'zing hujjat va qonun qoidalarga asosan qabul qilb, ishni boshla!

Interpretation: select concrete engineering defaults, new local pilot labels and
prepare a reviewable decision package without requesting routine input values.
It is not interpreted as evidence of an existing legal entity, human identity,
source assignment, domain Approval or acceptance of a not-yet-written exact ADR.
Repository governance is applied; no claim of jurisdiction-specific legal
compliance or legal advice is made. The Constitution and Accepted ADRs bind the
contributor; conversation instructions do not become runtime credentials.

## Selected inputs and policy

See the [execution contract](../implementation/C38-r0-pilot-execution-contract.md)
for every new selected ID, observed account tuple, resource, role, dependency,
protocol, exact file allowlist and STOP rule. All initial grants are disabled.
The account observation UID501/GID20 is preparation-process evidence only;
actual accepted Unix peer must be reverified and explicitly provisioned.

The selected direction is a single Created-only record for a purpose-built local
pilot task. No existing customer/tenant/task or frontend agent is appropriated.
No speculative legal/organizational facts are inferred. No C33–C37 test data,
checkpoint assertion or localidentity observation is promoted to authority.

## Approval ledger — not retroactive closure

| Item | State |
| --- | --- |
| Choose defaults / prepare concrete C38 packet | Owner directed in this chat |
| ADR-014 R0 direction | Existing Accepted direction, feasibility gated |
| ADR-016 newly specified protocol / scoped O1–O5 decisions | PROPOSED; explicit normative acceptance pending |
| D6/D8 exact local custody and purpose policy | Specified proposal; not enacted |
| New operational packages / SQL / resources / grants | Not implemented or provisioned |
| Actual owner-admin authentication/checkpoint handling | Not implemented |
| Real-boundary current-policy/atomic acceptance verification | NOT RUN for C38 |
| Pilot activation / real Created demonstration | BLOCKED pending prerequisites |
| D02 / normative obligations / O1–O5 / GO-2026-5932 | NOT ACCEPTED / REVIEW ONLY / OPEN / OPEN unchanged |
| ADR-015 and historical failures/forensic findings | Preserved, not resolved or superseded by a draft |
| Commit/push/PR/merge/deployment | No C38 permission inferred |

## Concrete ratification text for the owner

After reviewing ADR-016 and the execution manifest:

“I accept ADR-016's exact Created-only local R0 protocol, its explicitly scoped
O1–O5 dispositions and C38 execution manifest. I authorize implementing that
exact batch and its reviewed NEW isolated resources/disabled source records,
subject to all preflight/security/DDL checks and STOP rules. I accept owner-local
custody limitations ONLY for this non-dispatching pilot, including no independent
custody/hostile-same-UID/coordinated-store-rollback guarantee. The named action
requires no domain Approval ONLY under the exact ratified policy; otherwise it
denies. No general O1–O5 closure, D02 acceptance, queue, model/Tool execution,
deployment or historical evidence promotion is granted. Operational activation
is allowed only after an explicit exact-pilot activation decision following real
verification. Git publication/merge are separate.”

This is proposed language, not a recorded approval event. The owner direction
quoted above is preserved faithfully; no signature, hash approval or runtime
permission has been invented. Future acceptance must record actual date, exact
reviewed artifact hashes and rationale, preserving the prior proposed history.

## Genuine blocking rule and reason

Constitution section9 requires stopping the affected work for an Accepted ADR
conflict and waiting for explicit approval of the architectural change. Accepted
ADR-013 section1 states O1–O5 remain OPEN and block affected operational
implementation; Phase5 repeats that these must be resolved before creation.
The delivery policy also explicitly keeps operational creation/persistence blocked.
ADR-016 proposes the narrow supersession/ratification needed; it cannot enact
its own acceptance. Thus preparation proceeds, but real operational source,
provisioning and activation cannot rely on this still-Proposed packet.
