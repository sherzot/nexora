# Office-M1 checkpoint — verified release candidate

Subsequent status: Office-M1 merged in PR #58. The separate [Vite remediation](../governance/Vite-critical-remediation.md) patches the dependency finding below; this checkpoint and its original FAIL remain historical evidence.

Status: **Implemented, locally verified and independently reviewed for the accepted bounded workload**. This record precedes the authorized normal merge; exact head/main SHAs and observed publication outcome are retained externally and in GitHub. Owner explicitly accepted ADR-018, architecture/implementation/tests, actual read demonstration and conditional reviewed merge after the concrete proposal. Branch `codex/office-run-monitor-m1`, baseline main `bcdf20983342990ad9616f3514ac07909ad7d3c4`. [Contract](Office-M1-run-monitor-contract.md) and [ADR-018](../adr/ADR-018-local-read-only-run-monitor.md) retain the exact scope.

## Completed outcome

A dedicated Run Monitor document/page shows the existing actual R1 child through a native owner-paired read-only bridge. No new Run, claim, domain session, model call, schema, role, dependency version or Docker topology was introduced. Final current policy is execute=false/read=true.

Implemented: fixed-target R1 read facade, owner-private config and reviewed cached assets, Unix kernel-peer pairing/current READ, single-use two-minute code/three-attempt cap, one five-minute in-memory read session, exact local Host/origin/custom-header checks, per-read current rights, bounded/serialized queries, strict DTO/client and clearing UI. Credentials/tokens never enter URLs, Git or browser persistent storage. Existing synthetic views remain explicitly synthetic.

The first real browser attempt was denied by the original synthetic document's `connect-src 'none'`. That failure is retained. The corrected entry uses a separately hash-reviewed derived monitor document with only connect-src changed to self; the original synthetic index stays unchanged. Full-document navigation restores the original CSP on returning to Office. No runtime server rewriting or global CSP relaxation.

## Verification actually observed

- PASS: focused Go race/architecture tests, vet and executable build. Initial test-fixture directory mode and unkeyed test literals were fixed; no guard relaxed.
- PASS: 27 isolated TypeScript DTO/client cases, TypeScript typecheck and original frontend fixture suite.
- PASS: guarded frontend build with exactly two approved native loads and one expected optional denial. Existing renderer chunk-size warning remains; no unrelated optimization.
- PASS: actual system-Chrome journey through native peer → session → real R1/PostgreSQL historical read; keyboard, desktop/mobile, same child/output, READ revocation cleared text and restoration permitted a fresh authorized read; no storage/cookies/external page requests.
- PASS: separately injected API browser cases for inert markup, visibility-event fixture, malformed response, unavailable backend and expiry. These are UI fault tests, not DB-authority verification.
- PASS: final full Go suite and module verification; scoped Go vulnerability scan returned zero finding objects.
- RETAINED FAIL: npm audit reported one critical finding in pinned Vite8.3.5, GHSA-p4f5-76q4-ffq7. Only network-denied guarded builds ran; the Go static serving process does not run Vite. The advisory's dev-server path was not exercised. This is not a dependency patch or general vulnerability waiver; independent code/evidence review confirmed that the advisory route is absent from the qualified guarded-build/Go-static path, with no verified Office merge blocker. Remediation remains required before any Vite dev workload; do not start Vite dev/preview.
- PASS: all 31 installed package contents compared against exact declared SHA-512 archives. Existing installation lacked two files; existing locked artifacts were materialized without npm install/resolution/lifecycle/version changes. Initial native/TypeScript/archive-shape/cache failures remain recorded.
- PASS: original C38 packet (99 indexed files), original R1 packet (348 indexed files), old R0/R1 runtime row/function hashes and all Docker resource IDs preserved. Actual R1 remains one request/claim/domain session. Two explicit monitor startups each appended only their ordinary non-dispatching custody generation; first browser denial and second successful journey are both retained. No frozen fixture was reset/unfrozen.

## Stop state and evidence

All monitor processes and the existing PostgreSQL container are stopped; model provider was never started. Sockets, pairing files, public renewal certificates, original keys/settings and all resources remain. The expired DB certificate was renewed with the same private keys through a reviewed new-public-file procedure; strict Go CA/IP/leaf verification passed. Prior settings/certificates were preserved.

Owner-only external packet `nexora-office-m1-20261220`: `browser/result.json`, desktop/mobile screenshots, `browser/fault-results.json`, `final-checks.json`, race/vet/build logs, `security-disposition.json`, `npm-audit-summary.json`, `preservation-result.json`, acceptance/handoff/checksum index. No private evidence is published in Git.

## Review and publication disposition

Independent read-only code/evidence review of feature head `7b7eb54434f5fdc16e68de867d48aefa72f7858e` found no verified blocker in the observer, native/browser session, current READ, strict input/asset boundaries, bounded work or protected-data clearing. It independently inspected the primary Vite advisory and confirmed its dev-server route is absent from the exercised sandboxed-build/Go-static path. The critical finding is retained and unpatched; this is a workload-specific disposition, not a vulnerability waiver. No GitHub human approval or hosted CI PASS is invented.

The first review attempt hit usage limits. Later the authoritative usage API allowed ordinary work; the same reviewer resumed without model/tier/reset-credit changes and completed review. The earlier failure is retained. M01–M12 are verified within their recorded layer/scope limits, including the separately injected browser fault cases.

Publish the checkpoint update and normally merge the reviewed PR only after exact-head/protection/check inspection, using the owner's retained conditional merge permission. Exact resulting publication state/SHAs belong to the external publication record and GitHub, avoiding a self-referential commit claim here. No further implementation or model work is needed for this batch.

Future Vite development-server usage requires a concrete dependency/native-artifact remediation batch. No auto audit-fix, direct main push, force push, auto-merge, branch/file/resource deletion or deployment. Current operational stop state and evidence remain the handoff for any subsequent owner-approved work.
