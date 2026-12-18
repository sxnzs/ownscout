# OwnScout as a context engine: origins and boundaries

## What is actually implemented versus deferred or absent?

### Takeaway
Local repository evidence supports an isolated, contract-first citational verifier for a downstream consumer named Astra, not an indexing or context-engine product. No file in the current tree, and no reachable commit history searched (154 commits), mentions “Augment Code” or “Context Engine”; framing OwnScout as an Augment alternative is clarified intent, not documented history.

### Cited Findings
- The founding decision was explicit: “Build an isolated Go CLI, not an MCP server or daemon”; the packet contract must exist before indexing or model routing, and a daemon is avoided to prevent background state drift and accidental indexing — `docs/DECISION.md:5-13`. MCP is deferred until the CLI and contract stabilize — `docs/DECISION.md:26-30`.
- Early and current non-goals say OwnScout does not index repositories, run as a background service, call a network or paid search API, mutate repositories, or replace the packet contract with an unstructured report — `docs/EXPERIENCE.md:124-129`. Current README separates OwnScout from `codeatlas`, which “explores local cited context,” and says those repositories remain separate surfaces — `README.md:29-37`.
- The first scaffold commit (`3ea00e6`, 2026-09-05) already described a local-first repository evidence CLI validating packets and spans, with “no daemon, no paid search service, and no silent indexing” — `3ea00e6:README.md`; it added only docs/specs/scaffold, not retrieval or indexing code (commit `3ea00e6`).
- Implemented today: strict packet contract and decoder; path-safe, line-normalized SHA-256 span verification; diagnostic same-file relocation; strict node-envelope graph verification; and an append-only hash-chained ledger — `internal/contract/contract.go:193-364`, `internal/nodepacket/decode.go:35-85`, `internal/evidence/evidence.go:49-164`, `internal/evidence/relocate.go:10-32`, `internal/node/validate.go:28-104`, `internal/ledger/ledger.go:46-55`.
- The optional `tools/ownscout-blood` collector is present in the current worktree (untracked in `git status`) and called out in the README diff, not part of the original scaffolded design. It runs literal `bfd`/`bgrep` search, hashes observed single lines, rechecks them, checks HEAD stability, and emits packet-v1 JSON on stdout — `tools/ownscout-blood/main.go:72-131`, `tools/ownscout-blood/search.go:20-61`, `tools/ownscout-blood/search.go:124-153`.
- Deferred/rejected in the node-envelope plan: shell commands, model routing, dynamic verifier plugins, daemon, network, repository mutation, semantic completion claims, signatures, leases, and a message bus — `plans/node-envelope-v1.md:42-46`. Its only verifier is `evidence.current`; it does not prove semantic correctness or task completion — `plans/node-envelope-v1.md:5-7`, `specs/node-envelope-v1.md:35`.
- DeltaDB-derived pieces deliberately deferred: packet ancestry (`prev_packet_hash`) and ledger sequence queries — `docs/DELTADB.md:51-61`; identity-keyed anchors, cross-file/rename relocation, and an inverted “which records cite this line?” index — `plans/deltadb-primitives.md:83-93`. Virtualized worktrees, sync, recording scope/ACL are rejected or out of scope — `plans/deltadb-primitives.md:92-98`.

### Inferences
- OwnScout was designed as the evidence/trust layer beneath agent workflows (the packet is “the only artifact Astra may consume”), with indexing and model routing left to other systems; any context-engine positioning is a new product layer built around or above that primitive.

### Gaps
- No local artifact records an Augment Code comparison, context-engine requirements, ranking/embedding design, or a decision to pivot into context assembly. The repository has no evidence for how that clarified intent was originally scoped or validated.

## What prior design choices and data shapes matter?

### Takeaway
The reusable design vocabulary is strict bounded packets, content-hashed line spans, deterministic evidence graphs, and a separate audit ledger. The model is reference-centric rather than content-centric: it stores hashes and locators, not retrieved code text, and deliberately keeps anchors weak because packet-v1 is frozen.

### Cited Findings
- Packet-v1 carries `packet_id`, `schema_version`, `repo_root`, `head_commit`, `request_id`, `issued_at`, `outcome`, `freshness`, `authorization`, `budget`, `evidence`, `degradations`, `provenance`, and `packet_hash` — `specs/packet-v1.md:5-20`. Evidence entries carry `evidence_id`, `kind`, `path`, `commit`, `line_start`, `line_end`, `source`, `content_hash`, `collected_at`, and `verifier_status` — `specs/packet-v1.md:22-33`.
- Outcomes map deterministically to actions (`complete` → `autonomous_proceed`, `stale` → `bounded_refresh`, `failed_verification` → `quarantine`, `budget_exhausted` → `human_approval`, etc.); `complete` requires verified evidence, current freshness, no degradations, and in-budget counters — `specs/packet-v1.md:35-51`. Actual validation is structural/internal-consistency only, not commit or source-text verification — `internal/contract/contract.go:199-364`.
- In the collector, `kind` is `"source"`, `source` is the tool name `"bgrep"`, and no source text is stored; the evidence identity is path + one-line span + SHA-256 — `tools/ownscout-blood/search.go:124-153`, `README.md:80-84`. Thus a context engine must fetch/assemble text separately from a packet.
- Node-envelope-v1 binds `packet_id` and a recomputed canonical packet digest, requires nodes with `node_id`, `verifier`, `depends_on`, `evidence_ids`, fixes `verifier` to `evidence.current`, and evaluates acyclic graphs in deterministic lexicographic topological order — `specs/node-envelope-v1.md:8-62`. Limits: 256 nodes, 128 references per node, 4096 total references — `internal/node/validate.go:10-15`, `internal/node/validate.go:106-132`.
- Ledger records contain scheme version, sequence, previous/record hashes, envelope digest, packet binding digest, OwnScout version, and ordered node results; there are no timestamps, signatures, evidence text, or packet content — `internal/ledger/ledger.go:46-55`, `specs/node-envelope-v1.md:55-62`, `docs/DELTADB.md:14-20`.
- The DeltaDB study explicitly records that packet-v1 has only `path`, `line_start`, `line_end`, and `content_hash` per span, with no anchor origin or copied text; OwnScout adopted only the content-fingerprint fallback, not Zed’s identity-keyed anchor — `plans/deltadb-primitives.md:65-79`. Its richer proposed anchor tuple (`path`, `blob`, `anchor_offset`, `bias`, before/after line hashes, `ordinal`, optional checkpoint) is design research, not implemented — `plans/research-zed-anchors.md:503-518`.
- Relocation is diagnostic only: it searches within the cited file for a same-line-count window matching the recorded hash, nearest-first with an 8 MiB budget, and never changes failure to success — `plans/deltadb-primitives.md:100-127`, `internal/evidence/relocate.go:109-180`. Duplicated content, cross-file moves, modified spans, and deleted ancestry are explicit limits — `plans/deltadb-primitives.md:129-141`.
- Strict boundary and boundedness are architectural choices: 1 MiB packet input cap, 1 MiB envelope, 1 MiB ledger cap, 64 KiB ledger record cap, and collector limits of 512 matches / 1 MiB — `internal/nodepacket/decode.go:18-19`, `specs/node-envelope-v1.md:3-6`, `internal/ledger/ledger.go:22-25`, `README.md:85-88`.

