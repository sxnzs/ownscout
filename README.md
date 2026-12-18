<p align="center"><img src="docs/assets/banner.png" alt="ownscout — Know whether the evidence still holds before you trust the work." width="100%"></p>

<p align="center"><a href="#install">Install</a> · <a href="#ask-about-a-go-checkout">Go context</a> · <a href="#collect-with-blood">Collect with Blood</a> · <a href="#usage">Usage</a> · <a href="#development">Development</a></p>

<p align="center">
  <a href="LICENSE"><img alt="License: MIT" src="https://img.shields.io/badge/license-MIT-00ffb2?labelColor=000000"></a>
  <a href="#verification"><img alt="Parity 35/35 + 249/249" src="https://img.shields.io/badge/parity-35%2F35%20%2B%20249%2F249-00ffb2?labelColor=000000"></a>
  <a href="#verification"><img alt="305 tests passing" src="https://img.shields.io/badge/tests-311%20passing-00ffb2?labelColor=000000"></a>
</p>

**OwnScout** is a local-first, deterministic verified context engine. Ask a
question or name a symbol in a Go checkout and it returns a small, budgeted
slice of ranked declarations — with verified code excerpts, possible call
relationships, omitted counts and expand references — instead of a search dump.
No model, daemon or network is involved.

The trust layer is built in. Every cited span is re-hashed against the working
tree, and an optional packet-v1 document can be validated, relocated and
recorded in a local ledger by another agent or reviewer without repeating the
search. A pass means the cited lines still match at the cited location; it does
not prove the code is correct or the ranking answers your question.

For example, an agent finds a function and hands the file and line number to
another agent. Someone adds a header before the second agent starts. OwnScout
can show where the function moved and reject the old citation.

<p align="center">
  <img src="docs/assets/hero.gif" alt="ownscout validating a packet, failing evidence that moved to lines 4-5, and verifying the ledger chain" width="100%">
</p>

## Portfolio role

OwnScout is the flagship of the **Verifiable Agents** initiative. It owns the
verified local context slice and the deterministic verification contract.
`droid-tune` supplies empirical agent-performance evidence, `codeatlas`
explores local cited context, and `harness-research` preserves broader
experiments. The Go/Zig work in `contrib/prime-agent` is the initiative's
upstream-port lane. Those repositories remain separate evidence and research
surfaces rather than being folded into this binary without a demonstrated
protocol need.

## Install

Build with Go 1.26 or later and Make. `ownscout` is a single binary. Context
ranking and literal collection invoke Git, Blood's `bfd` and `bgrep` on
`PATH`; the verification commands alone use only the Go standard library.

```bash
git clone https://github.com/sxnzs/ownscout
cd ownscout
make build
bin/ownscout doctor
```

For a release build, inject the version:

```bash
go build -ldflags "-X ownscout/internal/cli.version=v0.1.0" -o bin/ownscout ./cmd/ownscout
```

## Ask about a Go checkout

