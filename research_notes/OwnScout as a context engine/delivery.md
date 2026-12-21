# OwnScout as a token-budgeted context engine

Scope: developer experience and candidate output for an AI coding agent query, with OwnScout competing against Augment Code's Context Engine. Repo observations are from local `ownscout` at HEAD `862b76fd600b4afda0a9a745eff64a2e2fe2179e` on 16 Dec 2026. The proposed query result below is an illustrative design, not output from an existing command.

## What tools and surfaces do Pi/OpenCode agents need, and what should useful context look like?

### Takeaway
Pi and OpenCode agents already have file navigation tools; a context engine must supply a small, high-signal, verified slice with stable handles for expansion—not another broad search or a raw evidence packet. OwnScout's current collector produces proof metadata (paths, line numbers, hashes), not actionable code with symbols, snippets, relations, or uncertainty; a delivery layer must render useful code from verified spans while preserving packet checks.

### Cited Findings
- OpenCode V2's built-in tools include `read` (paged: up to 2,000 lines/50 KiB per page), `glob` (default 100 files), `grep` (paths, line numbers, previews; default 100 matching lines), `edit`, `write`, `patch`, and `shell`; the docs say a typical task uses `grep`/`glob`, `read`, an editing tool, and `shell`, and that agents can name a tool when a specific approach is wanted. [OpenCode Tools](https://opencode.ai/docs/tools/), accessed 16 Dec 2026
- OpenCode Code Mode `execute` lets an agent call and combine catalog tools and process intermediate values without adding every intermediate value to model context; MCP tools default to Code Mode unless configured direct. [OpenCode Tools](https://opencode.ai/docs/tools/), accessed 16 Dec 2026
- Pi is a minimal, extensible agent harness whose extensions can register custom tools callable by the LLM, commands, event handlers, and session state; previous research also confirmed Pi exposes custom-tool registration and lifecycle/tool events. [Pi README](https://github.com/earendil-works/pi/blob/main/packages/coding-agent/README.md); [Pi Extensions](https://github.com/earendil-works/pi/blob/main/packages/coding-agent/docs/extensions.md), latest commit 2026-12-16
- Anthropic's context-engineering guidance says context is a finite attention budget with diminishing returns ("context rot"); it recommends finding the smallest set of high-signal tokens, using lightweight references and just-in-time retrieval for progressive disclosure, and warns that runtime exploration is slower and can waste context if tools/heuristics are poor; it recommends a hybrid of some upfront context plus autonomous glob/grep-style navigation. [Anthropic, Effective context engineering for AI agents](https://www.anthropic.com/engineering/effective-context-engineering-for-ai-agents), published 29 Sep 2025
- Aider sends a repo map containing files and key symbols/signatures as critical lines, ranked through a dependency graph and fitted to a token budget (`--map-tokens`, default 1k tokens); if the LLM needs more code it can use the map to identify files to add to chat context. [Aider Repository map](https://aider.chat/docs/repomap.html), accessed 16 Dec 2026; [Aider, Building a better repository map with tree sitter](https://aider.chat/2023/10/22/repomap.html), published 22 Oct 2023
- Augment positions its Context Engine as real-time semantic retrieval that maps code relationships across files/services/history, retrieves "the right slice before the model spends tokens exploring," and compresses/ranks/prioritizes context while respecting access permissions; it claims fewer tokens and lower spend on benchmarks (e.g., 33% lower spend and 32% fewer tokens on Terminal Bench 2.0 with Opus 4.7). These are vendor claims; no independent evaluation was verified here. [Augment Code Context Engine](https://www.augmentcode.com/context-engine), accessed 16 Dec 2026 (no publication date shown)
- OwnScout's current collector `ownscout-blood` (now integrated as `ownscout collect`) accepts a single-line literal `--query` (case-sensitive substring), optional `--ext`, and `--limit` default 64/max 512; it fails rather than truncates on excess matches or bytes, caps encoded packet and normalized line bytes at 1 MiB, and emits no partial packet. [OwnScout README](https://github.com/sxnzs/ownscout/blob/main/README.md); [collector collect.go](https://github.com/sxnzs/ownscout/blob/main/internal/contextengine/collect.go)
- A live check on this repo: `bin/ownscout-blood --repo . --ext go --query 'func VerifyPacket('` returned one packet with one evidence item—`internal/evidence/evidence.go:52:52`, `kind:"source"`, `source:"bgrep"`, SHA-256 content hash, `verifier_status:"verified"`, no snippet, symbol name, relation, or uncertainty field—and budget `used_evidence:1`, `max_evidence:64`, `used_bytes:77`, `max_bytes:1048576`. [OwnScout README](https://github.com/sxnzs/ownscout/blob/main/README.md); local probe 16 Dec 2026
- The packet contract stabilizes proof fields (`evidence_id`, `kind`, `path`, `commit`, `line_start`, `line_end`, `source`, `content_hash`, `collected_at`, `verifier_status`) and outcomes/actions, not snippets or semantic claims; the contract says a passing check means cited lines match, not that the function is correct. [packet-v1 spec](https://github.com/sxnzs/ownscout/blob/main/specs/packet-v1.md); [OwnScout README](https://github.com/sxnzs/ownscout/blob/main/README.md)
- OwnScout has no daemon, no network, no repository mutation, and only writes the explicit out-of-repo ledger; `--json` returns one machine-readable result line with `command`, `ok`, `summary`, `details`, `next_action`. [OwnScout README](https://github.com/sxnzs/ownscout/blob/main/README.md)

### Candidate output shape (proposal)
A useful context response should be compact structured text/JSON with these sections: **answer/lead** (one sentence), **evidence entries** each combining a stable `id`, symbol/signature, path + line range, a 1–8 line snippet, content hash/freshness, and confidence; **relations** as directed/reverse edges to symbols/tests/docs with a reason; **uncertainty** naming what was not checked, budget-limited, or ambiguous; **omitted** listing excluded paths/symbols and why with counts; **next** actions and expand handles. It should not dump the packet's schema metadata unless requested for verification, and it should not claim correctness of cited code.

### Concrete query and realistic proposed result
Query on this repo: **"How does `--relocate` decide where failed evidence moved, and can it turn a failure into a pass?"** Proposed default budget: 700 tokens (illustrative; ~420 estimated used, hard cap enforced).

```text
context q-relocate-8612 | answer:
No. Relocation is diagnostic only: a moved span remains failed at its cited location.
It probes same-length windows in the same file, nearest-first, within an 8 MiB byte budget.

evidence (verified against working tree, HEAD 862b76fd):
E1 internal/evidence/relocate.go:19-24  [package anchor re-resolution; sha256 c02cc9b1…]
   "Relocation never changes a span's status, the report counters, the exit code, or any ledger
    byte: a span whose content has moved is NOT current at the cited location, so it stays 'failed'."
E2 internal/evidence/relocate.go:189-199  [func relocationClause; sha256 7f3170fd…]
   found -> "; content relocates to lines L1-L2 (shift +N; nearest matching window)"
   exhaustive -> "; content not found elsewhere in this file"
   otherwise -> "; relocation search stopped after its byte budget"
E3 internal/evidence/evidence.go:42-46  [type Options.Relocate; sha256 f131efbe…]
   "Relocate re-resolves an evidence span whose content hash does not match ... diagnostic only:
    relocation never changes a span's status, the report counters, or the exit code."
E4 internal/cli/cli.go:332-338  [func evidenceVerify; sha256 68df5d99…]
   passes Options{Relocate: flags["--relocate"] != ""}; !report.Ok -> exit 1.
relations:
  cli.evidenceVerify -> evidence.VerifyPacketWithOptions -> relocationClause -> resolveAnchor
  contract: internal/cli/features_test.go:163 asserts the relocation message; docs/EXPERIENCE.md:43 shows example
uncertainty:
  same-file, same-line-count windows only (relocate.go:120-179); "not found elsewhere" is only stated
  when exhaustive; budget stop is not proof content is absent. Packet has no original anchor origin or
  cited text, only SHA-256 + recorded line count (relocate.go:12-17). No cross-file relocation, no history check.
omitted:
  full bodies of resolveAnchor/verifyOne, remaining packages/tests/docs, Git history, other search hits,
  packet JSON fields, ledger (no ledger write). Expand handles: E1,E2,E3,E4.
next: expand(E2, window=12) for implementation; expand(E4, relations=callers) or verify packet with --relocate.
```

This result gives an agent enough to answer or decide where to edit while leaving optional detail behind handles. It deliberately omits full function bodies, unrelated packages, history, and exact packet serialization; the quoted snippets are selected, line-numbered, and have hashes so they can be rechecked.

### Inferences
- Agents need three affordances, not ten tools: (1) a budgeted **context query** that returns answer + ranked evidence + uncertainty + omitted; (2) an **expand** operation keyed by stable evidence/symbol IDs with a token/line/window budget; (3) optional **verify/freshness** on a handle or packet. Existing Pi/OpenCode `read`/`grep`/`glob` remain the fallback for exploration, so OwnScout should return line references that make those calls surgical.
- A context response should be derived from verified evidence but must include actual code snippets read at request time; otherwise it cannot compete with Aider-style repo maps or Augment's code slices. Keep packet-v1 immutable for proof/audit and add a separate `context`/presentation schema with explicit freshness and omitted markers.
- For Pi/OpenCode, the smallest tool surface is one tool (`ownscout_context`) plus one (`ownscout_expand`), with optional a third verify command. OpenCode Code Mode can combine calls; Pi custom tools are model-callable with typed schemas. Avoid replacing `read`/`grep`/`glob` or adding a bloated overlapping tool set (Anthropic warns bloated tools create ambiguous choice points).
- Use structured snippets and plain-text framing each entry with a stable ID, path:lines, symbol, and freshness marker; include a short "answer" line first because agents decide whether to expand from that.

### Gaps
- No benchmark of OwnScout as a context engine or of the proposed result format was run; token estimates and ranking quality are untested.
- OpenCode/Pi do not document a universal "context tool result" schema; plugin APIs differ, so exact rendering will need per-host prototypes.
- No verified independent benchmark for Augment's Context Engine claims beyond its own page; competitor performance numbers should be treated as marketing claims unless corroborated.

## How do repo maps, packing, reranking, and progressive context exposure trade off?

### Takeaway
Repo maps are cheap orientation but lose bodies and dynamic relationships; packing maximizes fit but risks silent loss; reranking improves relevance at compute/latency cost; progressive exposure minimizes tokens but adds turns and requires good handles and uncertainty signals. A competitive design is hybrid: a tiny ranked orientation pack plus verified snippets and explicit expand handles.

### Cited Findings
- Aider's repo map dynamically selects relevant map portions within `--map-tokens` (default 1k), using a graph ranking over file dependencies; it can expand when no files are in chat and includes only important identifiers/definitions rather than every symbol. [Aider Repository map](https://aider.chat/docs/repomap.html), accessed 16 Dec 2026; [Aider repomap article](https://aider.chat/2023/10/22/repomap.html), published 22 Oct 2023
- Aider notes whole-file context is bulky and wastes context window, while a map lets the model identify which files to add to chat. [Aider repomap article](https://aider.chat/2023/10/22/repomap.html), published 22 Oct 2023
- Anthropic describes context as a finite attention budget; more tokens can reduce accurate recall ("context rot"), and just-in-time retrieval via lightweight identifiers avoids preloading everything while progressive disclosure lets an agent assemble understanding layer by layer. It also says runtime exploration is slower than precomputed retrieval and poor guidance can make agents chase dead ends. [Anthropic context engineering](https://www.anthropic.com/engineering/effective-context-engineering-for-ai-agents), published 29 Sep 2025
- Anthropic advises clearing old tool results as low-hanging superfluous context and names compaction, structured note-taking, and sub-agents that return condensed summaries as long-horizon strategies; sub-agents may explore massively but return only a condensed summary (often 1,000–2,000 tokens). [Anthropic context engineering](https://www.anthropic.com/engineering/effective-context-engineering-for-ai-agents), published 29 Sep 2025
- Augment claims it compresses context without losing critical information, ranks/prioritizes by task relevance, and sends only the slice the task touches; it also shows a UI where context coverage is partial (4 of 10 files, 2,847/32k tokens) and distinguishes keyword/semantic matches. [Augment Context Engine](https://www.augmentcode.com/context-engine), accessed 16 Dec 2026
- OpenCode `read` bounds output (2,000 lines/50 KiB per page; lines shortened after 2,000 chars); `grep` bounds matching lines (default 100); `shell` shortens large output while retaining the complete output in a managed file; `execute` processes intermediate values without adding every value to model context. [OpenCode Tools](https://opencode.ai/docs/tools/), accessed 16 Dec 2026
- OwnScout's collector is fail-closed rather than truncating (`--limit` 1–512; fail when exceeded) and caps packet/line bytes, which protects evidence integrity but can deny an agent any context when a query is broad. [OwnScout README](https://github.com/sxnzs/ownscout/blob/main/README.md)
- Augment's page contrasts broad exploratory search (multiple turns/cache reads) with pre-ranked slices; this is a product positioning claim, not an independently verified causal result. [Augment Context Engine](https://www.augmentcode.com/context-engine), accessed 16 Dec 2026

### Inferences
- Trade-off table (proposed):
  - **Repo map**: best for orientation, cross-file vocabulary, signatures, and first-turn navigation; weak for exact current code, runtime behavior, and edits; refresh cost and graph staleness are risks. Use a small global map plus task-focused map slice, not full code.
  - **Packing**: hard token budget controls cost; naive packing drops uncertainty/omitted counts and makes silent truncation; fail-closed is right for proof packets but wrong for exploratory context—return a valid partial answer with explicit `omitted` and expand handles instead of no answer. Reserve budget for answer, uncertainty, and next actions (e.g., ~15–20%), and avoid mixing proof metadata into model tokens.
  - **Reranking**: necessary once candidates exceed budget; lexical/deterministic ranking is cheap and explainable, semantic/graph ranking adds recall at index/compute cost and may hide why a result was chosen. Expose score/reason and allow pure-lexical fallback; rerank before packing, not after.
  - **Progressive exposure**: saves upfront tokens and matches just-in-time retrieval, but costs turns and can fail if the agent doesn't know to expand. Mitigate with an informative initial pack, explicit omitted counts, stable handles, and suggested next expansions; do not force a round trip for the core answer.
- A good default is hybrid: first response includes a few high-confidence snippets plus relation pointers and a small repo orientation; expansion gives implementation bodies, callers/callees, tests/docs, or surrounding lines on demand. This mirrors Aider's map-plus-file-add and Anthropic's hybrid recommendation.
- OwnScout's differentiation should be freshness/verifiability per snippet, not just retrieval rank: show current/stale/moved status alongside each evidence handle, and keep relocation/uncertainty visible rather than silently dropping stale spans. A context engine that silently drops changed code hides why the answer may be incomplete.

### Gaps
- No controlled experiment here compares map-only, map+packed snippets, semantic reranking, and progressive expansion on turn count, tokens, edit correctness, or latency; these trade-offs are reasoned from primary docs, not measured.
- No verified independent study quantifies "context rot" thresholds for code agents specifically; Anthropic cites context-rot observations and architectural reasons, not a code-task curve.
- Augment's token/spend/quality claims and compression details lack independent verification in the fetched material.

## Which interface should come first, and how can an agent request more without context bloat?

### Takeaway
First ship a deterministic CLI context contract plus a thin OpenCode/Pi tool wrapper: `context` (budgeted query) and `expand` (bounded handle/cursor), not MCP or a daemon. MCP can wrap the same contract later for portability, but plugins/tools are where OpenCode/Pi expose permissions and Code Mode integration now.

### Cited Findings
- OpenCode plugins can register tools/commands, hooks, storage, and event subscriptions; local plugins load from `.opencode/plugins/` or `plugins` config, and server plugins run inside the OpenCode server with client-like session/VCS access. [OpenCode Build: Plugins](https://opencode.ai/docs/build/plugins); [Server plugins](https://opencode.ai/docs/build/plugins/server), accessed 16 Dec 2026
- OpenCode `execute` exposes tools in Code Mode and processes results without adding every intermediate value to model context; direct tools (including MCP with `codemode:false`) are listed with full definitions in every request. [OpenCode Tools](https://opencode.ai/docs/tools/), accessed 16 Dec 2026
- Pi extensions support custom tools via `pi.registerTool()`, custom commands, lifecycle/events, and session persistence; Pi extensions can be single-file local modules or packages distributed via npm/git. [Pi Extensions](https://github.com/earendil-works/pi/blob/main/packages/coding-agent/docs/extensions.md), latest commit 2026-12-16
- MCP is an open standard for connecting applications to external tools/resources/prompts; its 2026-07-28 revision is stateless (no protocol-level sessions), with explicit handles for cross-call state and tool schemas exposed to clients. [MCP introduction](https://modelcontextprotocol.io/docs/getting-started/intro); [MCP 2026-07-28 changelog](https://modelcontextprotocol.io/specification/2026-07-28/changelog), revision dated 2026-07-28
- OwnScout's verifier is a standalone dependency-free CLI with no network/daemon and reproducible JSON; its collector/verifier separation supports a local deterministic pipeline. [OwnScout README](https://github.com/sxnzs/ownscout/blob/main/README.md)
- Anthropic recommends minimal, non-overlapping tool sets and "just in time" lightweight references; Aider's map lets the model request specific files when it needs more. [Anthropic context engineering](https://www.anthropic.com/engineering/effective-context-engineering-for-ai-agents), published 29 Sep 2025; [Aider repomap article](https://aider.chat/2023/10/22/repomap.html), published 22 Oct 2023
- OpenCode `read` supports `offset`/`limit` paging, giving a concrete model for bounded expansion by line window rather than full-file dumps. [OpenCode Tools](https://opencode.ai/docs/tools/), accessed 16 Dec 2026

### Proposed expansion protocol (avoiding context bloat)
- Every top-level result carries a `context_id`, stable evidence/symbol IDs, and an `omitted` summary with counts and cursor/handle. Keep the default response budget small (suggested 500–1000 tokens; Aider uses 1k default for its map) and enforce a hard cap.
- `expand(context_id, ids=[E2], mode="snippet"|"symbol"|"relations"|"window"|"tests_docs", budget_tokens=N, cursor=...)` returns only the requested delta—selected lines, function body, caller/callee edges, or matching tests/docs—with the same IDs and freshness. A `truncated: true` plus remaining handles/counts or `next_cursor` lets the agent request more without repeating the query.
- Prefer line-window expansion via existing `read` (`path`, line range) for code bodies, and reserve context-engine expansion for semantic handles (relations, omitted groups, alternate snippets). If expansion would exceed budget, return an outline/signature plus handles rather than silently truncating; when evidence fails freshness, return moved/absent diagnostics and require re-collection, never serving stale snippet text as current.
- Do not require a fresh search to expand; cache stable IDs server/local-session-side for the context lifetime (OpenCode plugin `ctx.storage` or Pi session state), but keep stored data minimal (paths, hashes, handles, not full source). Avoid giving the model a large packet JSON or all candidate hits; let it escalate from answer → snippet → symbol body → relations/tests as needed.
- Suggested first interface: a CLI command (`ownscout context --query ... --budget-tokens ... --json` and `ownscout context expand --context-id ... --id ...`) because it is testable, host-neutral, deterministic, and preserves OwnScout's no-daemon trust boundary. Then wrap it as one OpenCode/Pi tool pair (`ownscout_context`, `ownscout_expand`) with typed schemas and permission checks; defer MCP until cross-client demand is demonstrated, and if added make it a local stdio wrapper of the same contract.

### Inferences
- Interface priority should be CLI → OpenCode/Pi plugin tool → MCP, not MCP first: the first two give lifecycle hooks (e.g., freshness on resumed work), local permissions, and Code Mode support; MCP gives breadth but adds schema/tool-definition overhead and no host lifecycle. This is an inference from the cited surfaces and Anthropic's minimal-tool guidance.
- The competitive unit is the **verified actionable slice**, not a repo map or a packet: answer + small snippets + relations + uncertainty + freshness + expand handles. Repo maps orient, OwnScout proves freshness, and the context layer packs/ranks the slice; none alone matches Augment's retrieval-to-action positioning.
- Metrics for this interface: first-response tokens vs budget, percent tasks answered without expansion, expansions per task, turns-to-first-correct-edit, stale/moved snippet detection, snippet freshness after edits, omission transparency (agents can recover omitted items), and latency. A/B against existing OpenCode/Pi grep+read baseline on the same task set before claiming parity with Augment.
- Risk: model-facing context delivery may duplicate existing repo-map/retrieval features; OwnScout should emphasize verified freshness and explicit uncertainty, and keep output tool-light to avoid becoming another noisy search tool.

### Gaps
- No prototype or user testing of CLI/tool schemas, token budgeting, ranking, or expansion success on Pi/OpenCode was performed; exact schema names and limits need implementation validation.
- No directly comparable public benchmark result for Pi/OpenCode context tools or OwnScout was found; Augment's claimed benchmark is vendor-supplied.
- How best to integrate an AST/LSP index for symbol/relation extraction while preserving OwnScout's dependency-free/no-daemon boundary is unresolved; an optional local index or adapter would need its own data-minimization and trust analysis.
- Exact token accounting differs by model/tokenizer; the 500–1000 token suggestion and 700-token example are pragmatic starting points, not measured optima.
