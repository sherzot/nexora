# C37 — durable synthetic session decision/generation evidence

Baseline: main `b813297fb13594aee7eba65e95117116775782fe`.
Owner authorization covers only `decision_store.go`, `decision_store_test.go`,
`durable_gate.go`, `durable_gate_test.go` in `internal/platform/r0conformance`
and this document, plus NEW isolated external test directories. No Git
publication, operational admission, schema/provisioning or deployment is included.

## Boundary

This private conformance adapter composes the C36 in-memory gate with a separate
synthetic decision journal. It is NOT a real administrative owner, authenticated
decision channel, permission service, ADR-010 Approval adapter or Run repository.
Inputs and checkpoints in the tests are synthetic assertions. Matching fields
and hashes prove neither human approval nor current authority.

The existing `Session.open`, `EnableConformance`, witness format, SQL, CLI,
identity adapters, dependencies and C33–C35 data/evidence remain unchanged.
Neither this adapter nor its diagnostic open view has an operational caller.
Each real acceptance would still require current owner policy/source checks.

## Isolated journal and binary v1 contract

The caller must explicitly provide a NEW dedicated canonical0700 current-owner
directory for bootstrap. Only its fixed `journal.bin` file is created, exclusive
mode0600. Resume cannot create a missing file. The existing Darwin ARM64
openJournal boundary supplies os.Root confinement, nofollow, owner/mode checks
and nonblocking exclusive flock. Unsupported platforms fail closed.

The filename is deliberately fixed, but this is a DIFFERENT root and format
from C34 witness journals. `NXWJ0001` is never migrated or reinterpreted as
`NXSG0001`. Bootstrap into an occupied directory/file is not a recovery path.

Header: eight-byte `NXSG0001` magic; big-endian u32 total header length;
random nonzero32-byte store ID; four u16 byte-length-prefixed canonical UTF8
operator/workload/organization/project identifiers; big-endian u64 nonzero
policy revision; SHA256 of preceding header bytes. Scope identifiers use the
existing bounded canonical identifier validator. The header is at most2048 bytes.

Frames: big-endian u32 total length, u64 sequence starting at1, u8 event kind,
previous digest32, exact event payload, SHA256 of preceding frame bytes.
The first frame references the header digest. Event1 contains a nonzero32-byte
new process generation; event2 contains the current generation32 and nonzero
u64 decision revision. Unknown versions, kinds, lengths, trailing fields,
noncanonical scope, repeated generations, out-of-order sequences and reused or
decreasing revisions reject. Full binary fields are compared, not only digests.

Each input decision explicitly binds store ID and the C36 exact scope:
operator/workload/organization/project/generation/policy revision. Consumed
decision revisions increase across ALL generations of that store. A new
generation does not reset replay protection. The generation must be supplied
by the caller and must never have appeared in the retained store; this does
not attest that it belongs to a particular OS process or trusted actor.

Limits:4MiB whole file,4KiB frame,1000 total frames (generation and consumption
events together). No eviction, rollover, automatic deletion or fresh-store
fallback. Each read is bounded; every operation verifies current inode/path,
directory identity/mode, file mode/length and the complete retained hash chain.
This is a finite conformance design, not a performance/latency guarantee.

## Durable ordering and failure

1. Explicit bootstrap writes and fsyncs a new header and parent directory.
2. Resume requires an externally provided exact store/sequence/digest checkpoint
   and immutable scope match BEFORE appending anything.
3. Append and fsync a never-used process generation; the model starts CLOSED.
4. A new explicit bound decision is durably consumed BEFORE C36 begin/checks.
5. Permission, custody and continuity checks still must pass for model Open.

Short writes are completed in a bounded-by-frame loop. Zero progress, partial
error or fsync failure returns Unknown conservatively and freezes the writer.
Any possible bytes are preserved. No truncate, normalization, journal repair,
automatic retry, duplicate decision or prepare reconstruction is permitted.
Only acknowledged writes install a new in-memory head. An uncertain writer
cannot issue a supposedly durable checkpoint. Rejected checks do not unconsume
the decision. Closing the adapter closes the model and releases the file lock.

An outer mutex orders consumption, completion and revocation around the store
and C36 mutexes. Stale/duplicate verification completion cannot reopen a newer
or revoked attempt. Parallel identical decisions have at most one durable
consumption; duplicate begin requests conservatively freeze/supersede pending
work, so exactly-one consumption does not promise an open session.

## Checkpoint/custody limitations

A checkpoint is the store ID, last sequence and digest. It is returned only
after verified acknowledged writes. Its authentication, custody and durable
delivery to a real administrator are NOT implemented here. Tests explicitly
supply expected checkpoints; the subprocess test uses a separate test fixture
file, not an independent trusted custodian. Never infer the expected head from
the same journal being validated.

Missing/stale checkpoint, missing/corrupt journal or a valid older snapshot
against the latest checkpoint blocks resume without writes. A successful
generation/consumption advances the head: if its checkpoint is not retained,
later resume blocks rather than silently accepting the older checkpoint.
An unchanged checkpoint is not proof that no revocation happened externally.

The hash chain does NOT protect against an attacker rolling back BOTH journal
and checkpoint, forging all synthetic inputs, or controlling the same UID/host
or Docker administrator. This is not independent custody, malicious-host
isolation, physical power-loss certification or operational approval.
Real authenticated admin decisions, authoritative fresh policy/source checks,
checkpoint retention/recovery and explicit D6 custody disposition remain gated.

## Verification and preservation

Use the existing offline approved Go toolchain; unset all live settings. No
database, container, model, worker, Tool or external endpoint is needed. Tests
retain their NEW private temporary directories outside the repository, including
tampered/failed fixtures. They do not delete or repair historical evidence.

```sh
go test -race -count=1 -run 'Test(DecisionStore|DurableGate)' ./internal/platform/r0conformance
go test -race -count=1 ./internal/platform/r0conformance
go test -count=1 ./...
go vet ./...
go build ./...
```

Coverage includes actual separate-test-process restart, replay, generation reuse,
foreign store/scope, missing/stale checkpoints, valid-prefix rollback, corruption,
partial frames, same-bytes inode replacement, unsafe modes, symlinks, second
writer denial, short writes, sync acknowledgement ordering/failure, capacity,
parallel consumption and C36 invalidation. Injected failures are distinguished
from real fsync calls; no actual power-loss/server crash is simulated.

D02 stays NOT ACCEPTED, normative obligations REVIEW ONLY, O1–O5 and
GO-2026-5932 OPEN. Historical restrictions remain unresolved. ADR-015 stays
proposed. No operational Run admission, dispatch, execution or deployment is
enabled by C37.