Install [bfd](https://blood-lang.org/bfd) and [bgrep](https://blood-lang.org/bgrep)
on `PATH`. Try a question that doesn't name a function:

```bash
bin/ownscout context --repo . \
  --query 'What stops someone writing the audit trail inside the checkout?' \
  --limit 3 --budget-bytes 4096
```

`ownscout context` ranks Go declarations and returns **verified code
excerpts**: a deterministic `lead`, stable `E1`-style excerpt IDs with content
hashes and `current` freshness, syntax-only call `relations`, `uncertainty`,
an `omitted` count, `next` actions and expand `ref`s. For this question look
for `rejectLedgerInsideRepo`. The verifier checks the lines against disk; it
cannot tell whether the ranking answers your question. The full response shape
is in [docs/CONTEXT.md](docs/CONTEXT.md#response-shape).

To save a result, expand just one declaration and recheck the original evidence:

```bash
work=$(mktemp -d)
bin/ownscout context --repo . --query 'CanonicalPacketBinding' \
  --json --with-packet --budget-bytes 8192 > "$work/context.json"
ref=$(bjq -r '.results[0].ref' "$work/context.json")
bin/ownscout context expand --repo . --ref "$ref"
bjq -c '.packet' "$work/context.json" > "$work/packet.json"
bin/ownscout evidence verify --repo . --packet "$work/packet.json" --relocate
```

`context expand` checks the **whole file** before showing the full declaration.
It refuses an old reference even if an edit only touched code outside the
preview. The exported packet checks just the **displayed spans**. Keep the
context JSON private: it contains source text. The packet does not.

Use `--tests` to include `_test.go` files and `--cache` to reuse parsing
for unchanged files. [Scope, limits and history replay](docs/CONTEXT.md).

## Collect with Blood

For an exact single-line literal across languages, capture the search as a
verified packet. From this checkout:

```bash
packet=$(mktemp)
bin/ownscout collect --repo . --ext go --query 'func VerifyPacket(' > "$packet" &&
  bin/ownscout contract validate --packet "$packet" &&
  bin/ownscout evidence verify --repo . --packet "$packet" --relocate
```

Keep the packet outside the tree. To see the citations, run
`bjq -r '.evidence[] | "\(.path):\(.line_start)"' "$packet"`. Hand the packet to
another agent and have it rerun the last two checks against its checkout
**without repeating the search**. Recollecting would replace the evidence
you wanted to check.

- `--repo` must be a Git working-tree root with a commit. `bfd` lists regular
  files up to 1 MiB, skipping hidden, ignored and symlinked paths. Omit
  `--ext` to search across extensions. `bgrep` matches a single-line,
  case-sensitive literal and produces one citation per matching text line.
- The collector hashes each observed line, rechecks it with OwnScout and
  checks that HEAD stayed stable before emitting a packet on stdout. Paths
  are relative. Source text and the query are not stored. The working tree
  may contain uncommitted changes; the verifier checks the cited content,
  not the Git history or the completeness of a search.
- Exit `0` produces one packet. Exit `1` means no matches. Exit `2` means a
  tool, input, budget or verification failure. No partial packet is emitted.
  `--limit` defaults to 64 matching lines (maximum 512); normalized line
  bytes and the encoded packet each have a 1 MiB cap.

## Usage

| Command | Question it answers |
|---|---|
| `ownscout context --repo R --query Q` | What verified Go declarations answer this question or match this symbol? |
| `ownscout context expand --repo R --ref REF` | Show the full declaration for one context reference, if the whole file is unchanged. |
| `ownscout collect --repo R --query LITERAL` | Turn an exact single-line literal search into a verified packet-v1 document. |
| `ownscout doctor` | Is this installation healthy and what version is it? |
| `ownscout contract validate --packet p.json` | Is this packet well-formed and internally consistent? |
| `ownscout evidence verify --repo R --packet p.json` | Is the cited content still byte-identical in `R`? |
| `ownscout node verify --repo R --packet p.json --envelope e.json --ledger L [--relocate]` | Does the whole dependency graph check out, and what is the audit trail? |
| `ownscout node bind --packet p.json` | What is this packet's canonical binding digest, for `packet_binding_sha256`? |
| `ownscout ledger verify --ledger L` | Is the ledger's hash chain intact, read-only? |
| `ownscout ledger rotate --ledger L` | Archive a validated ledger at its rotation point, named by its chain tip. |

Context and collection emit their own schemas documented in
[docs/CONTEXT.md](docs/CONTEXT.md); on failure they use the standard result
shape below. Every verifier command decodes packets through one shared strict
decoder — no lenient front door and strict back door: unknown fields are rejected, duplicate keys are
rejected, field names are exact case, trailing JSON is rejected, and there is a
1 MiB input limit. There is no compatibility normalisation and no silent hash
repair. **Fix the packet, do not ask the tool to reinterpret it.**

```bash
# Validate the packet contract alone.
ownscout contract validate --packet packet.json

# Verify that cited files still hash to the recorded values.
ownscout evidence verify --repo /path/to/repo --packet packet.json

# Same check, but a failure also reports where the content went.
ownscout evidence verify --repo /path/to/repo --packet packet.json --relocate

# Compute the binding digest an envelope must cite for this packet.
ownscout node bind --packet packet.json

# Check a dependency graph and append the ordered results to a ledger.
# Add --relocate for evidence relocation diagnostics in failure details.
ownscout node verify --repo /path/to/repo --packet packet.json \
  --envelope envelope.json --ledger /path/to/ownscout-ledger.jsonl

# Audit a ledger's hash chain without locking or appending.
ownscout ledger verify --ledger /path/to/ownscout-ledger.jsonl

# Archive a validated ledger at its rotation point.
ownscout ledger rotate --ledger /path/to/ownscout-ledger.jsonl
```

Add `--json` to any validation command for a single machine-readable line.
Use it in scripts and agents; omit it when a person is diagnosing a failure.

### The safe workflow

Validate first, verify evidence second, and consume the packet only when both
succeed:

```bash
if ownscout contract validate --packet packet.json --json && \
   ownscout evidence verify --repo /path/to/repo --packet packet.json --json; then
  # The evidence is current; the packet may be consumed.
  :
else
  # Do not consume the packet.
  exit 1
fi
```

### When the evidence moved

A line range is a fragile way to cite code: insert a few lines above it and a
packet that was true five minutes ago now fails. `--relocate` searches the file
for a window of the same line count whose content hash matches the recorded one,
and names where it now lives. It distinguishes three honest outcomes — the
content moved, the content is not in this file, or the search stopped at its
budget — and it **never changes the verdict**: a moved span still fails, because
content that is no longer at the cited location is not current evidence. With
`--relocate` the failure simply tells you where to look. The worked example is
in [docs/EXPERIENCE.md](docs/EXPERIENCE.md#when-the-evidence-moved).

### Result shape

Every verifier result has the same five fields, in this order. This is the
`--json` line for a packet whose budget counters contradict its evidence,
pretty-printed:

```json
{
  "command": "contract validate",
  "ok": false,
  "summary": "packet is invalid (2 violation(s))",
  "details": [
    "budget: budget.used_evidence: used evidence exceeds max_evidence",
    "budget: budget.used_bytes: used bytes exceeds max_bytes"
  ],
  "next_action": "Fix the listed packet fields, then run contract validation again."
}
```

Violation ordering is part of the contract. Fixing the first item in `details`
is always the right next move.

### Exit codes

| Code | Meaning |
|---|---|
| `0` | Success: valid packet, or verified evidence. |
| `1` | Contract failure, evidence failure, or node graph failure after a successful ledger append. |
| `2` | Usage error, malformed input, missing file, repository/ledger I/O, or ledger append failure. |

A `1` after `node verify` means *the graph did not pass*, but the results
were still recorded — the ledger is audit history, never an authorisation.

## How it works

Three checks run in order, and each can stop the pipeline:

1. **Contract.** The packet is validated as packet-v1: required fields, exact
   case, outcome-to-action consistency, budget counters within limits, and at
   least one evidence entry for a complete packet. See
   [specs/packet-v1.md](specs/packet-v1.md).
2. **Evidence.** Every cited span is re-read from the working tree and re-hashed
   with SHA-256. A mismatch fails closed; nothing is repaired or reinterpreted.
3. **Graph.** `node verify` validates node-envelope-v1, evaluates the work
   items in deterministic order, and appends one record per run — including
   failed and blocked results.

Only the last step writes anything, and only to the explicit `--ledger` file,
which must live outside the repository. The ledger is capped at 1 MiB so
opening it stays a bounded whole-file validation. A full ledger is a rotation
point, not a failure: `ledger rotate` archives it as
`<ledger>.<first 8 of the chain tip>` and the next `node verify` starts a fresh
hash chain, while `ledger verify` audits each file independently. The full
semantics are in
[docs/EXPERIENCE.md](docs/EXPERIENCE.md#ledger-guidance).

### Trust boundary

- **No network.** Nothing is fetched, phoned home, or uploaded.
- **No daemon.** It runs, it exits.
- **No repository mutation.** Evidence files are read and re-hashed, never written.
- **The only write** is the explicit `--ledger` file, which must live *outside*
  the repository, is append-only, hash-chained with SHA-256, and contains no
  timestamps, so its bytes are reproducible.
- **No verifier dependencies.** Context and collection invoke Git and Blood.
  Verification itself uses the Go standard library; the ports have empty
  dependency manifests.

<p align="center">
  <img src="docs/assets/trust-boundary.svg" alt="Trust boundary: the repository is read and re-hashed, the process then exits, and the single append-only ledger write lands outside the repository" width="100%">
</p>

## Development

Run the reference check before anything else: it runs `go vet ./...`, the Go
test suite, and the corpus and documentation freshness checks.

```bash
make gate                       # the definition of done
make context-eval               # replay Git titles against their parent checkouts
```

`make blood-report` uses [bdu](https://blood-lang.org/bdu) and
[bjq](https://blood-lang.org/bjq) to show the checkout's size, largest files
and corpus counts. `make coverage` prefers [bawk](https://blood-lang.org/bawk)
in safe mode and falls back to POSIX awk. Run `make blood-check` to require
all five tools, exercise the context engine and collector against a temporary
Git repository, run the report and check coverage with Blood. The ordinary Go
suite skips the live context and collection tests when `bfd` or `bgrep` is
unavailable.

### Language ports

The verifier command surface is also a study in **trace equivalence across
languages**. The Go implementation in `internal/` is the specification; three
independent, standard-library-only reimplementations reproduce its stdout, exit
codes and ledger bytes exactly. The verified context engine and collector are
Go-only and require Blood tools, so they are not port targets.

<p align="center">
  <img src="docs/assets/architecture.svg" alt="Go reference records the trace corpus; TypeScript, Rust and Zig replay it" width="100%">
</p>

| Port | Binary | Build | Tests | Dependencies |
|---|---|---|---|---|
| TypeScript | `ports/ts/bin/ownscout` | none — Node 24 runs the source | 149 | none |
| Rust | `ports/rust/target/release/ownscout` | `cargo build --release` | 38 | none |
| Zig | `ports/zig/zig-out/bin/ownscout` | `zig build` | 37 | none |

Build the compiled ports and run everything:

```bash
make ports          # Rust + Zig binaries (TypeScript needs no build)
make ports-test     # each port's own test suite
spec/parity/verify-all.sh
```

The full guide is in [ports/README.md](ports/README.md); the contract every port
must satisfy is [spec/parity/PORT.md](spec/parity/PORT.md), and the recorded
status is [docs/PORTS.md](docs/PORTS.md). Design notes: [docs/DECISION.md](docs/DECISION.md)
records the v0 decision, and [docs/DELTADB.md](docs/DELTADB.md) maps OwnScout's
primitives to the DeltaDB ones it borrows from.

### Verification

A port is only interesting if a passing grade means something. Here is how
equivalence is established.

<p align="center">
  <img src="docs/assets/parity.svg" alt="Trace-equivalence matrix: every port passes 35 base and 249 edge cases" width="100%">
</p>

- **Recorded traces.** The Go reference records 35 base cases and 249 hardening
  cases (path escape, non-UTF-8, graph cycles, ledger hash chaining, in-repo
  ledger rejection, JSON HTML-escaping, the null/empty field shapes, the
  raw-byte evidence shapes: invalid UTF-8 and CRLF in evidence files, a single
  empty selected line, and evidence files beyond 1 MiB, the anchor
  re-resolution outcomes: moved, absent, shrunken file, and budget-stopped, and
  the ledger JSON-walk structural rejections: duplicate keys flat and nested,
  unknown and case-folded fields, non-object records, trailing data, a missing
  final LF, blank lines, and node_results shape and per-result rules).
  Every port replays them byte-for-byte.
- **Mutation-tested traces.** Five deliberately broken reference builds fail
  the trace corpora (base 33/35, 25/35, 35/35, 35/35 and 33/35; edge 206/249, 124/249,
  247/249, 247/249 and 249/249 — fractions as recorded against the 35+249 corpus those builds
  faced), so a pass is evidence, not a formality. One mutant strips
  the `\r` of a `\r\n` pair while leaving its `\n`, a divergence no base case can
  see, which is why the edge trace corpus exists. The table is measured by
  `make mutants` and re-checked by `make mutants-check`, not typed by hand.
- **Differential fuzzing.** `spec/parity/fuzz.py` mutates the fixtures and
  compares the reference against a candidate. It is what caught a real shared
  defect in all three ports: an explicit JSON `null` for `evidence` or
  `degradations` must count as *absent* for the required-field rule but still
  trigger the "complete packet requires at least one evidence entry" rule.
- **Protected paths.** The verifier fails if anything outside `ports/` is
  modified, so a port lane cannot quietly patch the trace corpus.

Run it yourself:

```bash
make gate                       # Go reference tests + corpus freshness
spec/parity/status.sh           # compact per-port status
python3 spec/parity/fuzz.py --candidate ports/zig/zig-out/bin/ownscout --iterations 300
```

### Project layout

```
cmd/ownscout/        CLI entry point
internal/
  cli/               command surface, rendering, exit codes
  contextengine/     verified Go context ranking, expansion and literal collection
  contract/          packet-v1 validation and violation ordering
  evidence/          path-safe re-hashing of cited content, anchor re-resolution
  node/              node-envelope graph validation and evaluation
  nodepacket/        strict packet-v1 decoding shared by all commands
  ledger/            append-only SHA-256 hash-chained ledger
ports/
  ts/  rust/  zig/   independent reimplementations
plans/               design notes, including the DeltaDB primitive study
spec/
  parity/            the recorded trace corpora, replay harness, verifier, fuzzer
specs/               packet-v1 and node-envelope-v1 documents
docs/
  assets/            the banner, hero GIF and diagrams used in this README
```

## License

[MIT](LICENSE) © Santiago Sainz
