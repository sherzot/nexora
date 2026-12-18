# C38 — bounded local Created-only pilot

Execution record: 2026-12-17 Asia/Tokyo. Architecture: Accepted local ADR-016;
owner continued C38 through the operational R0 result after real verification.
See the [owner record](../../docs/governance/C38-r0-pilot-owner-decision.md) and
[execution contract](../../docs/implementation/C38-r0-pilot-execution-contract.md).

## Observed outcome

Actual private Unix CLI → kernel peer → current owner/source checks → PostgreSQL
acceptance and local journal/checkpoint acknowledgement produced
`run_14c151d52fbc75f8d232685c7ca5903e`, state `Created`, revision 1.
The actual pilot DB contained exactly **1 request, 1 Run, 1 mandatory evidence**.
UZ/EN/JA/RU same-token lookup and repeated Create returned that same Run. This
is a local non-dispatching record, not model execution, a worker or a deployment.
The listener is stopped outside inspection; records and resources are retained.

## Qualified artifact and limits

- Official Linux ARM64 PostgreSQL 17.12 image:
  `postgres@sha256:1d6abd16ad973dafeeb84abca29efe4eb195656139832eb2b968452a092c9d71`.
- Dedicated UID/GID `999:999`, direct `postgres`/`initdb`, read-only rootfs,
  dropped capabilities, no-new-privileges, 1 CPU/512 MiB/128 PID ceilings.
  No root entrypoint or `gosu` is used. No untrusted shell/code/archives or
  arbitrary client SQL are admitted by R0. Docker bridge is not egress isolation.
- Only loopback host publication, dedicated short-lived CA/server certificate,
  TLS 1.3 and SCRAM/channel binding, exact database/role checks. Wrong CA/password
  and direct owner table/mutation access failed at the real boundary.
- Scanner 1.28.0 returned exit **2**, **145 findings**, without suppressions.
  The complete SARIF and per-advisory restriction matrix are retained externally.
  Updated OpenSSL/glibc/zstd were inspected. Remaining critical findings belong
  to `gosu`/Perl components outside the admitted process/input path; no PL/Perl,
  keytab, KDC or kadmind is provisioned. GSS negotiation remains compiled and
  available: it was observed as `G`, not falsely reported disabled. Successful
  GSS authentication is not an admitted method; there is no general GSS or
  whole-image exploitability guarantee.
- Qualification is for this exact bounded local workload and controls, **not**
  CVE-free certification, hostile-code containment, production tenancy or an
  arbitrary SQL/image runtime. Changed entrypoint, credentials, HBA, image,
  extension, input class or workload invalidates the scope assessment.
- Go artifacts were built and scanned using **Go 1.27.5**, pgx **5.13.0**.
  `govulncheck` 1.11.0 reported zero reachable findings in the inspected graph;
  module checksums verified. This is not universal absence of vulnerabilities.
  GO-2026-5932's OpenPGP packages are absent from the scoped import graph;
  historical/general OPEN records are preserved rather than silently waived.

Custody is owner-local only. A privileged same-UID/host/Docker administrator
could roll back or forge all stores; independent custody is not claimed.
An immutable DB store binding prevents a fresh local journal substituting for
retained history. Current authorized scoped request inventory also detects a
valid older local journal prefix. Joint rollback of DB+journal+checkpoints
remains outside the accepted local custody assurance.

## Reproducible use

Use the pinned, qualified toolchain and a reviewed complete dependency cache.
Keep private settings, keys, passwords, journal and checkpoints outside Git in
canonical owner-only directories/files. No secrets are accepted from requests.

```sh
go build -o "$C38_BIN/r0-pilot" ./cmd/r0-pilot
go build -o "$C38_BIN/r0-admin" ./cmd/r0-admin
# NEW resources and disabled source records only; collisions stop without repair.
python3 dev/nexora/r0-pilot-bootstrap.py "$C38_NEW_PRIVATE_ROOT"
# Explicit first initialization, never a missing-store recovery fallback.
"$C38_BIN/r0-admin" init "$C38_NEW_PRIVATE_ROOT/admin.json" uz
# Source activation requires the reviewed exact owner provisioning/verification;
# initial disabled grants are NOT enabled by initialization or server startup.
"$C38_BIN/r0-pilot" serve "$C38_NEW_PRIVATE_ROOT/admit.json" uz
# On a separate terminal, explicitly open the returned fresh generation:
"$C38_BIN/r0-admin" open "$C38_NEW_PRIVATE_ROOT/admin.json" "$C38_GENERATION" uz
"$C38_BIN/r0-pilot" call "$C38_SOCKET" "$C38_REQUEST_FILE" uz
```

