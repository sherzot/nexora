# C32 local R0 transport preflight

This optional profile is a technical transport experiment, not an operational
registry or Run admission service. It does not authorize Runtime dispatch,
models, tools, persistence contracts or identity provisioning. Historical test
data must not be promoted into authority.

`compose.r0-database.yaml` preserves the retained PostgreSQL image pin and uses
project `nexora`, a dedicated volume, the retained internal bridge, and a separately
owner-approved ordinary bridge for host loopback publication. The application
service is unchanged. The profile requires separately provisioned TLS material
before PostgreSQL startup; Compose alone is not a complete provisioning recipe.
Never place private keys, passwords or private client configuration in the repo.

## Verified blocker

On the tested Docker Engine 29.9.3 environment, requesting
`127.0.0.1::5432` on this internal network produced an empty actual host-port
allocation (`NetworkSettings.Ports` was `{"5432/tcp":[]}`). Provisioning stopped
before TLS material delivery and role/database creation. The new container was
stopped and its initialized volume, network and evidence were retained. This
observation does not establish behavior on other Docker environments.

The owner subsequently approved an ordinary bridge for only `postgres-r0`,
acknowledging broader outbound reach. The continuation attached the same stopped
container to `nexora_r0_host` with gateway priority 1, preserving its original
internal network, container identity and data volume. No new container was
created. The external bridge is explicitly provisioned rather than created by
Compose; do not run Compose `up` against this retained container because the
updated network configuration can trigger recreation. Do not recreate or delete
resources without separate authorization.

On this host, the continuation verified actual loopback-only port allocation,
TLS 1.3, SCRAM channel binding and the restricted technical role. Wrong password,
foreign CA, ambient PG configuration, TLS 1.2 and plaintext startup were rejected.
The HBA rule uses only the exact translated IPv4 peer observed from a host TCP
probe; no guessed subnet is admitted. CONNECT is granted to the probe role;
database CREATE/TEMP and public-schema CREATE are denied. No user relations were
created. These are local transport results, not operational admission evidence.

The ordinary bridge permits broader outbound reach; no OS-level egress denial
is claimed and no Internet connectivity test was performed. A loopback binding
was inspected; access from a separate LAN host was not tested. TLS material is
short-lived and local (24 hours), and no system trust store is modified. The
technical DB is stopped after verification; no restart policy enables it.

## Client and regression scope

`cmd/r0-db-check` accepts one canonical owner-only 0600 settings JSON containing
only `port`, `password`, `ca_pem` and `ca_sha256`. It targets fixed loopback,
role and database names, pins a dedicated CA, requires TLS 1.3 and SCRAM channel
binding, rejects ambient PG configuration, and bounds connection/query cleanup.
The command cannot start infrastructure or provision an operator or Run.

The TLS callback must complete `HandshakeContext` before checking TLS state:
the pinned pgconn implementation supplies a lazy TLS client. Error returns keep
the original connection available for pgconn cleanup. A loopback protocol-peer
regression exercises SSLRequest, TLS handshake and the PostgreSQL startup path;
a controlled authentication rejection ends that test. It is not a live SCRAM
success claim. Untrusted-certificate and stalled-handshake paths are also tested.

## Outstanding acceptance

Every future run must reverify actual loopback publication, the approved network
boundary, fresh TLS material, private credential delivery, the restricted role,
successful SCRAM channel binding, and denial paths. Preserve
all earlier failures and evidence. Do not enable operational agents on the basis
of unit tests, compilation or this transport diagnostic.
