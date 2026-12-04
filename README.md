# NEXORA

**AI-native Virtual Engineering Organization — governed engineering workflows, agent architecture, and a synthetic Virtual Office.**

NEXORA explores how specialized AI agents and human operators could collaborate on software engineering work while preserving explicit ownership, security boundaries, evidence, and human decision authority.

> **Development status (repository audit: 2026-12-05 JST):** This repository contains Go foundation components, local fixed-fixture demonstrations, a development-only Virtual Office frontend, local model review utilities, architecture decisions, and regression tests. These components **do not constitute an operational autonomous engineering platform or production deployment**.

[Explore the Virtual Office](web/virtual-office/README.md) · [Runtime demonstration](cmd/runtime-demo/README.md) · [Architecture](docs/architecture/ARCHITECTURE.md) · [ADRs](docs/adr/README.md) · [Development governance](DEVELOPMENT_CONSTITUTION.md)

---

## 01 / What exists today

| Area | Repository evidence | Capability boundary |
| --- | --- | --- |
| Go foundation | [`cmd/nexora`](cmd/nexora), [`internal`](internal) | Local HTTP skeleton, domain and identity contracts; not a deployed control plane |
| Run lifecycle | [Runtime implementation records](docs/implementation/phase-03-agent-run-lifecycle.md), [versioned transitions](docs/implementation/phase-04-versioned-run-transition-preparation.md) | Pure local lifecycle and immutable transition preparation; not durable creation or dispatch |
| Virtual Office | [`web/virtual-office`](web/virtual-office/README.md) | React/TypeScript with 2D and Three.js presentation; synthetic data, no operational agents |
| Local runtime demo | [`cmd/runtime-demo`](cmd/runtime-demo/README.md) | Fixed-fixture scenario execution; no authoritative Run commit or workflow orchestration |
| Local model console | [`cmd/model-console`](cmd/model-console/README.md) | Separate local review utility for explicitly submitted text; responses are unverified |
| Architecture & governance | [Architecture context](docs/architecture/ARCHITECTURE.md), [ADR index](docs/adr/README.md) | Decisions and specifications; **acceptance does not imply implementation** |
| Verification evidence | Go test sources; [Virtual Office test notes](web/virtual-office/README.md) | Existing source files and historical local verification reports; not a current GitHub CI pass |

**Important:** The Virtual Office explicitly uses synthetic fixtures. Its task, agent, workflow, review, and approval labels are visual demonstrations, **not operational permissions, execution, or actual approval decisions**.

## 02 / Architecture direction

The following is a **conceptual relationship**, not a diagram of deployed services:

```text
Human operator
     |
     v
Virtual Office (synthetic presentation)
     |
     v
Proposed governed engineering workflows
     |-- Identity, policy and human approval boundaries
     |-- NEXORA-owned Run lifecycle and orchestration contracts
     |-- Tool / MCP integration boundaries
     |-- Sandbox and execution isolation
     `-- Sophia knowledge and retrieval
```

The accepted foundation architecture separates **domain authority** from infrastructure and adapters. It specifies a modular Go control-plane direction, selective service separation where justified, and explicit security, human approval, and audit responsibilities.

- [Architecture context and decision status](docs/architecture/ARCHITECTURE.md)
- [Architecture principles](docs/architecture/principles.md)
- [Accepted foundation ADRs and later bounded decisions](docs/adr/README.md)
- [Development Constitution](DEVELOPMENT_CONSTITUTION.md)

The ADR index is the authoritative source for each decision's status. No diagram or README text grants implementation, deployment, or merge authorization.

## 03 / Explore locally

### Go HTTP skeleton

The root README historically documents a local HTTP skeleton and its liveness/readiness routes:

```sh
go run ./cmd/nexora
```

Default bind: `127.0.0.1:8080`. `GET /health/live` and `GET /health/ready` are **skeleton checks**, not production health guarantees. See [Phase 1 documentation](docs/implementation/phase-01-repository-foundation.md) for environment constraints, safe startup options, and exact verification instructions.

### Run lifecycle demonstration

```sh
go run ./cmd/runtime-demo --scenario=all
```

This uses fixed synthetic fixtures and does not create, authorize, persist, queue, or dispatch real Runs. Review the [runtime-demo guide](cmd/runtime-demo/README.md) before execution, especially its isolated toolchain instructions.

### Synthetic Virtual Office

See the [Virtual Office guide](web/virtual-office/README.md) for supported views, fixture boundaries, pinned dependencies, guarded build steps, browser-test records, and prerequisites.

**Do not install dependencies, start a preview server, or claim a verified deployment merely from this README.** Follow the repository's separate owner-authorization and dependency-availability requirements.

### Local model review console

See [`cmd/model-console/README.md`](cmd/model-console/README.md). The console is a separate loopback-only developer utility. It is **not** an agent operating system, operational approval UI, or trusted assistant; its text answers remain unverified.

## 04 / Engineering verification

Source materials describe focused and historical local checks. For a duly authorized development environment, the Go foundation documentation lists commands such as:

```sh
gofmt -l cmd internal
go vet ./...
go test ./...
go test -race ./...
go build ./...
git diff --check
```

These commands are **reference instructions only**: they were **not executed as part of this documentation candidate**. The Virtual Office's Node/TypeScript/browser checks require its own approved environment and are documented separately. The audited repository does not have a verified `.github/workflows` CI pipeline; do not interpret test source files or historical evidence as current CI status.

## 05 / Governance and boundaries

NEXORA is governed by the [Development Constitution](DEVELOPMENT_CONSTITUTION.md) and [agent instructions](AGENTS.md). The [delivery-driven engineering policy](docs/governance/delivery-driven-engineering-policy.md) requires scope-specific owner approval for consequential work.

- **Architecture decisions are not delivery authorization.** Accepted ADRs do not independently permit implementation or deployment.
- **Local demonstration is not operational capability.** Synthetic Virtual Office states and prepared Runtime candidates grant no authority or real-world effects.
- **Blocked/deferred concerns remain blocked/deferred.** Do not infer durable Run creation/admission/dispatch, production Tool/MCP calls, autonomous code execution, usable approval decisions, PostgreSQL integration, or production deployment from existing prototypes.
- **Preserve evidence and review gates.** Do not claim fresh verification, delete files, force-push, merge, or deploy without the relevant authorization.

For live ownership, unresolved obligations and the latest bounded approvals, consult the individual governance records and accepted ADRs rather than relying on the older historical phase summary.

---

**NEXORA — Build with purpose. Govern with evidence.**