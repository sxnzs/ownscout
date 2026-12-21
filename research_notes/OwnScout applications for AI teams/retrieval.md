# Evidence Verification for Repository QA and Retrieval-Augmented Coding Assistants

Context: OwnScout README (local `README.md`, accessed 16 Dec 2026) states it answers "is this evidence still current in this working tree, right now?" by strict contract validation, SHA-256 re-hashing of cited spans, dependency-graph checks and an audit ledger. It explicitly says "A passing check means the cited lines still match, not that the function is correct", verifies "the cited content, not the Git history or the completeness of a search", and does no network access. So OwnScout covers **citation freshness** only, not entailment, recall, grounding quality or hallucination.

## What have published code retrieval/QA benchmarks measured?

### Takeaway
Published benchmarks measure retrieval relevance/recall and downstream functional correctness (tests, pass@k, next-line exact match) over static snapshots, or evaluate RAG grounding with LLM-judged faithfulness; none measured whether a citation remains fresh after the repository changes.

### Cited Findings
- CodeSearchNet Challenge (arXiv:1909.09436v3, last revised 8 Jun 2020) evaluates semantic code search with 99 natural-language queries and about 4k expert relevance annotations over ~6 million functions in six languages; metrics are relevance/ranking of retrieved functions, not citation freshness or entailment of a claim. — [arXiv:1909.09436](https://arxiv.org/abs/1909.09436)
- RepoBench (arXiv:2306.03091v2, last revised 4 Oct 2023) targets repository-level code auto-completion in Python and Java with three tasks: RepoBench-R measures retrieving the most relevant cross-file snippets, RepoBench-C next-line prediction, and RepoBench-P the pipeline combining retrieval and completion. It scores retrieval and completion, not whether a cited line still exists or supports a statement. — [arXiv:2306.03091](https://arxiv.org/abs/2306.03091)
- CodeRAG-Bench (arXiv:2406.14497v2, last revised 26 Feb 2025) aggregates five context sources (competition solutions, tutorials, library docs, StackOverflow, GitHub repos) across basic, open-domain and repository-level code generation; it measures whether retrieved context improves generated-code quality and reports that retrievers struggle with limited lexical overlap and generators fail to use contexts effectively. It does not isolate citation staleness or claim entailment. — [arXiv:2406.14497](https://arxiv.org/abs/2406.14497)
- SWE-bench (arXiv:2310.06770v3, last revised 11 Nov 2024; ICLR 2024) evaluates issue resolution on 2,294 real GitHub issues from 12 Python repositories by whether the edited codebase resolves the issue (tests); it requires multi-file context but does not score citation validity. — [arXiv:2310.06770](https://arxiv.org/abs/2310.06770)
- Ragas (arXiv:2309.15217v2, last revised 28 Apr 2025) proposes reference-free RAG dimensions: retrieval system ability to identify relevant and focused passages, LLM faithfulness in exploiting passages, and generation quality; faithfulness targets hallucination/grounding via model-based assessment, not deterministic byte-level freshness. — [arXiv:2309.15217](https://arxiv.org/abs/2309.15217)

### Inferences
- Benchmark metrics cluster into: retrieval recall/relevance (CodeSearchNet, RepoBench-R, CodeRAG retrieval), end-task correctness (RepoBench-C/P, CodeRAG generation, SWE-bench tests), and LLM-judged grounding/faithfulness (Ragas). Citation freshness under repository mutation is an orthogonal dimension absent from these suites.
- OwnScout's own README limits its guarantee to cited-content byte equality and explicitly disclaims correctness and search completeness, consistent with the gap above.

### Gaps
- No verified source found that benchmarks citation freshness (post-citation edits, line shifts, renames) separately from retrieval recall or answer correctness.
- Production assistant documentation (e.g., vendor RAG/citation features) was not verified: web search returned rate-limit/402 errors; only primary arXiv pages were checked. Only 5 dated arXiv URLs verified (CodeSearchNet, RepoBench, CodeRAG-Bench, SWE-bench, Ragas).

## What concrete existing baseline and experiment would quantify added value of Blood+OwnScout?

### Takeaway
No published evaluation of Blood+OwnScout was found; a controlled mutation experiment on an existing repo-level benchmark, with a plain-search baseline and separate freshness, entailment and recall metrics, would isolate its added value.

### Cited Findings
- OwnScout's collector (`ownscout-blood`, now integrated as `ownscout collect`) runs Blood's `bfd`/`bgrep`, hashes each observed line, rechecks with OwnScout, and requires HEAD stability before emitting a packet; the verifier later re-hashes cited spans and can relocate moved content without changing the failing verdict. — [OwnScout README](../../README.md) (local, accessed 16 Dec 2026)
- Existing repo-level benchmarks supply tasks and context sources: RepoBench-R provides cross-file retrieval examples — [arXiv:2306.03091](https://arxiv.org/abs/2306.03091); CodeRAG-Bench provides repository-level tasks and retrieval evaluation — [arXiv:2406.14497](https://arxiv.org/abs/2406.14497); SWE-bench provides real issue tasks with patch/test-based success labels — [arXiv:2310.06770](https://arxiv.org/abs/2310.06770).
- Ragas defines separate retrieval and faithfulness axes, supporting separate reporting rather than a single score — [arXiv:2309.15217](https://arxiv.org/abs/2309.15217).

### Inferences
- Proposed baseline: an LLM coding assistant using the same repository snapshot and plain lexical/semantic retrieval (e.g., `bgrep`/`bfd` without packet verification, or the benchmark's standard retriever) that returns answers with file/line citations.
- Proposed experiment: take repository-level tasks (e.g., RepoBench-R/CodeRAG-Bench repository split or SWE-bench repos), let the baseline collect citations at commit C, then apply controlled repository mutations before a second agent consumes them: (a) insert N lines above cited spans (line shift); (b) edit cited hunk content (semantic drift); (c) rename/move file; (d) no-op control. Compare baseline citation use vs Blood+OwnScout packet collection + `contract validate` + `evidence verify --relocate`, measuring: stale-citation acceptance rate (citations consumed although content changed), relocation recovery rate, contract rejection rate, and separate human/LLM-judged entailment (does cited span support the claim), answer correctness and retrieval recall. Report freshness metrics separately from entailment/recall to avoid conflating them.
- Added value is the reduction in stale-citation acceptance and improved auditability at mutation points, with no expected change in semantic entailment or recall unless the assistant uses rejection to re-search.

### Gaps
- No published measurements of OwnScout or Blood+OwnScout on these benchmarks; thresholds, sample sizes and effect sizes would need to come from a new experiment. The mutation/ablation protocol above is a proposed design, not a published result.
