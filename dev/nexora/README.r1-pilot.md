# Completed Q2 verification

Q2 qualification passed five revised fixtures exactly once; Q1 FAIL is retained unchanged. The one actual marker demonstration completed with one child/one provider POST under concurrent same-token Execute. Four locales, conflict and READ revocation checks passed. Actual R1 now retains one completed result; execute is disabled and historical read allowed. Listener/provider/container stopped with all resources retained. See [the current checkpoint](../../docs/implementation/R1-M1-checkpoint.md) and external Q2 handoff for exact evidence and publication outcome. Do not replay provisioning or the consumed demonstration. Earlier status sections below are historical.

# R1-M1-Q2 continuation

The owner approved the exact corrected label prompt in the execution contract. Preserve Q1 `qualification/qualification.json` FAIL; Q2 writes all five revised results once under `qualification-q2/qualification.json`. The model/digest and expected outputs remain unchanged. Previously consumed/frozen test fixtures are not updated or reset. A03 SQL/HTTP prerequisites use retained hash references; the actual-model journey remains PARTIAL until the conditional demonstration closes it. Earlier status sections below are historical.

# Current execution status — 2026-12-18

Implementation and offline/injected-provider DB verification are in progress. Actual R1 activation and real model demonstration have NOT RUN. The fixed local Ollama prerequisite is absent, and remaining claim/crash/capacity/cancellation fault criteria are open. See [the checkpoint](../../docs/implementation/R1-M1-checkpoint.md). Completed test fixtures and failed evidence are preserved; never reset/replay them. No new Docker image/container/volume/network/database was created. Only test R1 schemas were applied; actual R0 data is unchanged.

The model qualification report now carries exact model/digest, five fixture results and current reviewed `source_tree_sha256`; bootstrap rejects synthetic/malformed/stale reports. `NEXORA_R1_SOURCE_ID` must match that source identity before the explicit live qualification test sends any prompt. Bootstrap also requires prerequisite acceptance criteria PASS before actual provisioning; a qualified model alone does not close missing boundary tests. Actual command logs, source/schema amendment records and public checksums are in the separate owner-only R1 packet.

# R1-M1 bounded local text inference

ADR-017 and the exact execution contract are owner-accepted. This guide describes
staged implementation, not a completed operational qualification. The historical
C38 packet remains authoritative for its own result and accepted network evidence
limitation; no R1 result or inference permission is inferred from it.

## Resources and stages

Use only the retained `nexora-postgres-r0-pilot-1` container and exact qualified
PostgreSQL image. The bootstrap never starts a container, builds/pulls an image,
creates a database/volume/network, deletes data or repairs collisions. Its exact
existing targets are `nexora_r0_pilot_test` then `nexora_r0_pilot`. New R1-owned
schemas and six separate roles are additive. Existing owner objects and grants
are not replaced. Docker bridge networking is not egress isolation.

Review `r1-pilot-bootstrap.py` and the current `r1-pilot-schema.sql` before use.
Use a canonical owner-only external root named `nexora-r1-m1-20261218`, with
existing `private`, `logs`, `bin`, `qualification` directories at mode 0700.
Never publish private settings, passwords, certificates, HBA copies or custody
files. Short canonical socket roots are created under `/private/tmp`; settings
and retained state remain in the evidence root. Existing files stop processing
rather than being overwritten.

The five explicit stages are:

```sh
python3 dev/nexora/r1-pilot-bootstrap.py prepare "$R1_EVIDENCE_ROOT"
python3 dev/nexora/r1-pilot-bootstrap.py provision-test "$R1_EVIDENCE_ROOT"
# Run the implemented explicit injected-provider boundary harness on the test DB.
python3 dev/nexora/r1-pilot-bootstrap.py activate-test "$R1_EVIDENCE_ROOT"
# Only after real qualification PASS and isolated test/ACL review:
python3 dev/nexora/r1-pilot-bootstrap.py provision-actual "$R1_EVIDENCE_ROOT"
python3 dev/nexora/r1-pilot-bootstrap.py activate-actual "$R1_EVIDENCE_ROOT"
```

`prepare` requires the built pinned-Go `bin/r1-admin` verifier. Python TLS support is not used: the qualified Go x509/IP/TLS1.3 verifier checks the same trust boundary as the adapter, without disabling verification or changing C38 certificates. Failed preflight settings remain private evidence.

