# Task-M1 — Human engineering task intake

Status: OWNER-APPROVED. Owner explicitly authorized allowlisted implementation, tests, one browser demonstration, independent review and PR merge. DB/Docker resources must not change.
Verified baseline: main e892bde1b85106d56c5cd1cedcc6b634e6d5fdd1 (PR59). Existing worktrees/branches preserved; the default checkout remains an older synthetic feature branch and must not be reset or reused blindly.

## Outcome
An owner opens a separate Task Brief page in Virtual Office, enters a real engineering objective, scope and measurable acceptance criteria, sees validation errors, exports a versioned JSON brief, reloads and explicitly imports that file with equivalent content. This is a human-authored artifact, not an admitted task, Run, authenticated assignment, approval or model result. No inference call is needed to demonstrate success.

## Scope and contract
New route #/task-brief on the original network-denied document. Fields: schemaVersion=1; title (1–160 Unicode code points); objective (1–4000); inScope/outOfScope (each1–20 nonempty items, each<=500); acceptance (1–20 entries with unique AC-01..AC-20 identifier, criterion<=500 and verification<=500); constraints (0–20 items<=500). Whitespace-only required fields reject; preserve actual user text. Entire UTF-8 JSON file<=64KiB. Exact keys/types, unique criterion IDs, supported version and bounds required. Reject invalid UTF-8, duplicate JSON keys, trailing data, unknown fields and unsafe nesting. Reuse existing dependencies only; no eval or executable import. JSON text never grants authority.

Explicit import selects one local file; validation is atomic and failure leaves the current draft unchanged. Export uses a fixed safe filename nexora-task-brief-v1.json and browser user-initiated download. JSON round-trip preserves fields/Unicode; deterministic field order, no implicit timestamp or generated identity. A local syntax-validity indicator must say only that the brief meets document rules, never Approved/Running/Done. No localStorage, cookies, autosave, network transmission or server persistence. Reload loses unsaved work; show this before use and require confirmation before replacing/resetting a nonempty draft. Render all input as inert text. No repository paths, tokens, credentials or authenticated identity are inferred from form content. Use a nonsensitive demonstration brief.

## Finite implementation allowlist
- web/virtual-office/src/App.tsx
- web/virtual-office/src/components/AppShell.tsx
- web/virtual-office/src/views/TaskBrief.tsx (new)
- web/virtual-office/src/task-brief/model.ts (new)
- web/virtual-office/src/styles/task-brief.css (new)
- web/virtual-office/tests/task-brief.test.mjs (new)
- web/virtual-office/tests/task-brief-browser.mjs (new)
- web/virtual-office/README.md
- README.md (current capability/navigation only, correct outdated synthetic-only statement)
- AGENTS.md (bounded owner scope after approval)
- docs/implementation/Task-M1-contract.md (new)
- docs/implementation/Task-M1-checkpoint.md (new)

Keep current Run Monitor, synthetic data/notices and native guards unchanged. Adjust only any shell-wide synthetic notice needed to describe this separately labelled human-input page truthfully. Any extra path requires a recorded necessity before modification. No package/lock/native pin change. No new backend package or authoritative Task domain. Existing ADR003 Task/Run/Agent separation and ADR009/010 authority boundaries remain binding; if implementation requires new authority/persistence, stop and propose an ADR rather than extending this contract.

## Acceptance
T01: keyboard-only owner creates a complete real brief and sees exact title/objective/scope/criteria in preview.
T02: missing/whitespace/oversized fields, malformed UTF-8/JSON, duplicate keys/IDs, unknown version/keys/types and >64KiB input fail with actionable errors; failed import preserves current draft.
T03: export -> reload -> import preserves all fields including Uzbek apostrophes, Japanese/Russian text, line breaks and literal markup; repeat export has stable document bytes.
T04: output is inert text; no external request, credentials, browser persistence, backend/API/model call, Run/claim or simulated progress is introduced.
T05: valid-document indicator never represents execution approval or task completion. Synthetic views remain labelled synthetic; Run Monitor stays read-only.
T06: dirty-draft reset/replacement confirmation, focus/error navigation, desktop/mobile layout and no horizontal overflow verified in browser. Route change retaining/clearing draft behavior is explicit and tested.
T07: focused model tests, typecheck, relevant frontend regressions, unchanged fixture checks and guarded build pass; actual static-browser create/export/reload/import journey passes without DB or Vite dev server. Reuse prior evidence only for unchanged boundaries, not for the new UI journey.
T08: independent review finds no unresolved blocker; final source/checkpoint/evidence index record exact commands, failures, limits and Git state. DB/Docker untouched; old packets preserved.

## Execution and permissions
Owner-approved execution: isolated codex/task-brief-m1 branch/worktree from verified current main; write contract and implement vertical slice; run focused checks, then browser journey; independent review; commit/push and draft PR. Normal merge is owner-authorized, conditional on actual review/check/protection gates. No direct main push, auto-merge, branch/file deletion or deployment. No DB connection/mutation; no Docker actions/resource creation; no new dependency/model download; no R0/R1 activation, execute-right change or old demonstration repeat.

## Next boundary
A later separately approved batch may consume a reviewed brief for bounded model planning, with an exact protocol, model qualification, attribution, current authority and fresh dispatch/custody design. This batch does not widen ADR017 synthetic-text inference or ADR018 read-only browser delegation. Human brief validity is not an execution credential.

Editing behavior: route exit discards the draft; reload/close has the browser unsaved-change prompt. Imports/reset explicitly confirm replacement. Export does not assert that the browser saved the file. Imported multi-line list items remain intact until that list is edited; list textareas treat each newline as an item separator.
