# C35: test-client connection faults and logical restore continuity

C35 extends only synthetic conformance tests. No operational Run, dispatch,
model, Tool, Workflow, Approval or frontend endpoint is enabled. Production
coordinator, witness, transport, CLI and security policies are unchanged.
D02 remains NOT ACCEPTED, normative obligations REVIEW ONLY, O1–O5 and
GO-2026-5932 OPEN. ADR-015 remains proposed; these tests do not accept it.

## Resource boundary

Use only the separately owner-approved retained `nexora-postgres-r0-1` service
and pinned image. New databases are exactly `nexora_c35_conformance` (source)
and `nexora_c35_restored` (restore target). Stop if either already exists before
provisioning. Never replace or restore an existing database or volume. Preserve
C33/C34 fixtures, credentials and journals, including C34's deliberately blocked
final fixture. No new container, network, proxy, listener or dependency.

`c35-fault-conformance.sql` preserves the reviewed C34 routine/schema names
inside the fresh C35 database, with fresh C35 NOLOGIN owners. Review every
function, search_path, revoke and grant before applying. The restricted C35
LOGIN has only database CONNECT, runtime schema USAGE and EXECUTE on the five
protocol functions; no owner membership, table access, CREATE or TEMP. Provision
four distinct synthetic actor/workload namespaces: fault-before/work-before,
fault-inflight/work-inflight, fault-after/work-after and restore-check/work-restore,
under project-a/org-a/tenant-c35. No real identity or authority is represented.

## Explicit live gate

Default Go tests skip both live C35 cases. `NEXORA_C35_LIVE_SETTINGS` must point
to a canonical, current-owner mode0600 JSON file with exactly port, password,
ca_pem, ca_sha256 and evidence_root. The evidence root is a fresh canonical0700
directory outside the repository. Target role, loopback host and the two allowed
database names are fixed in test code; no generic DSN or arbitrary restore target.
Use only the retained dedicated CA, valid public certificate, TLS1.3 and SCRAM
channel binding. Private credentials and witness files never enter Git.

Run each live test ONCE against its fresh fixture. Failure preserves evidence;
do not retry, remove evidence, repair continuity or recreate databases silently.

```sh
go test -count=1 -run '^TestC35LiveTransportCuts$' -timeout=120s ./internal/platform/r0conformance
go test -count=1 -run '^TestC35LiveLogicalRestoreContinuity$' -timeout=180s ./internal/platform/r0conformance
```

## Actual connection cuts

After authenticated TLS/SCRAM, SyncConn/Hijack/Construct wraps only the established
TLS stream. The approved pgx v5.11.0 API is outside its semver compatibility
promise: upgrades require revalidation. No authentication or certificate bypass.
Bounded PostgreSQL framing recognizes exact COMMIT messages, including fragmented
I/O and a read already started before COMMIT. No payload or cancellation-key logs.

Before forwarding COMMIT: close the socket and verify Issued/no accepted Run.
After forwarding COMMIT: immediately close; authoritative state may be accepted
or rolled back, while the caller must remain Unknown/frozen. After observing the
real server COMMIT completion: withhold completion/ReadyForQuery and close;
verify accepted primary state with Unknown at caller. A separate explicit READ
connection may reconcile only an existing identical witness prepare, preserving
the same Run. No replacement request or automatic re-enable is permitted.
These are actual client-socket faults, not measured WAL instants, server crashes,
OS packet filtering, physical link failure or power-loss durability tests.

## Actual logical archive restore

The restore case issues a token, records a stable Issued checkpoint, then uses
the retained image's pg_dump custom format for ONLY c34_tenant/c34_runtime.
Archive bytes are exclusive0600, fsynced and SHA256-pinned; size is bounded64MiB,
TOC1000 entries, each tool operation60s. Inspect the TOC before restore. The
source then accepts the SAME token and retains the latest host witness.

Only the newly created empty `nexora_c35_restored` receives pg_restore with
--exit-on-error --single-transaction, preserving C35 owners and ACLs. Never use
--clean, --create, --no-owner, DROP, TRUNCATE or role reassignment. Verify restored
function bodies/owners/ACLs and restricted-role denials. The restored token must
be Issued without a Run; latest witness comparison must return ContinuityBlocked,
prohibit issuance/replay, and leave witness bytes unchanged. Source acceptance
and unrelated historical databases must remain unchanged.

This establishes a selected-schema logical DB rollback gap only. It does not
establish physical-cluster recovery, independent custody, hostile same-UID/admin
isolation or detection of coordinated DB+witness rollback. Temporary evidence
is not production retention. Operational owner-admin admission remains closed.

## Verification and retention

Run focused framing/TOC tests, race tests, full Go tests, architecture checks,
vet/build and exact diff checks using existing offline dependencies. Keep live
settings unset for the default suite; never rerun the exhausted C34 lifecycle.
Record tool versions, archive/TOC/witness hashes, wire-phase flags and primary
outcomes outside Git. Verify app configuration and C33/C34 table hashes before
and after. Stop only the technical PostgreSQL service after verification; retain
all databases, archives, witnesses and failed artifacts. Publication requires
owner authorization; this batch permits a feature commit/push/PR, never merge,
deployment or operational activation.
