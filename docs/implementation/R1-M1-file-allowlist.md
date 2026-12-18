# R1-M1 finite file allowlist

Status: OWNER-ACCEPTED implementation boundary, 2026-12-18. Baseline `b73ec6e`; [contract](R1-M1-execution-contract.md) and [ADR-017](../adr/ADR-017-bounded-local-r1-text-inference.md) control behavior. Brace entries enumerate exact filenames; they are not open directory permissions.

## Current preparation (only these paths may change)

```text
AGENTS.md
docs/adr/README.md
docs/adr/ADR-017-bounded-local-r1-text-inference.md
docs/implementation/R1-M1-execution-contract.md
docs/implementation/R1-M1-file-allowlist.md
docs/implementation/R1-M1-schema.draft.sql
docs/implementation/R1-M1-checkpoint.md
```

## Subsequent implementation after exact protocol acceptance

```text
internal/r1security/{policy.go,policy_test.go}
internal/r1definition/{configuration.go,configuration_test.go}
internal/runtime/{inference.go,inference_test.go}
internal/inference/{service.go,service_test.go}
internal/platform/r1pilot/{config.go,config_test.go,codec.go,codec_test.go,transport.go,transport_test.go,storage.go,storage_test.go,sources.go,sources_test.go,custody.go,custody_test.go,admin.go,admin_test.go,integration_test.go}
internal/platform/r1ollama/{client.go,client_test.go}
cmd/r1-pilot/{main.go,main_test.go,README.md}
cmd/r1-admin/{main.go,main_test.go,README.md}
internal/architecture/dependencies_test.go
dev/nexora/{r1-pilot-schema.sql,r1-pilot-bootstrap.py,README.r1-pilot.md}
```

The seven preparation paths may be updated with actual acceptance/evidence without erasing historical proposed status. No edits to existing R0 implementation files are planned. The R1 schema source adds only the narrow R0-owned parent-export function and reviewed owner-function grants described in the contract; existing function bodies stay unchanged. No changes to legacy Run/snapshot JSON, developer probe, frontend, existing compose manifests, dependencies/go.mod/go.sum or Accepted ADR bodies are planned. If a necessary implementation change falls outside this finite boundary, record the concrete reason and exact scope amendment before editing; owner category permission for dependencies/resources is retained but is not a reviewed choice of a particular artifact.

External R1 evidence root proposal: a NEW owner-only `Documents/nexora-r1-m1-20261218` directory; collision stops without overwrite. Private credentials/journal/checkpoint are excluded from public evidence index. Preserve the finalized C38 packet. New R1 database roles/schemas are additive within the existing container only; concrete role/password/TLS/HBA provisioning manifest precedes application. No new Docker image, container, volume or network is planned.

## Explicit continuation resource amendment

The PR #56 continuation request and existing necessary-resource permission cover the six exact new test DBs listed in contract section11, in the same container, external target-only overlays/factory evidence and same-key public-certificate renewal. No additional production source paths, dependency upgrade, production DB selector, operational authority or frozen-store recovery is added. Existing R0 source files remain byte-identical.
The same existing integration-test file and external target-only overlays cover `nexora_r1_m1_protocol_20261218`, the exact post-review regression fixture described in the contract. No additional repository path is added.