### Inferences
- Packet-v1 is already a useful citation/claim schema for an agent context system, but not a retrieval schema: it lacks source text, ranking score, query, symbol identity, embedding, context-window budget, and cross-file anchor lineage.
- The strict decoder, canonical binding, deterministic graph, and ledger can be reused unchanged as the trust boundary around collected context rather than replaced.

### Gaps
- No implemented query language, ranking, symbol index, embedding store, token budgeting, context compaction, or multi-turn/session state appears in the repository or history searched.
- No decision record explains why the richer anchor tuple was not adopted beyond the frozen packet-v1 and port-parity constraints; the plan states the constraint but no migration path exists.

## What is reusable for an agent context engine, what gaps remain, and what is a practical vertical slice?

### Takeaway
Reusable immediately: evidence packet shapes, strict validation, repository span hashing/relocation, dependency graph checks, deterministic output, ledger auditing, and the literal-search collector. Missing: an index/ranker, content assembly and token budgeting, commit/history snapshots, richer anchors, cross-file identity, session capture, and any daemon/MCP/editor integration.

### Cited Findings
- Reusable collector workflow already exists: search a Git repo root with `bfd`/`bgrep`, produce one packet per matching line, re-verify all spans, confirm HEAD did not move, and validate the emitted packet before returning; no partial packet is emitted and no-match exits 1 — `tools/ownscout-blood/main.go:45-56`, `tools/ownscout-blood/main.go:72-131`, `tools/ownscout-blood/search.go:20-61`, `README.md:58-88`.
- Collector limitations matter for context retrieval: literal, case-sensitive, single-line query; regular files only up to 1 MiB; hidden, ignored, and symlinked paths skipped; `--ext` optional; match cap fails rather than truncates; max 512 matching lines; only positive matches produce a packet — `README.md:76-88`, `tools/ownscout-blood/search.go:20-61`, `tools/ownscout-blood/search.go:124-141`, `tools/ownscout-blood/main.go:98-100`.
- Reusable trust pieces: strict decode with exact field names and duplicate/trailing rejection — `internal/nodepacket/decode.go:26-85`; path-safe read with symlink and regular-file checks — `internal/evidence/evidence.go:180-267`; deterministic CLI result envelope and exit codes — `docs/EXPERIENCE.md:54-99`; read-only ledger verification and rotation — `docs/EXPERIENCE.md:147-168`.
- Reusable deterministic graph semantics: evidence-current nodes with cyclic/dependency validation and lexical Kahn order — `internal/node/validate.go:28-104`, `internal/node/validate.go:163-196`. This can model claims/subtasks whose context citations must remain current.
- Absent/by design: no repository indexing, background service, or network — `docs/EXPERIENCE.md:124-129`; MCP deferred — `docs/DECISION.md:28`; no source text in packets — `README.md:82-84`; no commit/history verification, verified against working tree only — `README.md:82-84`; no semantic verification or shell/model routing — `plans/node-envelope-v1.md:42-46`.

### Inferences
- A narrow vertical slice can be built now without a new engine: run `ownscout-blood` for a literal symbol/query in a repo, validate the packet, verify evidence, then use a thin new assembler to read only the verified cited line ranges from the working tree and emit a bounded context bundle (path:line ranges, text, content hashes, HEAD/freshness, warnings). Saving each bundle’s evidence/node graph in the existing ledger would add an auditable “what context did the agent receive and was it still current?” trail.
- The slice should remain honest about coverage: it is query-driven retrieval with explicit match limits and no claim of completeness or semantic relevance. It needs at least one new piece (context assembly/token budget) because current no-repo-index policy intentionally omits assembly and ranking.
- To become a real context-engine alternative, later work would need: indexed/ranked or multi-query retrieval, source-text capture with freshness binding, richer line/symbol anchors and cross-file renames, commit/PR-pinned snapshots, and session/conversation provenance; none are implemented today.

### Gaps
- No local benchmark, user workflow, or design note defines what “alternative to Augment Code Context Engine” must do, so the slice above is an inference for an evidence-backed retrieval MVP rather than a documented product plan.
- No implementation or test coverage exists for context assembly, token budgeting, ranking, embedding, MCP, or daemon mode; those remain new work.
