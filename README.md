# NEXORA

**An AI-native virtual engineering organization, directed by people.**

NEXORA's mission is to help people turn ideas into working software through coordinated teams of specialized AI agents. It brings project planning, architecture, implementation, testing, security and review into a shared engineering workspace, with explicit human direction, clear responsibilities and verifiable outcomes.

The long-term goal is a virtual engineering organization that can carry work from an initial request through delivery, while keeping consequential decisions under human control. The Virtual Office makes that work visible; the platform provides the underlying identity, workflow, execution and evidence boundaries.

[Vision & architecture](docs/architecture/ARCHITECTURE.md) · [Virtual Office](web/virtual-office/README.md) · [Current delivery checkpoint](docs/implementation/R1-M1-checkpoint.md) · [Architecture decisions](docs/adr/README.md) · [Contributing](AGENTS.md)

## Why NEXORA

Software delivery involves more than generating code. Requirements, design choices, implementation, tests, security checks and review need to stay connected. NEXORA aims to make that collaboration understandable and accountable, so people can direct the work, inspect its progress and judge its results.

Its intended teams include project management, architecture, backend, frontend, QA, security, platform and review specialists. Each role has an explicit responsibility; access and authority depend on current policy and approved scope.

## What we are building

| Goal | Intended experience |
| --- | --- |
| Human-directed collaboration | People set objectives, define constraints and approve consequential actions. |
| Specialized AI teams | Agents coordinate around engineering responsibilities and shared delivery goals. |
| Visible engineering work | A Virtual Office presents tasks, progress, ownership and outcomes in one workspace. |
| Governed execution | Identity, permissions, approvals and isolation constrain what each operation may do. |
| Verifiable delivery | Tests, reviews, immutable attribution and retained evidence support completion claims. |
| Organizational knowledge | Sophia's planned knowledge and retrieval responsibilities support continuity across work. |

These describe the product direction. The implementation status below identifies what has been delivered so far.

## Current implementation

**Development stage: foundation components, a synthetic Virtual Office and verified bounded local pilots.** The complete autonomous engineering organization remains a product goal; production deployment and general-purpose agent execution are outside the delivered scope.

| Area | Available today | Evidence and boundary |
| --- | --- | --- |
| Go foundation | Domain and identity contracts, local HTTP skeleton, Run lifecycle and immutable transition preparation | [Architecture](docs/architecture/ARCHITECTURE.md), [transition preparation](docs/implementation/phase-04-versioned-run-transition-preparation.md) |
| Virtual Office | React/TypeScript 2D/3D presentation, read-only Run Monitor and human-authored Task Brief import/export | [Frontend guide](web/virtual-office/README.md); its agents, tasks and approval displays use synthetic fixtures |
| Local R0 pilot | Scoped Created-only Run admission and durable PostgreSQL records | [R0 pilot guide](dev/nexora/README.r0-pilot.md), [merged delivery](https://github.com/sherzot/nexora/pull/55) |
| Local R1 pilot | Scoped local text inference, one child per parent, irreversible dispatch claim, cancellation and retained custody evidence | [R1 checkpoint](docs/implementation/R1-M1-checkpoint.md), [merged delivery](https://github.com/sherzot/nexora/pull/56) |
| Developer utilities | Fixed-fixture Runtime scenarios and a separate local model review console | [Runtime demo](cmd/runtime-demo/README.md), [model console](cmd/model-console/README.md) |
| Architecture and governance | Accepted decisions, bounded delivery contracts and human approval requirements | [ADR index](docs/adr/README.md), [Development Constitution](DEVELOPMENT_CONSTITUTION.md) |

The latest R1 delivery passed five exact local model qualification fixtures once each and completed one real marker demonstration. Two concurrent requests for the same token produced one child Run and one provider call. Four-language historical lookup, conflict rejection and current READ revocation were verified. The earlier failed qualification remains retained in the evidence history.

Those results establish the recorded local synthetic-text scope. They do not establish general coding quality, production readiness, arbitrary Tool/MCP execution or autonomous end-to-end software delivery. Synthetic Office views remain separate from the actual read-only Run Monitor and local human-authored Task Brief. Task Brief validates documents; it does not approve or dispatch work. See the [R1 checkpoint](docs/implementation/R1-M1-checkpoint.md) for exact verification, operational stop state and custody limitations.

## Architecture direction

The intended flow connects human goals to accountable engineering outcomes:

```text
Human direction and approved scope
                |
                v
Coordinated engineering roles and workflows
                |
                v
Policy-controlled Run and execution boundaries
                |
                v
Tests, review, retained evidence and delivery
```

The Virtual Office is the presentation layer. Domain authority stays with the relevant platform owners, independently of what the interface displays. The architecture follows inward dependencies, explicit ownership and selective service separation where workload or isolation needs justify it.

Read the [architecture context](docs/architecture/ARCHITECTURE.md), [principles](docs/architecture/principles.md) and [ADR index](docs/adr/README.md) for the distinction between accepted design and implemented capabilities.

## Explore locally

Start with the guide for the component you want to inspect. The root Go module currently requires **Go 1.27.5**; frontend and operational pilots have separate environment and dependency requirements.

| Component | Guide |
| --- | --- |
| Local HTTP skeleton | [Phase 1 foundation](docs/implementation/phase-01-repository-foundation.md) |
| Fixed-fixture Run scenarios | [Runtime demonstration](cmd/runtime-demo/README.md) |
| Synthetic 2D/3D workspace | [Virtual Office](web/virtual-office/README.md) |
| Local text review utility | [Model console](cmd/model-console/README.md) |
| Scoped PostgreSQL admission | [R0 pilot](dev/nexora/README.r0-pilot.md) |
| Qualified local text inference | [R1 pilot](dev/nexora/README.r1-pilot.md) |

Operational guides describe deliberately bounded, stateful journeys. Consult their current checkpoints before execution; completed demonstrations and frozen fault fixtures must be preserved rather than reset or replayed.

## Verification and contributions

Verification is part of delivery. The latest R1 checkpoint records focused race and architecture checks, static analysis, builds, the full Go suite, real SQL fault tests, model qualification and the operational demonstration. These are retained local results; this repository has no configured GitHub Actions checks for that delivery.

Contributions follow the [Development Constitution](DEVELOPMENT_CONSTITUTION.md), [contributor instructions](AGENTS.md) and [delivery-driven engineering policy](docs/governance/delivery-driven-engineering-policy.md). Work stays within a concrete approved scope, respects accepted architecture, preserves evidence and reports actual verification and remaining uncertainty.

**NEXORA — Build with purpose. Govern with evidence.**

Task Brief: see the [Task-M1 contract](docs/implementation/Task-M1-contract.md) and [checkpoint](docs/implementation/Task-M1-checkpoint.md).

Plan-M1 engineering-plan generation remains **unqualified/blocked after Q01**. Counter integration and offline plan review are implemented; see the [Plan-M1 checkpoint](docs/implementation/Plan-M1-checkpoint.md). No autonomous execution or planning-quality PASS is implied.

Latest Q2: codec/framing fixes passed tests; Q01 qualified, Q02 failed empty step acceptanceIDs and insufficient concrete CSV tests. Batch frozen, remaining cases/demo not run, PR61 merge blocked. Prior Q1 failure retained; no automatic retry or model substitution.
