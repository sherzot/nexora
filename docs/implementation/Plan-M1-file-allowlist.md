Owner explicitly accepted the following finite implementation allowlist with tests/conditional qualification/demo and reviewed PR merge. Earlier preparation-only statements are historical. No new dependency/DB/Docker permission.

# Plan-M1 finite file allowlist

Status: preparation authorized; implementation NOT authorized until exact ADR-019/contract acceptance. No dependency, SQL, DB/Docker, provider or Git publication permission inferred.

## Current preparation — exactly these paths

```text
AGENTS.md
docs/adr/README.md
docs/adr/ADR-019-bounded-local-engineering-plan.md
docs/implementation/Plan-M1-contract.md
docs/implementation/Plan-M1-file-allowlist.md
docs/implementation/Plan-M1-checkpoint.md
docs/implementation/plan-m1/prompt.txt
docs/implementation/plan-m1/plan.schema.json
docs/implementation/plan-m1/qualification-fixtures.json
```

The three plan-m1 files are static specification/fixture data, not executed model code. Fixture/prompt/schema files are expressly requested preparation outputs. Their SHA256 identities are frozen in the external preparation packet; acceptance refers to exact reviewed bytes. No production code changes now.

## Proposed post-acceptance implementation — enumerated files

```text
cmd/plan-brief/main.go
cmd/plan-brief/main_test.go
cmd/plan-brief/README.md
internal/platform/planbrief/model.go
internal/platform/planbrief/model_test.go
internal/platform/planbrief/codec.go
internal/platform/planbrief/codec_test.go
internal/platform/planbrief/job.go
internal/platform/planbrief/job_test.go
internal/platform/planbrief/client.go
internal/platform/planbrief/client_test.go
internal/architecture/dependencies_test.go
web/virtual-office/src/task-brief/model.ts
web/virtual-office/src/task-brief/plan.ts
web/virtual-office/src/views/TaskBrief.tsx
web/virtual-office/src/styles/task-brief.css
web/virtual-office/tests/task-brief.test.mjs
web/virtual-office/tests/task-brief-browser.mjs
web/virtual-office/tests/plan-brief.test.mjs
web/virtual-office/README.md
README.md
```

Current preparation paths may additionally receive truthful implementation/checkpoint status updates after acceptance. No further file is implicit. Record concrete need and owner scope decision before adding a material new boundary. Prompt/fixture/limit changes after live qualification freeze require a new owner-reviewed batch; never rewrite executed fixtures.

No changes: package.json/lock/native guards; existing R1/r1ollama/Run Monitor behavior; old Accepted ADR bodies; SQL/schema/bootstrap; frozen fixtures/evidence; Docker or provider/systemwide configuration. External owner-only source/build/test/evidence/job files are not Git publication contents. New evidence roots are allowed only for preparation text/hash records now; no live slot initialization until accepted implementation.
