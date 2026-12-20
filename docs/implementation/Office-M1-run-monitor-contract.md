# Office-M1 — Actual retained Run monitor

Status: **OWNER-ACCEPTED EXACT OFFICE-M1 SCOPE; IMPLEMENTATION IN PROGRESS**. Owner directed starting the next principal slice connecting the synthetic Virtual Office to real Run information. [ADR-018](../adr/ADR-018-local-read-only-run-monitor.md) contains the concrete proposed trust boundary.

## Demonstrable outcome

Open Virtual Office, explicitly pair the browser through the local native owner's read delegation, and inspect the existing completed R1 child: its real parent/child identity, state, outcome, effect, observed usage and literal output. The view proves a current authorized read, labels the synthetic workload and shows denial/disconnection truthfully. It does not launch new work or animate invented progress.

## Approved preparation / proposed implementation

Current work creates only this contract, Proposed ADR, checkpoint and their navigation/authorization entry. After exact acceptance, deliver one coherent Go read-only bridge + React page + boundary tests + one actual read-only browser demonstration. No new dependency or SQL/Docker topology is proposed. No changes to old evidence, accepted ADR bodies, frozen fixtures, existing results or current execute=false policy.

## Finite allowlist

Current preparation:

```text
AGENTS.md
docs/adr/README.md
docs/adr/ADR-018-local-read-only-run-monitor.md
docs/implementation/Office-M1-run-monitor-contract.md
docs/implementation/Office-M1-checkpoint.md
```

Proposed post-acceptance implementation (brace entries enumerate filenames):

```text
cmd/run-monitor/{main.go,main_test.go,README.md}
internal/platform/runmonitor/{config.go,config_test.go,session.go,session_test.go,server.go,server_test.go,integration_test.go}
internal/platform/r1pilot/{observer.go,observer_test.go}
internal/architecture/dependencies_test.go
web/virtual-office/src/App.tsx
web/virtual-office/src/components/AppShell.tsx
web/virtual-office/src/views/RunMonitor.tsx
web/virtual-office/src/run-monitor/{client.ts,model.ts}
web/virtual-office/src/styles/run-monitor.css
web/virtual-office/tests/{run-monitor.test.mjs,run-monitor-browser.mjs}
web/virtual-office/README.md
```

Only existing R1 package functions are accessed through a new read-only facade; existing storage/SQL/CLI behavior is not rewritten. No new generic backend domain or package dependency. Additional necessary paths require a recorded concrete amendment before editing. Guarded frontend build output and private pairing/session/settings are external/ignored evidence, not added to Git. No arbitrary asset path serving: only a reviewed build-manifest allowlist.

## Acceptance

| ID | Required evidence |
| --- | --- |
| M01 | Existing completed child is read from actual R1 under current rights; IDs/output match retained Q2 record; no fixture fallback |
| M02 | Real native kernel peer + provisioned mapping/current READ required before pairing issuance; wrong UID/scope denied |
| M03 | Unpaired, expired, reused and wrong code/session denied; target substitution and extra keys/query denied; three invalid attempts close pairing |
| M04 | Wrong Host/port, proxy headers, foreign/null/missing origin evidence and cross-origin embedding fail before owner lookup; no CORS |
| M05 | Current READ revoke clears output on next observation; restore allows a fresh authorized read; unknown nullable usage never becomes zero |
| M06 | No Issue/Execute/Cancel/Admin method reachable from browser or read facade; actual DB Run/claim/session counts and provider POST count unchanged |
| M07 | Backend down, owner custody busy, timeout, malformed response and route/visibility change clear protected UI state; observation time never becomes fabricated event history |
| M08 | Model text is inert text; no raw HTML, credentials, tokens in URLs/logs/DOM/storage; no-store/CSP/frame protections verified |
| M09 | One-session/five-minute/two-minute/three-attempt/body/response/poll/timeout bounds verified with controlled clocks and actual transport checks |
| M10 | Existing synthetic routes and notices unchanged; keyboard/mobile/reduced-motion interaction and browser regression pass |
| M11 | Focused Go + relevant race/architecture, frontend typecheck/test/guarded build and actual browser read journey pass with exact commands/source evidence |
| M12 | Existing R0/R1 rows/claims/evidence and all Docker IDs preserved; only declared startup custody generation recorded; all listeners stopped/resources retained |

Actual acceptance tests may temporarily change only current R1 READ through its authorized owner function, record both revisions and restore read=true/execute=false. No new model call, Run, claim, admin execution session, DB schema, role/password rotation, fixture reset or destructive cleanup. If READ cannot be tested without violating this finite boundary, stop for a concrete amendment rather than bypass it.

## Verification order

1. Verify exact source/tool/dependency identities and approved architecture/allowlist. Missing frontend artifacts are BLOCKED, not permission to install silently.
2. Implement facade/session/server and UI together; isolated negative tests before actual DB/browser reads.
3. Run focused Go/race/architecture plus frontend typecheck/tests/guarded build. Verify reviewed asset manifest and no external requests.
4. Confirm current retained resource/TLS identity; start only required existing DB and new read-only monitor. Keep model provider off.
5. Perform one actual browser read of the retained result plus current READ-denial/restoration checks; preserve raw evidence and failures.
6. Stop listeners/container, retain pairing files/state/evidence without deleting them; all in-memory sessions expire/revoke on stop.
7. Independent code/evidence review, exact checkpoint/handoff/index. Preparation/start direction alone grants no merge. If the owner accepts the complete decision below, publish the verified feature branch, open a draft PR targeting main, then perform a normal merge only after actual acceptance, independent review and applicable GitHub requirements. No auto-merge, direct main push, bypass, deletion or deployment.

## Owner decision prepared

Accept ADR-018's exact fixed-scope browser read delegation, trusted-local HTTP synthetic-workload limitation, one non-dispatching R1 custody-generation entry, finite implementation allowlist and M01–M12. This authorizes implementation and the bounded actual **read** demonstration only; it creates no arbitrary prompt, dispatch, repository/Tool permission or remote deployment authority. The complete proposed approval also authorizes a verified feature commit/push on `codex/office-run-monitor-m1`, a draft PR targeting `main`, and conditional normal merge after M01–M12, independent review and applicable protections/checks. No direct main push, force push, auto-merge, branch/file/resource deletion or deployment. This publication permission takes effect only if the owner explicitly accepts this complete decision, not from preparation alone.

## Implementation compatibility note

The existing React/Three.js synthetic presentation requires CSS style attributes. CSP keeps scripts strictly self-only and permits only CSS inline attributes for those existing views; no inline script, external resource or raw model HTML is admitted. Static reviewed bytes are cached at startup after manifest hash checks, avoiding post-admission path substitution. Browser secret/session data remains memory-only.

The synthetic index document keeps its existing `connect-src 'none'` meta policy. The guarded build's verified index is deterministically copied to an external reviewed `monitor.html`, changing only that directive to `connect-src 'self'`. Its input/output hashes and exact transformation are recorded, and both documents enter the explicit asset manifest. Run Monitor navigation performs a full document navigation; returning to synthetic Office reloads its original network-denying document. The server never removes CSP or rewrites admitted bytes at request time. This resolves the initial browser CSP denial without widening synthetic-document networking.