`prepare` verifies the existing running container/image, actual loopback port,
TLS1.3, exact dedicated CA and retained leaf certificate, then creates new R1
credentials and settings exclusively. A stopped container, expired certificate,
changed schema hash or changed TLS/port identity fails closed. It never changes
C38 settings. The source SQL hash is fixed by the reviewable provisioning manifest;
if source changes after preparation, preserve that manifest and prepare an exact
reviewed amendment rather than editing the hash silently.

`provision-test` installs schemas only in the existing test database. It seeds
one authentic retained R0 parent association, a disabled R1 policy/binding/config,
and the exact five fixtures. Its configuration suitability hash refers to an
explicit **SYNTHETIC_TEST_ONLY** report under `private`; this authorizes no real
model and never qualifies the actual database. `private/test-parent.json` records
the authentic chosen parent. The settings are `private/test.json` and
`private/admin-test.json`; actual settings are separate. R1 requests are initially
empty. The boundary harness must explicitly activate its test sources; it may
inject a counted local model receiver. Mark these results as injected tests,
never actual model qualification.

`provision-actual` and `activate-actual` both require the real qualification report
at `qualification-q2/qualification.json` to state PASS. They do not accept the
synthetic test report. Actual source activation is an explicit owner provisioning
action; it does not fabricate a runtime Approval or open a runtime session. A
fresh peer-authenticated R1 admin decision must still open the returned generation.
No automatic restart or unknown-effect replay is allowed.

## Qualification and operational limits

Candidate model: existing local Ollama, `qwen2.5-coder:1.5b`, exact manifest digest
from ADR-017. No alternate model, remote fallback or model download is automatic.
Current installation/server availability must be verified before live work. If
prerequisites are absent, real qualification and the demonstration are BLOCKED;
injected tests remain useful but do not remove that blocker.

Each fixed qualification fixture is invoked once without prompt retries. All five
must pass protocol/usage/identity and exact expected trimmed output checks before
actual activation. The earlier code-analysis semantic FAIL remains a failure;
qualification establishes only these literal synthetic text cases.

Runtime admission is separate from R0 CREATE/READ. Input must exactly match a
qualified fixture. One child per parent and one irreversible dispatch claim;
never replay an unknown claim. Cancellation stops the client wait, not necessarily
the provider. Missing usage stays unknown. Limits, custody, lifecycle, quotas,
lock order and failure semantics are defined in the accepted execution contract.
Local custody does not protect against coordinated malicious same-UID/admin
rollback. No production, Tool/MCP, shell, browser or Workflow claim follows.

## Verification evidence

Record exact source tree identity, toolchain, command/exit, role/resource identity
and PASS/FAIL/SKIP/BLOCKED for unit, architecture, race, SQL/ACL, injected boundary,
real model and operational demonstration separately. Preserve failed fixtures,
HBA before/after and every prior manifest. Do not rerun exhausted R0 one-shot
harnesses or reset old tables. Stop listeners outside inspection and retain all
resources. No completeness claim is made by this guide until actual results are
recorded in the R1 checkpoint and evidence packet.

## Explicit public-certificate renewal

If the retained certificates expire, verification continues to fail closed. The
reviewed renewal plan reuses the existing CA and server private keys without
changing their bytes. It creates only new public CA/server certificates in a
new owner-only private evidence directory, retains the original C38 files and
proves equal old/new certificate public-key fingerprints. This is public
certificate validity renewal, not secret-key rotation. Changed public certificate
identity is explicitly recorded; it is not silently treated as the old leaf.

The reviewable `tls-renewal-plan.json` contains old/new certificate hashes,
validity dates, equal CA/server SPKI proofs and hashes of every retained source
file. It is PREPARED_NOT_APPLIED. The proposed application copies only the new
public server certificate to its unique new filename in the existing PG volume,
sets `ssl_cert_file` to that exact file and reloads configuration. The existing
server key file remains untouched. No container or data volume is recreated.

After reviewing and applying the exact plan, preserve snapshots of all affected
R1 settings files, then amend only public CA bytes/hash and the observed port.
Do not change passwords, socket/state roots, store IDs or journals. Record the
applied disposition in `tls-renewal-review.json` with `status=APPLIED_REVIEWED`,
`keys_unchanged=true`, exact prior manifest server hash, new CA/server hashes
and the relative new server certificate path. The Go verifier checks the new CA,
IP, TLS1.3 chain and exact retained renewed leaf before further stages. C38
settings/evidence remain unchanged. An unreviewed plan or mismatching hash
continues to block admission.
