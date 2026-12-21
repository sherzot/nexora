# Vite critical finding remediation

Status: **Implemented, qualified and independently reviewed; publication pending**. Owner explicitly directed fixing the critical Vite finding, necessary dependency updates/tests, independent review and normal PR merge, with no DB or Docker resource changes. Baseline main is the completed Office-M1 merge `613ccf1c0efc46c55e0a36eb15ba5b4d055b0f93`; branch `codex/vite-critical-remediation`.

## Concrete dependency decision

[GHSA-p4f5-76q4-ffq7](https://github.com/advisories/GHSA-p4f5-76q4-ffq7) affects the retained Vite8.3.5 and names8.3.7 as patched. The fetched registry record for8.3.7 requires Rolldown~1.2.18; choose the upstream-compatible patch line, not an unavailable1.2.17 override. Necessary transitive and platform-binding changes must be enumerated from the actual lock diff. Rolldown was already an installed transitive build dependency explicitly consumed by the native guard. Promote it to an exact devDependency1.2.18 to select the minimum supported fixed native artifact. This avoids npm floating to1.2.19 and introducing its extra WASM fallback graph, or a scoped override nesting the guarded artifact. Preserve all unrelated direct pins. This is an exact security maintenance amendment to historical C11 pins, not an architecture change or general upgrade permission.

Finite scope: this record, AGENTS.md scope reference; frontend package.json/package-lock.json; scripts/native-guard.cjs and guarded-build.cjs; tests/native-guard.test.cjs and tests/vite-remediation-browser.mjs; web/virtual-office/README.md; cmd/run-monitor/README.md; Office-M1 checkpoint navigation/status annotation. Preserve historical records/evidence and accepted ADR bodies. Any extra source path requires a concrete reason recorded before editing.

## Qualification and acceptance

Before native execution, verify declared archive SHA-512, package identity and extracted native binary SHA-512; record native provenance before changing the exact guard pin. Use the existing qualified Node22.18.0 and sandboxed build. Keep the two-admitted-bindings/one-optional-denial policy, filesystem/hash enforcement and network denial. No lifecycle scripts or automatic audit-fix. A fresh isolated node_modules tree may be materialized from verified archives; preserve older trees.

Require: precise manifest/lock/native delta; native guard positive/negative tests (including old binding denial); typecheck, affected frontend/unit/regression tests; guarded build with exact audited native loads; static browser regression without DB/Docker/model connection; fresh audit showing the critical finding absent; independent code/evidence review and normal exact-head PR merge under applicable protections. Do not claim exploit verification from an audit result; no exploit payload is required.

DB/Docker actions are read-only inventory comparison only. Never start/stop/create/delete/configure resources or connect to DB for this batch. No model calls or consumed R1/Office operational demonstrations. New browser tests use explicit injected API fixtures/static artifacts. External owner-only packet retains original finding, actual commands/failures, source/tool/archive identities, review, publication, handoff and checksums. No secret/settings copied into Git.

## Verified result and checkpoint

Vite8.3.7 and exact Rolldown1.2.18 are qualified. The 55 non-root package identities remain the same; 22 lock records including the root change. Fifteen platform bindings follow Rolldown; its required OXC types become0.156.0. Vite requires PostCSS^8.5.32; the selected compatible lock resolves8.5.35, whose metadata requires source-map-js^1.3.0 (resolved1.3.0). Nanoid retains its version/integrity with metadata changes. Unrelated direct pins remain unchanged. Rejected floating/nested resolution candidates are retained externally; neither was executed.

All 31 selected host package archives passed declared SHA-512 and identity checks before native execution. The new native SHA-512 is `d374a3805b5fbd525fec65bdf58255de4540fec63f429bf009215791dbc4630255d59d05d47bd72d3cae81a7deff04eb49322bb22cc2d1fca4b53c316f7600f1`; lock SHA-256 is `4bfabd995028679886c84ebeb922dac79007fb8525d70ff8baceb1327d2c0afd`. Existing native enforcement remains; only the qualified Rolldown identity/hash and reviewed lock hash change.

Observed PASS: 22 focused guard tests including denial of the old binding before loading; typecheck; 80 frontend suite tests; fixture integrity; fresh npm audit (zero findings in every severity); guarded build (two admitted native loads, one expected optional denial). The existing renderer chunk-size warning remains. Static system-Chrome regression passed actual Three.js WebGL, keyboard selection, theme, 2D/3D toggle, directory filter, task board and mobile fallback, plus five injected Run Monitor cases. No actual DB/API/model operation or Vite dev server ran. Go/DB integration and operational demonstrations were not repeated because backend/application source and operational scope did not change.

Independent read-only review found no verified blocker and independently rehashed all31 archives with zero mismatches. It reviewed exact pins, necessary transitive deltas, native enforcement, tests and browser evidence. This is agent review, not an invented GitHub human approval or hosted CI result. The named finding is closed for the declared graph; no general vulnerability certification or exploit-test claim is made.

Owner-only packet: `nexora-vite-remediation-20261220`, containing qualification, retained candidate locks, command logs, audit, browser results/screenshots, Docker inventory comparison, review, publication and checksum index. Older Office/R1/C38 evidence remains untouched. Exact publication SHAs and final preservation results are recorded externally after normal PR merge, avoiding a self-referential commit claim.

Next action: publish this finite reviewed change as a draft PR, inspect current checks/protections and exact head, mark ready, and normally merge under the owner's existing authorization. Preserve branch and worktrees; no deployment or resource action follows.
