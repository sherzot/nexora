# ADR-018 — Connect a local read-only Run monitor to current R1 authority

- Status: **ACCEPTED — EXACT OFFICE-M1 LOCAL READ-ONLY SCOPE**.
- Date: 2026-12-19 (Asia/Tokyo).
- Owner direction: identify the next principal delivery, then start connecting the synthetic Virtual Office to actual Run data. This authorizes preparation of the concrete batch; it does not invent acceptance of a new browser authentication/delegation boundary.
- Baseline: merged mission-focused README and completed R1-M1-Q2 on main.

## Explicit owner acceptance

On 2026-12-19 the owner explicitly answered “Ha, tasdiqlayman” after the concrete architecture, implementation, tests and conditional reviewed merge were presented together. This accepts the fixed-scope browser delegation, trusted-loopback synthetic-data limit, ordinary non-dispatching custody generation entry and Office-M1 contract. Earlier proposed wording is retained as decision history; activation remains conditional on actual boundary qualification.

## Context

VERIFIED: [R1 checkpoint](../implementation/R1-M1-checkpoint.md) records one actual successful child Run, current READ enforcement, retained custody, and stopped services. `internal/platform/r1pilot/transport.go` authenticates native Unix clients with kernel peer identity. `web/virtual-office/src/App.tsx` routes synthetic views; `AppShell.tsx` labels the entire workspace synthetic and disconnected. No browser session or real Run route exists. [ADR-014](ADR-014-local-run-admission-pilot.md) explicitly requires a real authentication/authorization contract for browser integration; the old console CSRF token is not authentication.

## Problem

The owner cannot inspect the real backend result inside the Virtual Office. Connecting an unauthenticated browser directly to a native owner's credentials or treating synthetic agent labels as identity would cross an unaccepted trust boundary.

## Decision Drivers

One demonstrable user journey; current authorization before every disclosure; no new inference or Run creation; clear actual-versus-synthetic presentation; bounded local operation; reuse qualified Go/React dependencies and existing PostgreSQL resources.

## Considered Options

| Option | Benefit | Limitation / disposition |
| --- | --- | --- |
| Import a saved evidence JSON into the UI | Small offline presentation slice | Does not enforce current READ or prove a current backend observation; retain only as clearly labelled offline mode if separately requested |
| Paired, fixed-scope local read-only bridge | Actual authorized backend read with one coherent UI slice | New bounded browser delegation must be explicitly accepted; proposed choice |
| Full identity provider, multi-user control plane and remote deployment | Broader identity capabilities | Unnecessary for one local synthetic result; unselected providers/dependencies/deployment |
| Browser controls for Run creation/model dispatch | Visible operational control | Expands authority beyond the requested first connection; excluded |

## Decision

PROPOSED: Office-M1 is a **local, read-only retained-Run monitor** for one already admitted synthetic-text child. It displays current authorized observations of that retained record; it is not an active-agent simulation, new task runner or general browser authority. Implement only after owner acceptance of this ADR and the [batch contract](../implementation/Office-M1-run-monitor-contract.md).

## Detailed Design

### Ownership and data

R1 retains authority for scope, parent/child identity, lifecycle, disposition, effect and nullable usage. The monitor has a fixed owner-private target; the browser cannot supply account, tenant, token, DB connection, filesystem path, model or endpoint. A new Go adapter provides a read-only facade over existing R1 Lookup. It exposes no Issue/Execute/Cancel/Admin method and never opens an R1 execution session.

The facade may use existing `NewPilot` custody initialization only with its existing single non-dispatching local generation journal entry, explicitly recorded as a custody side effect. It must not add a Run, claim, session, provider call, policy update or SQL schema. Opening the existing writer lock can return unavailable if another owner process holds it; M1 must not bypass that lock or invent live Running progress. Further concurrent-writer observation is deferred to a separately reviewed read-snapshot seam.

### Browser authentication and delegation

One Go monitor process serves reviewed static frontend artifacts and a same-origin API, bound only to an OS-assigned `127.0.0.1` port. Its separate owner-only Unix admin socket uses actual kernel peer identity plus provisioned mapping/current R1 READ to issue one pairing code for this fixed target. Being localhost or having a UI role label is not authority.

Proposed bounds: cryptographically random 32-byte pairing code, two-minute expiry, single use, at most three failed attempts before pairing closes. A successful explicit pairing exchanges it for a different 32-byte opaque read-session token, one session, five-minute absolute expiry, no automatic extension. The server binds session scope to the admitted native operator/target; every lookup still performs current R1 READ. Closing the monitor revokes its in-memory session. Browser input never creates a domain Approval.

Pairing code is written exclusively to a new owner-only external file, then deliberately pasted by the owner into the pairing form; never printed in ordinary logs or placed in URL/query/fragment. The read token exists only in server and React memory and travels in an Authorization header. No cookies, browser storage, service worker, reusable login or credentials in Git. No DB password/cert/state root reaches the browser. Successful pairing clears the form.

### Local transport boundary

