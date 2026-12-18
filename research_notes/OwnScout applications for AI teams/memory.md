# Persistent AI Coding-Agent Memory, Compaction, and Stale Saved Plans

All URLs checked 16 Dec 2026. Four dated primary URLs verified: Anthropic engineering (29 Sep 2025), LongMemEval (14 Oct 2024; rev. 4 Mar 2025), Zep (20 Jan 2025), and Mem0 (28 Apr 2025). Zep and Mem0 papers are vendor-authored, so their comparative results are not independent.

## Key Question 1: Which memory types can be rechecked cheaply, and which become outdated without changing cited lines?

### Takeaway
Byte-bound code citations are cheap and deterministic to recheck, but they prove snapshot identity, not semantic truth. Notes, summaries, plans, extracted facts, and preferences can go stale with no edit to cited lines; temporal/LLM memory systems catch some of this, but only when new contradicting information is ingested.

### Cited Findings
- Anthropic's engineering guide (29 Sep 2025) says Claude Code compaction summarizes message history, preserves architectural decisions, unresolved bugs and implementation details, discards redundant tool outputs/messages, and resumes with the summary plus the five most recently accessed files. It also describes structured note-taking (e.g., `NOTES.md`) and just-in-time glob/grep search that bypasses stale indexes, versus `CLAUDE.md` files dropped into context up front. — [Source](https://www.anthropic.com/engineering/effective-context-engineering-for-ai-agents)
- Anthropic's official memory tool (`memory_20250818`) stores client-side files under `/memories` with `view`, `create`, `str_replace`, `insert`, `delete`, and `rename`. Claude is prompted to view memory before starting; the docs suggest expiring unused memory files and warn that the multisession progress-log pattern restores state "without re-exploring the code base" while completion must be confirmed by end-to-end verification. No automatic binding to source code is specified. — [Source](https://platform.claude.com/docs/en/agents-and-tools/tool-use/memory-tool)
- The MCP Knowledge Graph Memory Server stores atomic observation strings on entities that can be added or deleted independently; search is over names, types, and observation text. Its documented schema has no source URL, file hash, timestamp, or validity interval. — [Source](https://github.com/modelcontextprotocol/servers/tree/main/src/memory)
- AGENTS.md is committed plain Markdown and "living documentation"; the closest file takes precedence and freshness depends on humans updating it, not per-assertion verification. — [Source](https://agents.md/)
- LongMemEval (ICLR 2025) has 500 questions covering information extraction, multi-session reasoning, temporal reasoning, knowledge updates, and abstention. It reports 30–60% accuracy drops for long-context LLMs on ~115k-token histories; in a pilot, ChatGPT with GPT-4o scored 0.5773 versus 0.9184 for offline reading, and Coze with GPT-4o scored 0.3299. The authors observed ChatGPT overwriting information and Coze failing to record indirectly supplied facts. — [Source](https://arxiv.org/abs/2410.10813)
- Zep (20 Jan 2025) uses a bi-temporal knowledge graph tracking event time and ingestion time. An LLM compares new edges with semantically related existing edges; temporally overlapping contradictions invalidate old edges by setting `t_invalid` to the new edge's `t_valid`, and newer information is prioritized. — [Source](https://arxiv.org/abs/2501.13956)
- Mem0 (28 Apr 2025) extracts candidate facts and compares them with similar existing memories; an LLM chooses `ADD`, `UPDATE`, `DELETE`, or `NOOP`. Its graph variant adds LLM-based conflict detection and resolution. — [Source](https://arxiv.org/abs/2504.19413)
- OwnScout's design re-reads and SHA-256 re-hashes cited spans; moved spans fail, and `--relocate` reports the new location without changing the verdict. Its README explicitly limits a pass to "cited lines still match, not that the function is correct." — [Source](https://github.com/sxnzs/ownscout)

### Inferences
- **Cheaply rechecked with high confidence:** "these bytes at this path/span equal snapshot S" (rehash only the cited bytes), "this file/blob exists", "the store still contains note N", or "the working tree still matches this hash." Cost is linear in cited bytes, not repository size.
- **Cheap to read back but not cheaply proven current:** mutable observations, memory files, progress logs, plans, and extracted preferences. Readback proves storage, not freshness or truth.
- **Outdated without cited-line changes:** semantic/behavioral assertions when a callee, configuration, default, feature flag, dependency, or caller changes elsewhere; test/CI/environment status; plans or decisions superseded by later choices; user identity/preferences changed over time; relative-time or version claims. LongMemEval's knowledge-update and abstention categories, and Zep's temporal invalidation model, target these failure modes.
- **Recheckability by memory type:**
  - Source-bound code citation (path + range + hash): deterministic `O(span bytes)` check of byte identity; blind to semantic invalidity elsewhere and rejects benign line moves.
  - Repo rules/`AGENTS.md`: cheap file read, always current text, but no per-claim proof and stale if unedited.
  - Progress logs/notes/plans: cheap readback, high drift risk; compaction discards raw tool outputs that could re-establish them.
  - Atomic knowledge-graph observations: cheap retrieval, but manual deletion/expiry only.
  - Extracted facts (Mem0): storage lookup cheap; semantic currency depends on an LLM update pipeline being fed the change.
  - Temporal facts (Zep): supports supersession via validity intervals, but rechecking requires semantic comparison, not a hash, and only triggers on ingested contradictions.
  - Derived summaries/embeddings: source-drift detection is cheap if source hashes/IDs are retained; semantic faithfulness is not.

### Gaps
- No published benchmark measures false-positive stale acceptance of code-citation verification or saved coding-agent plans. LongMemEval, Mem0, and Zep evaluate dialog-memory QA/retrieval, not code assertions.
- No primary source quantifies how often saved plans go stale in real coding-agent sessions or how much scoped checks save versus fresh search.
- Zep and Mem0 evidence is vendor-authored; no independent coding-memory comparison was found.

## Key Question 2: Scoped test versus fresh search—what should be measured, and who competes?

### Takeaway
Run a paired mutation study that separates cited-byte drift from semantic/supersession drift. Exact-span rehash should win on changed citations but lose on benign moves (false alarms) and unchanged-line semantic decay; position it as verify-then-repair, with fresh search and relocation as fallbacks and dependency checks for semantic claims.

### Cited Findings
- Anthropic says runtime glob/grep exploration is slower than pre-computed retrieval but "effectively bypasses the issues of stale indexing"; it also says compaction discards raw tool outputs while memory files preserve state across resets. — [Source](https://www.anthropic.com/engineering/effective-context-engineering-for-ai-agents)
- LongMemEval reports retrieval Recall@k/NDCG@k and LLM-judged QA accuracy, with human-annotated evidence locations; it does not report a verification false-positive rate. Its knowledge-update and abstention subsets are the closest existing eval analog for stale memory. — [Source](https://arxiv.org/abs/2410.10813)
- Mem0 evaluates QA on LOCOMO with an LLM judge plus latency/token cost; Zep reports DMR and LongMemEval accuracy/latency. Neither reports stale-assertion acceptance or false-alarm rates for scoped rechecks. — [Sources](https://arxiv.org/abs/2504.19413) and [Sources](https://arxiv.org/abs/2501.13956)
- OwnScout intentionally rejects moved spans; `--relocate` is diagnostic only and never repairs the verdict. — [Source](https://github.com/sxnzs/ownscout)
- Adjacent implementations: Zep invalidates temporal contradictions; Mem0 mutates memories with LLM-selected operations; MCP memory graph requires explicit observation deletes; Claude memory files and AGENTS.md rely on reading committed/client-side text. None documents deterministic span-level code freshness checks. — [Zep](https://arxiv.org/abs/2501.13956), [Mem0](https://arxiv.org/abs/2504.19413), [MCP](https://github.com/modelcontextprotocol/servers/tree/main/src/memory), [Claude](https://platform.claude.com/docs/en/agents-and-tools/tool-use/memory-tool), [AGENTS.md](https://agents.md/)

### Proposed Evaluation (Inferences)
1. **Corpus:** 200–400 assertions mined from saved coding-agent memories, handoffs, and plans, each with file/path/span/commit and paired ground truth across two revisions. Stratify mutation classes: (a) no-op, (b) benign line shift/reformat, (c) cited span edited, (d) semantic invalidation elsewhere with cited lines unchanged, (e) supersession/time expiry.
2. **Arms:** OwnScout scoped rehash; fresh `bfd`/`bgrep` or agentic search; hybrid (rehash then relocate/search); Git commit/blob diff; AST/LSP/symbol-reference check where available.
3. **Metrics, with explicit denominators:**
   - **Stale-acceptance false-positive rate** = stale assertions judged current / all stale assertions. Report overall and separately by class; do not pool class (c) with (d)/(e), because deterministic hashing solves the former by construction and is expected to miss the latter.
   - **False-alarm rate** = current assertions rejected / all current assertions (expect nonzero on class b for exact-span checks).
   - **Stale-detection recall** by class; **precision of failures** = truly stale / all rejected-or-flagged.
   - **Cost:** median/p95 check time, bytes hashed, files/bytes scanned by fresh search, tokens injected, and recovery success after a failure.
   - Sample-size rule: ~300 per stratum if targeting ~1% resolution; zero false accepts in 300 gives a one-sided 95% upper bound near 1% (rule of three). Report confidence intervals, not just point estimates.
4. **Decision rule:** accept scoped rehash as a cheap first gate for classes (a)/(c); require dependency/precondition hashes or re-run tests for semantic claims; route moved or failed checks to relocation/fresh search; measure false alarms explicitly so users know line moves are intentionally not "passing."

### Existing Competitors (Inferences based on cited findings)
- **Fresh agentic search / grep** (Anthropic glob/grep, ripgrep-style tools): current by construction and handles moved code, but has no saved-assertion binding, costs runtime/tokens, and may retrieve current lines that contradict the old claim without flagging it.
- **Git content addressing/diff** (blob hashes, `git log -L`): cheap snapshot provenance for committed content; does not cover uncommitted working-tree drift or semantic invalidation elsewhere.
- **Symbol/AST/code-graph analyzers (LSP, Semgrep/Sourcegraph-style):** resolve renames and dependencies better than span hashing, but need indexes/builds, are language-specific, and still do not establish behavioral or plan correctness.
- **Memory/context systems** (Zep, Mem0, Claude memory tool, MCP memory graph, AGENTS.md): manage persistence, retrieval, compaction, and some supersession; none supplies deterministic source-span freshness and fail-closed verification. Zep is closest on temporal staleness, Mem0 closest on automated consolidation, and AGENTS.md closest on repo-local versioned instructions.

### Gaps
- No standardized corpus or published false-positive metrics for "is this saved coding-agent assertion still current?"
- No direct head-to-head study of scoped hash verification versus fresh search, Git diff, or temporal memory systems on code memory.
- Optimal threshold for false alarms versus freshness guarantees is unmeasured; would need user tolerance study.

## Key Question 3: What should OwnScout build or claim for AI coding teams?

### Takeaway
OwnScout should be a freshness gate for snapshot-pinned claims, not a general memory or truth oracle: bind assertions to source hashes, mark dependency/expiry classes, and fall back to fresh search when bytes moved or semantics may have drifted.

### Cited Findings
- Anthropic's multisession pattern restores progress from memory files at session start and requires end-to-end verification before marking work complete; compaction preserves continuity but discards raw tool outputs. — [Source](https://platform.claude.com/docs/en/agents-and-tools/tool-use/memory-tool); [Source](https://www.anthropic.com/engineering/effective-context-engineering-for-ai-agents)
- LongMemEval finds even perfect retrieval can lose up to 10 absolute QA points from suboptimal reading strategies (Chain-of-Note with JSON helps), showing that retrieving memory and using it correctly are separate problems. — [Source](https://arxiv.org/abs/2410.10813)
- Zep demonstrates validity intervals and invalidation of superseded facts; Mem0 demonstrates explicit update/delete operations; MCP memory graph demonstrates atomic observations with manual deletion. — [Zep](https://arxiv.org/abs/2501.13956), [Mem0](https://arxiv.org/abs/2504.19413), [MCP](https://github.com/modelcontextprotocol/servers/tree/main/src/memory)
- OwnScout defines a strict packet contract, fail-closed SHA-256 span verification, optional relocation diagnostics, and a hash-chained audit ledger; verification is deterministic and repository-read-only. — [Source](https://github.com/sxnzs/ownscout)

### Inferences
- **Memory assertion layers for OwnScout:**
  1. **Snapshot-pinned claims:** path, span, SHA-256, commit + dirty-tree note, created/expiry metadata; cheap scoped rehash on every resume/handoff.
  2. **Dependency-bound claims:** include hashes of referenced symbols, config, or tests where practical; this partially covers semantic invalidation without claiming proof of behavior.
  3. **Episodic/decision records:** append-only with timestamp and session/message provenance; audit history, not current truth, unless revalidated.
  4. **Derived summaries/plans:** store source IDs/hashes, mark as derived, expire or regenerate when sources drift; never silently treat compaction output as evidence.
- **Workflow:** scoped rehash first; on failure report moved/absent with `--relocate`, then fresh search/re-derivation; for semantic claims require re-running tests or dependency checks. Keep the original packet immutable and record the rejection rather than repairing it in place.
- **Product/metrics:** publish the mutation benchmark above with stale-acceptance FP rate, false-alarm rate, cost, and token savings versus fresh search. Use wording "cited bytes still current" rather than "correct."
- **Positioning:** complement memory frameworks and fresh search by supplying the missing deterministic freshness/provenance layer; borrow temporal validity metadata from Zep and repo-local conventions from AGENTS.md without adopting LLM-only invalidation as proof.

### Gaps
- Need a real, consented corpus of coding-agent sessions with annotator protocol for "still current" ground truth, especially semantic dependency invalidation.
- Dependency/precondition tracking feasibility and acceptable false-alarm rate are unproven; no user study found.
- Dated primary-source verification is limited to four URLs above; official docs, MCP server README, and AGENTS.md are undated pages accessed 16 Dec 2026.