Request version 1 supports `issue`, `create`, `lookup`. The exact five-field
intent is project/Instance/configuration/Task/assignment; only Create/Lookup carry
the issued 32-byte token. IDs, canonical bytes, machine codes and reviewed intent
are independent of CLI locale. Request limit 16 KiB; duplicate/unknown fields,
unsupported values, caller authority/endpoint/SQL fields and invalid tokens deny.
Only the four explicit locale values `uz`, `en`, `ja`, `ru` are accepted.

One operation runs at a time. Startup creates a new generation and remains
closed for new work until an authenticated current admin decision. READ is
separate from CREATE: revoking creation does not erase already accepted history.
Unknown acceptance freezes writes; current-authorized same-token lookup can
reconcile only an existing identical prepare. It never issues a replacement Run
or auto-reopens the writer. Missing/stale/mismatched custody blocks admission.

Docker may allocate a different loopback port when the stopped container starts.
Before manually changing private owner settings, verify the exact image/container,
loopback binding, current dedicated CA, TLS/IP verification and exact retained
leaf certificate; preserve the preceding settings. Do not guess a port, weaken
TLS, use generic DSNs, silently reconnect or replace the store. Expired 24-hour
certificates fail closed; renewal is an explicit new reviewed operational action.

## Verification actually performed

| Check | Result and practical limit |
| --- | --- |
| Full `go test -count=1 ./...` | PASS; gated live/one-shot tests skipped by default. |
| Relevant owner/Runtime/application/adapter `-race` | PASS. |
| Final CLI/adapter/architecture race tests, vet, builds, `go mod verify` | PASS. |
| Actual peer, roles, same-token concurrent Create, conflict | Passed in the retained test fixture; one accepted association. |
| Mandatory evidence failure | Actual SQL statement abort; no extra Run, Issued retained. |
| Revocation order | Actual PostgreSQL lock wait observed, followed by committed denial; READ/CREATE separated. |
| COMMIT response loss | Actual authenticated socket cut after observing server COMMIT completion; caller Unknown, same-token reconciliation returned the original Run. Not a server crash/power-loss test. |
| Logical restore | Actual bounded dump restored into NEW `nexora_r0_pilot_restore_test_20261217`; latest witness blocked the older restored state. No restore over an existing DB. |
| Store substitution, older journal prefix, capacity, canceled input, READ revoke | PASS in explicit additional real-boundary checks. Capacity used a prescribed test-counter transition, not a physical 64 MiB load measurement. |
| Actual schema bodies and ACLs | 34 source function bodies matched; separate NOLOGIN owners, no PUBLIC EXECUTE. |
| Actual operator CLI demonstration | One Created Run, identical four-locale lookup and repeated Create; no model/Tool/queue dispatch. |

Initial failures remain in evidence: inherited multi-table trigger accessed a
nonexistent field; its transaction rolled back before any request. A fault wrapper
installed before SCRAM hid TLS state; it was moved after authenticated connection
setup using the pinned pgx SyncConn/Hijack/Construct API (outside semver guarantees,
so upgrades require revalidation). A resumed container changed its dynamic port;
the old settings failed closed, and were refreshed only after exact TLS identity
verification. Vet found unkeyed cross-package test literals, corrected before
final checks. Schema inspection also found late-created trigger helpers retaining
PUBLIC EXECUTE: owner-global default revokes and explicit final revokes corrected
it before actual activation. No failing result was relabelled PASS.

One-shot failures were not reset or deleted: continuation used the preserved
Issued request and explicit new test directories. Historical C33–C37 resources,
data and exhausted fixtures were not rerun, migrated or promoted. All test roots,
failed frames, archives, images and actual pilot records remain retained.

Physical power loss, hostile same-UID/admin compromise, independent custody,
production deployment/SLOs and a native-speaker review of CLI translations were
not verified. The locale catalog and actual four-locale journey were checked;
no claim of whole-product 100% localization follows. R1 remains a separate gate.