PROPOSED assurance is trusted-host, loopback-only **synthetic Run data**. HTTP on loopback does not provide TLS confidentiality; this is not remote authentication, hostile-local-host containment or permission to display confidential workloads. Do not install a CA, rotate secrets, expose a LAN listener or silently add HTTPS/browser trust changes. A workload or host-trust change reopens the decision.

Validate the exact configured numeric Host including port; reject forwarded-host/proxy headers, cross-origin requests, foreign/null Origin and foreign Fetch Metadata before lookup. Require a custom same-origin request header for API calls, permit no CORS, and require exact Origin for pairing. For same-origin GET without Origin, require a same-origin Referer plus same-origin Fetch Metadata; no permissive missing-header fallback. Authentication is the scoped session token, not these request-origin checks. Bound pairing JSON, compare secrets without timing leakage, and never log authorization material.

### Read contract and UI

`POST /api/pair` accepts only the pairing code and returns the ephemeral session. `GET /api/run` has no target query parameters and returns one versioned DTO: parent, child, lifecycle, nullable outcome, effect, nullable input/output usage, text and server observation time. Observation time is not a lifecycle event timestamp. Unknown fields/versions, malformed payloads, extra query parameters and invalid state combinations fail closed. Full private canonical material, internal request token and DB/custody details are omitted.

Poll at most once per five seconds, one request in flight, only while the Run page is visible. Proposed caps: 1 KiB pairing body, 32 KiB read response, three-second upstream read timeout, no SSE/WebSocket or background cache. These are design limits, not measured service-level guarantees.

The new Run Monitor route is visually separate from the synthetic Office. Show actual retained identity/state, effect, unknown usage and observation time. Render text through React text nodes. On denied, expired, malformed or unavailable response, immediately clear protected data and show the actual failure; never substitute fixture data. Stop polling and clear sensitive React state on route exit, hidden page and expiry. Already disclosed data cannot be unlearned or protected against an authorized screenshot.

Set no-store for API responses, restrictive self-only CSP, no framing, no external assets and no content sniffing. Existing synthetic views keep their original notices. The monitor route states real backend observation of a synthetic workload; no fabricated task progress, agent motion or approval status.

## Alternatives Analysis

The paired bridge demonstrates current authority and a usable interface with no provider/dependency purchase. The chosen first scope uses retained results and accepts possible observer unavailability under the existing custody lock rather than weakening concurrency guarantees. A static import is simpler but does not close the current-READ journey. Full enterprise identity and dispatch controls require independent delivery contracts.

## Consequences

Positive: real authorized data becomes visible; UI and owner authority remain distinct. Negative: manual pairing, short sessions and trusted-host HTTP restrictions; no active-writer monitoring guarantee. Risks: malicious same-UID/admin or compromised same-origin application can steal in-memory bearer material; this trust class must be explicitly accepted. Current READ prevents future server disclosure, not revocation of already observed information.

## Security Considerations

No model, shell, repository write, Tool/MCP or workflow operation. No new database role/schema; current execute policy stays disabled. Browser authorization cannot override a revoked R1 READ. Admission/pairing and all denial paths need actual boundary tests before the real read demonstration. No authentication/security PASS is asserted by this document.

Reference rationale: [OWASP CSRF prevention](https://cheatsheetseries.owasp.org/cheatsheets/Cross-Site_Request_Forgery_Prevention_Cheat_Sheet.html) separates request-origin defenses from authentication; [OWASP CORS security](https://cheatsheetseries.owasp.org/cheatsheets/CORS_Security_Cheat_Sheet.html) recommends exact full-origin validation. These references support the proposed controls, not verification of this unimplemented adapter.

## Operational Considerations

Reuse the one qualified PostgreSQL container; keep Ollama stopped. One monitor process plus explicit short-lived native admin pairing command; no new image/container/network/volume, dependency, SQL migration or cloud service. Existing certificate expiry still fails closed at R1's PostgreSQL connection; renewal requires its exact reviewed preservation procedure, never weakened TLS. Static artifacts must match the reviewed guarded build manifest; never proxy a development server or serve arbitrary paths. Owner-private resources and logs stay outside Git.

## Evolution / Exit Strategy

Stop monitor and retain evidence on failure; no deletion, unfreeze, replay or automatic repair. A later proposal may add active-writer snapshots, multi-Run search, broader identity or command UI. None is implied here. No new R0/R1 operational demonstration or model qualification is repeated to populate the UI; use the existing completed child under current READ.

## Development Constitution Compliance

Preparation is owner-directed. Sections 3/9 require exact owner acceptance of the new browser delegation, trusted-loopback synthetic-data assurance and bounded custody-generation side effect before affected implementation. This is not an additional skill-created approval gate. No prior ADR is silently superseded; ADR-017 remains confined to its existing inference scope.

## Related Decisions

ADR-001/002 (Go/ownership), ADR-003 (Run), ADR-009/010 (authority/approval), ADR-011 (evidence), ADR-014/016/017 (native admission/inference/custody); [Office-M1 checkpoint](../implementation/Office-M1-checkpoint.md).
