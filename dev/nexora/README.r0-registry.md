# C33 explicit local owner registry

This slice implements owner lookups for the existing `localidentity` observation
contract. It does not implement authentication of a human or executable, current
action permission, atomic acceptance-time source consistency, Run admission,
model/tool calls or durable Runtime state. D02/O1–O5/custody gates stay unchanged.

## Provisioning boundary

`r0-registry.sql` is the exact owner-reviewed base DDL. It contains no personal
account fixtures and grants no implicit admin. Apply it only to a separately
approved empty `nexora_r0_registry` database in the retained local PostgreSQL
service; preserve the C32 probe database and historical volumes. Existing role,
schema or table names must fail, never be silently reused or overwritten. The
DDL transaction ensures partial failure does not grant partially installed roles.
No DROP/cleanup, dependency installation or volume promotion is part of this step.

Identity/Security and scope own separate schemas under distinct NOLOGIN roles.
`nexora_registry_reader` initially has NOLOGIN and only SELECT/USAGE grants.
Approved private credential provisioning may enable LOGIN, grant only CONNECT
on the dedicated database, and add an exact hostssl HBA /32 rule for this role
and database. No reader owner-membership, source mutation, schema CREATE,
database CREATE/TEMP or Runtime grants. Trusted administration stays separate.
Do not grant LOGIN or insert mappings from command input, model output or OS
account discovery alone: the owner must confirm the account tuple and identifiers.

Provision only validated exact identifiers and positive revisions. Administrative
changes must compare the expected revision and increment it. Do not rewrite a
captured observation or claim that two sequential reads establish an atomic
permission decision. Revocation is observed on the next lookup; this is not D5.

## One-shot command

Build with the existing offline Go toolchain. `r0-identity-check` takes one
canonical, owner-only 0600 JSON file containing `port`, `password`, `ca_pem`,
`ca_sha256`. Host, role and database cannot be supplied by a caller. TLS 1.3,
dedicated CA/server verification and SCRAM channel binding are required, with no
PG environment configuration or plaintext fallback. All errors omit credentials.

The Darwin ARM64 command creates a fresh private 0700 directory under
`/private/tmp`, a 0600 Unix socket and one local client connection. It reads the
actual accepted peer credentials through the existing kernel adapter, then asks
both owners for current bounded observations. No UID, operator or scope comes
from request JSON. The socket is closed but retained (no file deletion). This is
a self-observation diagnostic, not a running public service or admitted R0 API.

Success prints quoted identifiers and exact source revisions and explicitly says
it is not permission or admission. Unknown, disabled, mismatched or unavailable
bindings fail. Each source lookup opens a fresh bounded read-only TLS connection;
there is no cached allowance. Twelve seconds bound the whole observation; per
connection/query/cleanup limits are 3/5/2 seconds. The distinct fixed reader TLS
configuration is tested alongside the original C32 diagnostic; no general DSN or
shared security helper is introduced outside the approved allowlist.

## Verification and limits

Required: unit/architecture/race tests, real Darwin Unix peer, live registry
positive and unknown/disabled/mismatched/revision cases, reader DML/DDL denial,
TLS credential rejection and endpoint lifecycle evidence. Tests using injected
owners prove composition, not live registry operation. A successful lookup does
not close source-lock/revocation-at-acceptance, custody, retention, crash/restore
or model-quality gates. C32 ordinary-bridge outbound capability remains disclosed;
there is no OS egress-denial claim. Stop the technical DB after verification.
