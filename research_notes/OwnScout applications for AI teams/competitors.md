# Open-Source Competitors to OwnScout's Evidence Freshness and Verification

## Do real projects already verify line-linked agent handoffs? Compare exact functionality, maturity, dependencies and limitations.

### Takeaway
No exact open-source equivalent was found that verifies a standalone, already-collected agent handoff packet of line-range hashes against a dirty working tree with graph checks and an audit ledger. The closest projects each own one slice: evidence-overlay staleness, hash-anchored editing, line-level authorship, citation-checked docs RAG, or agent-identity handoff.

### Cited Findings

#### Closest direct project: evidence overlay / stale-anchor context compiler
- `pi-knowledge-fabric` describes itself as an evidence overlay and verifiable ContextPack compiler for AI coding agents (Pi extension + CLI): SQLite WAL + FTS5 storage, artifact versions by hash, line-anchored evidence spans, claims with provenance and support/contradict/mention links, and a staleness invariant that revalidates spans at pack time, excluding stale anchors for `current_required` or marking them for `historical_allowed` — [Source](https://github.com/cgarrot/pi-knowledge-fabric).
- Its revalidation compares the whole on-disk file's SHA-256 against the stored `versionHash`: equal means `current`, any file change means `stale_anchor`, missing/unreadable means `unavailable`, and files over 2 MB are treated as `stale_anchor`; it does not rehash the cited segment or relocate moved content — [Source](https://github.com/cgarrot/pi-knowledge-fabric/blob/main/src/ingest/anchors.ts).
- At pack time, `stale_anchor` spans are dropped when freshness is `current_required`, and `anchorState` is attached to citations; computation is bounded and marks remaining anchors `unavailable` when the bound is reached — [Source](https://github.com/cgarrot/pi-knowledge-fabric/blob/main/src/pack/compiler.ts).
- Maturity and limits: version 0.1.0, one commit, 39 tests, MVP limited to local single-machine use with no daemon, distributed sync, or source write-back; README lists a simple span parser, lexical retrieval by default, experimental `node:sqlite`, and no security sandbox as limitations — [Source](https://github.com/cgarrot/pi-knowledge-fabric/blob/main/package.json), [Source](https://github.com/cgarrot/pi-knowledge-fabric).
- Dependencies: Node >= 22.18 with built-in `node:sqlite` + FTS5; optional adapters are disabled by default — [Source](https://github.com/cgarrot/pi-knowledge-fabric/blob/main/package.json), [Source](https://github.com/cgarrot/pi-knowledge-fabric).

#### Hash-anchored editing tools (write-time, not handoff-time)
- `chokmah-me/hashline` is a hash-anchored edit harness: `read` emits a file tag and `apply` rejects a patch when the whole-file tag no longer matches (`stale`); it is pure Python with no dependencies, has 59 commits, and its code computes a 4-hex-character SHA-256 tag — [Source](https://github.com/chokmah-me/hashline), [Source](https://github.com/chokmah-me/hashline/blob/main/hashline/hashline.py).
- Its `SUNSET.md` puts the project on an explicit sunset track because native model editing reliability is improving, freezes the per-model prompt matrix, and says Claude Code does not use hashline — [Source](https://github.com/chokmah-me/hashline/blob/main/SUNSET.md).
- `RimuruW/pi-hashline-edit` overrides read/edit tools for `pi-coding-agent`: every line carries `LINE#HASH`, edits validate against content hashes before applying, stale anchors are rejected or recovered by 3-way merge, and there is no silent relocation — [Source](https://github.com/RimuruW/pi-hashline-edit).
- It is a Pi-specific extension at v0.8.3 with 218 commits; runtime dependencies include `diff`, `file-type`, and `xxhashjs`, with peer dependencies on Pi packages and TypeBox; line hashes default to 2 characters (configurable to 4), trading token cost against false-accept risk — [Source](https://github.com/RimuruW/pi-hashline-edit/blob/master/package.json), [Source](https://github.com/RimuruW/pi-hashline-edit).
- The original hashline technique is bundled in `oh-my-pi`, whose feature list says stale file anchors diverge and the patch is rejected before corruption — [Source](https://github.com/can1357/oh-my-pi).

#### Line-level AI provenance (authorship-time, not freshness)
- `git-ai` is a Git extension that tracks AI-generated code: agents call `git-ai checkpoint`, commits store line-level attribution in Git Notes linked to agent/model/prompts, and attribution is moved through rebase, merge, squash, stash, cherry-pick, and reset; it is a Rust 1.7.9 Cargo project with agent hooks rather than Git hooks — [Source](https://github.com/git-ai-project/git-ai), [Source](https://github.com/git-ai-project/git-ai/blob/main/Cargo.toml).
- Documented `git-ai` limitations: `git mv`, `git filter-branch`/`git filter-repo`, and `git replace` are not tracked; Bash attributions across multiple repos only work when the agent runs from inside each repo; prompt storage is outside Git — [Source](https://github.com/git-ai-project/git-ai).
- `agentdiff` is Git-native AI code provenance: agent hooks capture edits, commit-scoped trace entries record agent, model, prompt excerpt, and exact line ranges signed with Ed25519 in Git refs, with `verify` and policy commands plus an MCP context recorder — [Source](https://github.com/codeprakhar25/agentdiff).
- `agentdiff` requirements are Python 3.7+, Git 2.20+, and Rust 1.85+ (auto-installed if missing), with global agent hooks plus per-repo `agentdiff init`; its `verify` command checks trace signatures/history, not whether cited lines still match the current working tree — [Source](https://github.com/codeprakhar25/agentdiff).

#### Citation-checked docs RAG and identity handoffs
- `repository-knowledge-platform` indexes Markdown/text/JSON/YAML of public GitHub repos at a commit SHA, has code verify that answer citation markers name a block actually sent, builds commit-pinned GitHub line-range links, and abstains without a valid citation; limitations explicitly say source code is not indexed, single-turn only, and a faithfulness check on cited lines themselves is still to do — [Source](https://github.com/Kendall04/repository-knowledge-platform).
- It uses Python 3.11+, has 9 commits, and verifies snapshot citations for docs RAG rather than dirty-working-tree handoff packets; the deployed AWS path adds DynamoDB and Parameter Store — [Source](https://github.com/Kendall04/repository-knowledge-platform).
- `agent-lineage` implements Ed25519 hash-chained dual-signed handoffs for agent identity continuity and locally verifiable envelopes; it is explicitly an experimental design exercise, not audited, 12 commits, Node/npm-based — [Source](https://github.com/selfradiance/agent-lineage).
- A built-in baseline for line-range history is `git log -L <start>,<end>:<file>` or `-L :<funcname>:<file>`, which traces evolution of a range/function; it is limited to a single-revision walk and the range must exist in the starting revision — [Source](https://git-scm.com/docs/git-log).

### Inferences
- The exact OwnScout combination — strict packet contract, current-working-tree segment rehash, relocation diagnostics, dependency-graph validation, and append-only hash-chained ledger in one standalone binary — appears unoccupied as an open-source product.
- `pi-knowledge-fabric` is the nearest concept but differs mechanically: whole-file hash invalidation is conservative and cannot distinguish "unrelated line changed elsewhere" from "cited evidence changed" or "evidence moved."
- Hashline proves line-anchor primitives are already commoditized and explicitly tied to model edit weakness; provenance tools prove line-level metadata is established, but neither answers receiver-side "is this cited evidence still current right now?"
- Adjacent projects are ecosystem-bound (Pi extension, Git hook/agent hooks, docs RAG service, identity chain), leaving room for a dependency-free, cross-agent verifier.

### Gaps
- Search was GitHub repository/code/README discovery plus targeted web queries, not an exhaustive index; absence of an exact project cannot be proven.
- No usage data, issue threads, or user interviews were examined to show real demand for receiver-side handoff verification.
- `pi-knowledge-fabric` is a one-commit MVP with no external validation; its real-world robustness is unknown.
- No source found that tests whether teams prefer a standalone packet verifier over extending existing provenance or context-pack tools.

## What differentiated use remains? How could maintainers test demand cheaply?

### Takeaway
The defensible use is trusted consumption of already-collected line evidence: an independent, deterministic, fail-closed check in the receiver's dirty working tree, with precise segment freshness, relocation diagnostics, and auditable results. Demand should be tested with a minimal script/schema and real harness integrations, not stars.

### Cited Findings
- OwnScout's stated workflow validates a packet, re-hashes cited spans in the working tree, and only consumes evidence if both checks pass; it says the handoff can be rerun by another agent "without repeating the search," and `--relocate` reports moved content while never changing the failure verdict — [Source](https://github.com/sxnzs/ownscout).
- OwnScout's trust boundary is no network, no daemon, no repository mutation, one append-only SHA-256 hash-chained ledger outside the repo with no timestamps, and a standard-library-only verifier — [Source](https://github.com/sxnzs/ownscout).
- `pi-knowledge-fabric` demonstrates demand for provenance-aware context and stale-anchor handling, but its whole-file hash check invalidates spans on any file edit and its staleness policy excludes or marks them instead of relocating cited segments — [Source](https://github.com/cgarrot/pi-knowledge-fabric/blob/main/src/ingest/anchors.ts), [Source](https://github.com/cgarrot/pi-knowledge-fabric/blob/main/src/pack/compiler.ts).
- `git-ai` and `agentdiff` show active open-source work on line-linked AI code metadata, but both focus on authorship attribution/signing rather than validating consumed citations against current content — [Source](https://github.com/git-ai-project/git-ai), [Source](https://github.com/codeprakhar25/agentdiff).
- The hashline ecosystem shows line anchors can be implemented simply at write time, and one implementation is explicitly sunsetting as model editing improves; this argues against treating anchor plumbing alone as the durable differentiator — [Source](https://github.com/chokmah-me/hashline/blob/main/SUNSET.md), [Source](https://github.com/RimuruW/pi-hashline-edit).
- `git log -L` already traces a line range's history but requires the range to exist and a single-revision walk, so it is a history/diagnostic primitive rather than a handoff validator — [Source](https://git-scm.com/docs/git-log).

### Inferences
- Differentiated use to keep: (1) receiver-side, cross-agent verification of evidence produced elsewhere without re-indexing or re-searching; (2) segment-level content identity so unrelated edits do not invalidate evidence; (3) relocation diagnostics on failure; (4) reproducible audit trail for passed, failed, and blocked handoffs. Graph validation is a secondary protocol feature until users ask.
- Simpler thing a developer can build today: a <100-line Python/Go script using only stdlib that reads JSON entries `{path, line_start, line_end, sha256}`, hashes the normalized selected lines, exits nonzero on mismatch, and optionally scans windows for relocation; use Git Notes or JSONL for history. No daemon, index, or dependency chain is required.
- Cheap demand test: publish that minimal verifier plus a short packet schema and a corpus of stale/moved-citation fixtures; propose a tiny pre-handoff hook to 5–10 agent-harness maintainers (Pi, OpenCode, Claude Code-style agents), and measure external integration PRs, repeated issue requests, and real packets verified. Track requests for relocation/ledger/graph features separately rather than counting stars or downloads.
- A decisive test is whether an external agent maintainer adopts the packet schema as a handoff artifact; if users only want edit-time stale protection, hashline-style extensions already satisfy that need.

### Gaps
- No direct evidence on willingness of agent-harness maintainers to adopt an external packet schema or hook.
- No pricing, support, or distribution data for any competitor; demand cannot be inferred from repository stars.
- Whether teams need dependency graphs and a hash-chained ledger, or only a one-command segment verifier, remains untested.
- The minimal script approach was not built or benchmarked here; its collision/relocation behavior would need testing on real repos.
