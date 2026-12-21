# Task-M1 checkpoint

Status: implemented, locally verified and independently reviewed; normal publication pending.
Owner approved the exact [contract](Task-M1-contract.md), implementation/tests,
one browser demonstration, independent review and normal PR merge. Baseline main
`e892bde1b85106d56c5cd1cedcc6b634e6d5fdd1`; branch `codex/task-brief-m1`.

Implemented: separate original-document Task Brief page; human-authored bounded
version1 schema, strict duplicate/depth/UTF-8/size validation, Unicode-safe stable
export/import, atomic invalid imports, literal preview, unsaved/reset/replacement
warnings and explicit no-authority semantics. No domain Task/Run/approval or
backend persistence introduced. Navigation away discards draft as documented.

Observed: 35 focused model tests and typecheck passed; complete frontend suite
115 tests passed; fixture integrity passed. Guarded build passed with two native
loads and one expected denial. Dependencies copied byte-identically from the
previous qualified PR59 tree; lock/native policy unchanged. Existing renderer
chunk-size warning retained. No dependency acquisition/lifecycle scripts.

Independent review caught the monitor-document navigation/CSP boundary before
publication. Fixed by original-document navigation and route guard; rebuilt and
added actual browser assertion. The initial successful build is retained. One
local correction command used a wrong working directory and made no edits; it
was corrected, not hidden. No DB/Docker command or connection was performed.
Go/DB/model operational tests and old demonstrations are outside this frontend
change and were not repeated. Prior C38/R1/Office/Vite evidence untouched.

Owner-only packet `nexora-task-m1-evidence` retains checks, browser files, source,
review, handoff and publication/checksum index. Exact commit/merge SHA belongs to
the external publication record and GitHub; no self-referential commit claim.
The first browser attempt failed because label helper text changed exact accessible names. Explicit accessible names fixed this; that failure remains retained. Final Chrome159 journey passed keyboard entry, exact download/reload/import bytes, three invalid imports preserving draft, cancelled/accepted reset and replacement, original-document CSP, desktop/mobile and route-exit clearing; no page errors, browser persistence or unexpected/API requests.

Final independent read-only review inspected actual second-run browser evidence and found no unresolved verified blocker. This is agent review, not a GitHub human approval or hosted CI result.

Next: publish draft PR,
inspect current protections/checks and exact head, normal merge; retain branch.
