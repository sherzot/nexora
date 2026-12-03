# C34 synthetic admission conformance — not operational R0

This batch tests the single-store transaction and separate-host-path LOCAL witness
proposal. It does not implement an operational Run, Human Approval, model, Tool,
Workflow, queue or frontend endpoint. It imports no operational owner package.
C33 records and roles remain unchanged. D02 is NOT ACCEPTED; O1–O5,
GO-2026-5932 and historical findings retain their status.

## Resource and installation boundary

Only `nexora_c34_conformance` in the retained `nexora-postgres-r0-1` service is a
valid target. Stop on an existing database/role collision; never delete/recreate
it to rerun a test. Use the retained pinned image/approved loopback bridge, no
new container, dependency, network, repo mount or elevated container privilege.
`c34-conformance.sql` creates isolated NOLOGIN owners and synthetic tables/routines.
It contains no real tenant/account mapping or credential. Review the exact SQL,
SECURITY DEFINER bodies, trusted search_path, revokes, grants and deferred
associations before applying it to a fresh owner-approved test database.

A separate approved private bootstrap provisions only the restricted LOGIN
`nexora_c34_conformance_client`, database CONNECT, schema USAGE and EXECUTE on
scope_namespace, issue, inspect, finish and snapshot. No role memberships, direct
source/ledger DML, schema CREATE or database CREATE/TEMP. Its private secret is
exclusive mode0600, never Git, args or logs. Fixture administration uses only
fixed Docker/psql argv and NOLOGIN owner roles, never the test client. No credential
rotation, historical data promotion or real C33 mapping modification.

The fixed synthetic data are actor-a/work-a/org-a/project-a -> tenant-a, source
instance-a/config/1/task-a/assignment/1, explicit synthetic read/create/rejection
policy. These values do not represent the configured human or real tenant.
Separate tenant association is immutable; owner updates increment revisions.
Required Approval or independent custody disables NEW create/issuance; current
READ can still return accepted history. There is no Approval satisfaction adapter.

## Private command and witness

`r0-conformance /absolute/private-test-settings.json` accepts exactly five keys:
port, password, ca_pem, ca_sha256, witness_root. The settings file is canonical,
owner-only0600. Target host, role, database and fixture actor/project are fixed;
no generic DSN/SQL/shell runner. Dedicated CA, TLS1.3, SCRAM channel binding,
no PG environment/fallback, one connection attempt and fixed timeouts apply.
The command runs one synthetic fixture; its PASS is not the entire test matrix.
`--help` does not connect or write. Unsupported platform fails closed.

The witness root must already exist as canonical private0700. Journal0600 is
confined with os.Root, no final symlink following, owner/inode/mode checks and
Darwin flock. Existing file creation fails exclusively. Appends handle short
writes and require file fsync, with parent fsync at creation; errors freeze the
writer. Full framing/hash-chain and tracked file length validate retained reads;
a cached receipt cannot hide a missing/replaced/corrupted file. Files/locks are
closed without deleting retained evidence. Unsupported platforms deny.

Only the explicit conformance enable check may open a fixture session after
DB/W comparison. Its bounded session receipt records an observation, not owner
authority. One process owns the witness writer; concurrent callers share its
mutex through DB commit and witness acknowledgement. New processes, missing
prepare, DB-only older state, contradictory receipt or connection loss cannot
automatically re-enable. Explicit reconciliation can append a missing outcome
ONLY for an existing identical prepare and final DB association. No new Run or
prepare reconstruction is permitted. Real operational owner-admin session-opening
and custody acceptance remain unimplemented.

Same-host journal separation can expose DB-only restore gaps within the retained
witness boundary. It is not independent custody, rollback-proof storage, malicious
same-UID/host/Docker-admin isolation, or protection against losing/rolling back
both stores. Test evidence directories are temporary, not production retention.
No actual power-loss, shared-server crash or volume restore is authorized here.
Ordinary bridge outbound capability and short-lived local test TLS remain limits.

## Verification and repeatability

Default Go tests skip live database cases unless NEXORA_C34_LIVE_SETTINGS explicitly
points to the private file. Run unit/codec/witness, focused race, full Go tests,
vet/build and architecture checks with existing offline dependencies.

`TestLiveSyntheticProtocol` is a ONE-SHOT fresh fixture run following the command
prerequisite. It proves actual role denials, duplicate/conflict, CREATE/READ
separation, source lock wait, controlled lost acknowledgement/reconciliation,
1000-slot accounting and finalization/replay at quota. Its LAST controlled evidence
failure rolls back the attempted synthetic Run and deliberately leaves one
prepare with an Issued DB row: ContinuityBlocked is the expected retained state.
Do not repair it or rerun the lifecycle against the exhausted/blocked fixture.

Additional selected live tests check immutable tenant association, precommitted
revocation, pinned-source mismatch, required-policy denial without hiding prior
history, retained-journal verification and transport-fault freezing. These can
read the retained fixture; no restart is an operational activation.

Short-write/fsync failure injection is distinguished from actual fsync syscalls;
acknowledgement suppression is controlled application injection, not a verified
network cut during COMMIT. Missing DB views/torn local files are tested, not a
real PostgreSQL backup restore. See the external T01–T18 matrix for PASS/NOT RUN.
No GitHub CI or performance guarantee follows from local results.

Stop only the technical PostgreSQL service after checks; preserve all artifacts,
volumes, rows and original evidence. The existing app must remain unchanged.
No commit, push, PR, merge, deployment or operational activation is included in
this batch authorization. Publish only after separate owner direction.
