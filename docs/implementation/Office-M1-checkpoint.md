# Office-M1 checkpoint — implementation verified, review open

Status: **Implemented and locally verified; independent review and final merge remain open**. Owner explicitly accepted ADR-018, architecture/implementation/tests, actual read demonstration and conditional reviewed merge after the concrete proposal. Branch `codex/office-run-monitor-m1`, baseline main `bcdf20983342990ad9616f3514ac07909ad7d3c4`. [Contract](Office-M1-run-monitor-contract.md) and [ADR-018](../adr/ADR-018-local-read-only-run-monitor.md) retain the exact scope.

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
- RETAINED FAIL: npm audit reported one critical finding in pinned Vite8.3.5, GHSA-p4f5-76q4-ffq7. Only network-denied guarded builds ran; the Go static serving process does not run Vite. The advisory's dev-server path was not exercised. This is not a dependency patch or general vulnerability waiver; independent assessment/remediation remains open. Do not start Vite dev/preview.
- PASS: all 31 installed package contents compared against exact declared SHA-512 archives. Existing installation lacked two files; existing locked artifacts were materialized without npm install/resolution/lifecycle/version changes. Initial native/TypeScript/archive-shape/cache failures remain recorded.
- PASS: original C38 packet (99 indexed files), original R1 packet (348 indexed files), old R0/R1 runtime row/function hashes and all Docker resource IDs preserved. Actual R1 remains one request/claim/domain session. Two explicit monitor startups each appended only their ordinary non-dispatching custody generation; first browser denial and second successful journey are both retained. No frozen fixture was reset/unfrozen.

## Stop state and evidence

All monitor processes and the existing PostgreSQL container are stopped; model provider was never started. Sockets, pairing files, public renewal certificates, original keys/settings and all resources remain. The expired DB certificate was renewed with the same private keys through a reviewed new-public-file procedure; strict Go CA/IP/leaf verification passed. Prior settings/certificates were preserved.

Owner-only external packet `nexora-office-m1-20261220`: `browser/result.json`, desktop/mobile screenshots, `browser/fault-results.json`, `final-checks.json`, race/vet/build logs, `security-disposition.json`, `npm-audit-summary.json`, `preservation-result.json`, acceptance/handoff/checksum index. No private evidence is published in Git.

## Exact remaining action

Publish the verified finite feature diff as a draft PR targeting main. Obtain genuine independent code/evidence review, including the retained Vite advisory's guarded-build/static-path disposition or a separately approved exact dependency remediation. The assigned reviewer hit usage limits and provided no completed code review. Do not claim a self-review, absence of GitHub checks or owner architecture acceptance is that independent review; do not merge yet. No blind retry of qualification/consumed R1 demonstration or model invocation is needed.

Once review closes with no blocker and applicable protections/checks pass, the owner's conditional normal merge permission is retained. No new category approval is required for ordinary work inside that accepted contract. Any new dependency/native artifact version requires its concrete reviewed amendment; no auto audit-fix, direct main push, force push, auto-merge, branch/file/resource deletion or deployment.
