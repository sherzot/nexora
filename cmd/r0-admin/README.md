# Local R0 administration

See the [operational guide](../../dev/nexora/README.r0-pilot.md). Admin and admission
have distinct restricted DB roles and private settings. Kernel account evidence,
current owner policy and exact scope are all required; no UID0/default-admin path.

- `r0-admin init <private-admin-settings> <locale>` explicitly initializes a NEW
  empty local journal/checkpoint/store identity. It does not activate source
  grants, invent a principal, or repair a missing/occupied store.
- `r0-admin open <private-admin-settings> <fresh-generation> <locale>` records a
  durable exact decision and consumes it under current DB authority. The DB
  immutably binds the local store; nonempty history cannot be rebound to a fresh
  store. A generation cannot be reused, and restart never automatically opens.

Locale is `uz`, `en`, `ja` or `ru`. Local custody does not isolate malicious
same-UID/host administrators; it is not independent custody or human attestation.
This command does not grant a general permission, create domain Approval, run a
model, enable Tool/Execution, deploy, delete data or register a background service.
