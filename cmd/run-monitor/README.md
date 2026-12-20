# Office-M1 local retained Run monitor

Owner-accepted [ADR-018](../../docs/adr/ADR-018-local-read-only-run-monitor.md) and [contract](../../docs/implementation/Office-M1-run-monitor-contract.md) govern this adapter. Current implementation is a fixed-target read-only browser journey, not an execution interface.

## Prerequisites and boundaries

- Qualified macOS ARM64 environment, Go 1.27.5 and the unchanged module graph.
- Existing admitted R1 settings, retained custody and one existing synthetic child token. Current READ is required on every lookup. Keep execute=false.
- The existing qualified PostgreSQL container; no schema/role/image/container/network/volume creation. No model provider is needed.
- Reviewed frontend dependencies and Node22.18.0. Use `scripts/guarded-build.cjs` only after checking identities; it denies network and admits exactly the recorded native artifacts.

**The retained Vite8.3.5 dependency is flagged by [GHSA-p4f5-76q4-ffq7](https://github.com/advisories/GHSA-p4f5-76q4-ffq7). Do not start Vite dev/preview servers for this workflow.** Office serves admitted build bytes from Go and does not import or run Vite at serving time. This containment is not a patch or a general vulnerability waiver; exact dependency remediation/review remains separate.

## Private configuration

Create a new canonical owner-only directory (0700). Private JSON files must be regular, owned by the operator and0600; symlink paths fail closed. Keep all credentials and tokens outside Git. The exact monitor config keys are:

```json
{
  "r1_settings": "<absolute private R1 settings file>",
  "target_token": "<existing target token from trusted owner record>",
  "assets_manifest": "<absolute private reviewed asset manifest>",
  "admin_socket": "<new short socket path in a canonical0700 owner directory>"
}
```

The browser cannot choose any of these values. The settings retain current dedicated CA verification, SCRAM/channel binding and source authorization. Expired TLS fails closed; use only the reviewed same-key public-certificate renewal procedure with new public files and preserved original settings/keys.

The asset manifest has exactly `version:1` and `files`. Each route maps to exactly `path`, `sha256` and `content_type`. Admit `/index.html`, reviewed compiled asset routes, and `/monitor.html`. All paths are canonical regular files; each SHA-256 is checked, bounded bytes are cached at startup, and no directory is exposed.

## Preserve the synthetic document's CSP

The guarded build's original index keeps `connect-src 'none'`. Create a separate external owner-private `monitor.html` from that exact index, replacing only its single `connect-src 'none'` directive with `connect-src 'self'`. Record input/output hashes and the transformation in the evidence packet before adding its route to the asset manifest. Do not edit the original index or weaken scripts/CORS. Run Monitor navigation loads `/monitor.html#/runs`; returning to Office loads the original document with its network denial.

## Run and pair

Build the executable under the qualified Go environment:

```sh
go build -o "$OFFICE_MONITOR_BIN" ./cmd/run-monitor
"$OFFICE_MONITOR_BIN" serve "$OFFICE_PRIVATE_CONFIG"
```

READY emits only the loopback origin and owner-only Unix admin socket path. In a separate native operator command:

```sh
"$OFFICE_MONITOR_BIN" pair "$OFFICE_ADMIN_SOCKET" "$OFFICE_NEW_PAIRING_FILE"
```

The new file receives a single-use code through an actual kernel-peer/current-READ check. Never put that code into a URL, log, command argument or Git file. Open the returned loopback origin, choose Run Monitor and deliberately paste the file's code into its password field.

The code expires after two minutes; three wrong code attempts close pairing. The one browser read-session expires five minutes after pairing, with no automatic extension or second issuance. Its token is memory-only, sent only in Authorization. No cookies/storage/service worker. A failed/expired session requires a new explicit owner-controlled process start, config/socket/file; do not overwrite old artifacts or automatically reset state.

Only `POST /api/pair` and `GET /api/run` exist. Exact Host/origin/Fetch Metadata/custom-header checks precede API access; no CORS/proxy headers/query target. Reads are serialized, at most one per five seconds, with a three-second owner timeout. Unknown usage remains null. On denied/error/expiry/hidden page, protected UI data is cleared. Already observed information cannot be revoked from human memory or screenshots.

Startup appends the existing ordinary non-dispatching R1 custody generation and acquires its lock. It never opens an execution session or issues/claims/cancels a Run. If another owner holds the lock, stop rather than bypassing it; this batch does not promise active-writer progress observation.

## Evidence and shutdown

Use SIGTERM/interrupt to stop. In-memory codes/sessions revoke on stop; socket and external files remain. Stop the existing DB container after verification, retain every resource and failed result, and verify original R0/R1 request/claim/session hashes and Docker identities. See [the checkpoint](../../docs/implementation/Office-M1-checkpoint.md) for actual completed checks, review blockers and publication state.
