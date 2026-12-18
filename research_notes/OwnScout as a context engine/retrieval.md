# Local-First Code Retrieval for Natural-Language Queries

Scope: concrete retrieval/ranking design for OwnScout's optional `bfd`/`bgrep` collector, Go verifier and `npm`-free repository, aimed at the capability Augment Code markets as its Context Engine. Sources checked 16 Dec 2026; 5 dated URLs below.

## What does empirical evidence say about lexical, dense, learned reranker, graph and hybrid baselines?

### Takeaway
Dense code embeddings beat lexical BM25 on average but no model dominates every task and larger dense models cost much more latency and index memory; graph expansion + hybrid retrieval show strong gains on repository/architectural queries, while learned cross-encoder reranking gave a real but small gain over a strong dense baseline and has only been checked here outside code.

### Cited Findings
- CoIR (code information retrieval benchmark, 10 datasets, 8 tasks, 14 languages; arXiv:2407.02883v3, revised 6 Jun 2025) evaluates 10 retrievers with NDCG@10. BM25 averaged 29.79; dense models averaged 36.40–56.26, led by Voyage-Code-002 at 56.26, but "no single model dominates across all tasks." E5-Mistral (7B) averaged 55.18 with 1,840 ms embedding latency/sample and a 2.3 GB index, versus E5-base (110M) at 50.90 avg, 7.4 ms and 0.3 GB. The paper notes benchmark overfitting on CodeSearchNet and lists limitations including single ground-truth answers and no metadata/versioning. — [CoIR, arXiv:2407.02883v3](https://arxiv.org/abs/2407.02883) (revised 6 Jun 2025; accessed 16 Dec 2026)
- Aider's open-source repo map uses tree-sitter AST parsing to extract definitions/references, builds a file-dependency graph, and runs a graph ranking algorithm to choose the most relevant symbols within a token budget (default 1k tokens), rather than only doing lexical or vector search. This is a production design description, not a controlled benchmark. — [Aider, "Building a better repository map with tree sitter"](https://aider.chat/2023/10/22/repomap.html) (22 Oct 2023; accessed 16 Dec 2026)
- Citation-Grounded Code Comprehension (preprint; arXiv:2512.12117v1, submitted 13 Dec 2025) reports, over 30 Python repositories and 180 developer queries, that combining BM25 + BGE dense embeddings + Neo4j graph expansion over import relationships outperformed single-mode baselines by 14–18 percentage points, discovered cross-file evidence missed by pure text similarity in 62% of architectural queries, and achieved 92% citation accuracy with zero hallucinations. Treat as low-confidence: single-author, unreviewed preprint with no independent replication found. — [Citation-Grounded Code Comprehension, arXiv:2512.12117v1](https://arxiv.org/abs/2512.12117) (submitted 13 Dec 2025; accessed 16 Dec 2026)
- A controlled biomedical RAG comparison (BioASQ subset, 250 QA pairs; arXiv:2605.02520v1, submitted 4 May 2026) found cross-encoder reranking achieved the best composite score (0.827) and highest contextual precision (0.852), but the plain dense baseline scored 0.822, within 0.005 points; multi-query expansion had the weakest precision (0.671). Caveat: biomedical text, not code, and only abstract/result summary checked. — [Biomedical retrieval strategies, arXiv:2605.02520v1](https://arxiv.org/abs/2605.02520) (submitted 4 May 2026; accessed 16 Dec 2026)
- Augment's Context Engine product page claims semantic indexing, relationship/dependency mapping, live stack understanding, active-vs-deprecated filtering, task-context ranking and compression; it claims 33% lower spend and 32% fewer tokens on Terminal Bench 2.0 with Opus 4.7 at effectively the same solve rate, and shows a mock semantic-retrieval trace. These are vendor marketing claims, not independently verified; no retrieval recall/entailment metrics or reproducible protocol are given. — [Augment Code, Context Engine](https://www.augmentcode.com/context-engine) (undated; accessed 16 Dec 2026)

### Inferences
- Do not default to one retriever. Evidence supports a local lexical floor for precision/identifiers, dense embeddings for paraphrase/no-literal-hit queries, and symbol/import graph expansion for cross-file architectural questions.
- Learned reranking should be opt-in and measured, not assumed: evidence checked shows marginal composite gain over a strong dense baseline (+0.005 in biomedical text) and no checked code-specific reranker head-to-head.
- OwnScout's differentiator versus Augment's vendor claims is deterministic, local, verifiable evidence: any retrieved span can be emitted as a hashed packet and rechecked before use, while recall/ranking remains separate.

### Gaps
- No checked peer-reviewed head-to-head of BM25 vs dense vs reranker on code-repository natural-language QA with the same repository snapshots and token budgets; CoIR covers function/code retrieval, not agent context packing.
- The hybrid+graph citation result (2512.12117) and reranker result (2605.02520) are outside the target setting or unreplicated; the Augment numbers are vendor claims.
- No public study checked measures Blood+OwnScout's retrieval quality or compares it with Augment's Context Engine.

## What local-first design and cheap experiments justify each layer?

### Takeaway
Build a tiered Go retrieval pipeline whose mandatory layer is lexical + AST symbol graph, with optional local dense embeddings and an optional local reranker; always verify final numbered cited spans through OwnScout packets so the verifier contract stays stdlib-only and the repository stays npm-free.

### Proposed design (concrete)
- **Inventory / verification boundary:** use `bfd` for the current working-tree file list (respects ignored/hidden/symlink rules), keep any index/cache outside the repository, and emit final selected spans as an OwnScout packet verified by `ownscout contract validate` + `ownscout evidence verify --repo . --packet p --relocate`. Do not write into the repository.
- **Layer 1 — lexical:** Go implementation of BM25 over tokens extracted from source identifiers (split camelCase/snake_case), doc comments, strings and README-ish file names; `bgrep` remains the exact literal seed generator for symbols/error strings. No model, no npm.
- **Layer 2 — symbolic graph:** use Go stdlib `go/parser`/`go/ast` for Go repos to index definitions, signatures, doc comments, imports, calls/references and tests; for other languages use regex/ctags-style fallback or optional preinstalled parser, not a Node dependency. Run personalized PageRank / bounded 1–2 hop expansion from top lexical nodes, similar to Aider's file/symbol graph, then pack neighboring definitions into the token budget.
- **Layer 3 — dense (optional):** call a local embedding endpoint (e.g. llama.cpp/Ollama or a preinstalled local binary) to embed symbol/doc chunks; store vectors in a cache outside the repo and score by cosine similarity. If no local endpoint/model is present, omit this layer cleanly — no network or cloud key required.
- **Layer 4 — learned reranker (optional):** only rerank top 20–30 fused candidates using a local cross-encoder or small local LLM; default remains deterministic structural score. Keep it opt-in until the experiment below shows a gain.
- **Fusion & packing:** combine BM25, optional dense, and graph scores via reciprocal-rank fusion (e.g. RRF k=60) plus a graph-proximity boost; deduplicate overlapping spans, prefer definitions + direct callers/callees + relevant tests, and cap output at a fixed token budget. Every returned item retains `path`, line range and content hash for packet verification.

### Cheap experiments per layer
Use one held-out set of 50–100 natural-language questions on OwnScout (or a public subset such as RepoBench-R/CoIR, but include cross-file repository questions) with manually defined gold spans from commits/issues. Run all variants locally on CPU; compare paired nDCG@10/Recall@10 with bootstrap confidence intervals and report p95 latency, index size and tokens returned.

- **Lexical floor:** baseline `bgrep` literal phrase/identifier search vs BM25 over normalized identifiers+comments. Keep BM25 only if it improves Recall@10 on paraphrase queries without losing exact-symbol queries.
- **Graph layer:** BM25 vs BM25 + 1–2-hop AST/import graph or personalized PageRank. Justify with delta on cross-file/architectural queries and cost of building the AST index; Aider and 2512.12117 motivate the hypothesis, this experiment measures the local delta.
- **Dense layer:** BM25+graph vs + local dense retrieval on queries with no literal token overlap (e.g. "audit trail" vs `ledger`). Keep only if Recall@10/nDCG@10 gain exceeds added build/query latency and cache footprint; CoIR's E5-base-vs-E5-Mistral latency/index spread warns against picking the biggest model by default.
- **Reranker layer:** fused top-20 candidates with vs without a local cross-encoder/LLM reranker. Keep only if the paired gain is clear and worth p95 latency; the checked evidence suggests gains may be small (+0.005 composite in biomedical text), and no code-specific evidence was found.
- **OwnScout wrapper:** for every returned citation, run packet verification; measure verified-citation rate and rerun after line-shift/edit mutations to confirm freshness failures are caught rather than silently cited.

### Inferences
- The cheapest defensible sequence is lexical → graph → dense → reranker, because lexical/AST graph are pure Go stdlib and cheap on CPU, while dense/reranker need a local model and add latency/memory.
- A local-first design can compete on evidence reliability and zero-network verification even if raw semantic recall trails Augment; do not claim recall parity without the experiment.
- `bfd`/`bgrep` alone cannot handle no-literal-hit natural-language questions (they only match literal lines); BM25/graph/dense expansion supplies candidate generation, while `bfd`/OwnScout still supplies exact verified spans.

### Gaps
- No existing public benchmark isolates the exact query set "natural-language repository questions with no literal hit" for OwnScout; a small human-labeled set must be created.
- Performance numbers for a Go BM25/AST graph/local embedding pipeline on OwnScout are not yet measured; the design above is proposed, not benchmarked.
- Choosing and licensing a local embedding/reranker model, and cross-language parsing beyond Go, remain open decisions.

## Hard query, ranked relevant context, and tradeoffs

### Takeaway
Example hard query: **"What stops someone writing the audit trail inside the checkout?"** Literal `bgrep` hits prose/docs (`audit trail` in README/docs) but no implementation; lexical expansion + symbol graph should rank enforcement code and its tests, demonstrating why literal-only retrieval fails and why graph+verification matters.

### Cited Findings
- CoIR's results quantify the lexical/dense tradeoff: BM25 average NDCG@10 29.79 vs dense up to 56.26, with large model costs (1,840 ms embedding/sample, 2.3 GB index for E5-Mistral vs 7.4 ms, 0.3 GB for E5-base). — [CoIR, arXiv:2407.02883v3](https://arxiv.org/abs/2407.02883) (6 Jun 2025)
- Aider demonstrates graph ranking over tree-sitter-defined symbols as a practical local design for selecting relevant code context under a token budget. — [Aider repo map](https://aider.chat/2023/10/22/repomap.html) (22 Oct 2023)
- 2512.12117 reports hybrid+graph expansion improves citation completeness and cross-file discovery in a Python preprint setting. — [Citation-Grounded Code Comprehension, arXiv:2512.12117v1](https://arxiv.org/abs/2512.12117) (13 Dec 2025)
- Reranker gain over dense was small in the checked biomedical study (0.827 vs 0.822 composite), and the Augment Context Engine page markets semantic/graph retrieval and cost savings without reproducible retrieval metrics. — [Biomedical retrieval strategies, arXiv:2605.02520v1](https://arxiv.org/abs/2605.02520) (4 May 2026); [Augment Context Engine](https://www.augmentcode.com/context-engine) (accessed 16 Dec 2026)

### Inferences — illustrative ranking for the hard query (hypothesis, not measured)
Query tokens: audit, trail, writing, inside, checkout. Literal `bgrep` finds "audit trail"/"checkout" only in README/docs, not code; lexical expansion maps audit trail → ledger and checkout → repository, graph expansion follows CLI → ledger calls → tests.

1. `internal/ledger/ledger.go:439-444` — `rejectLedgerInsideRepo`: returns `ledger path ... is inside repository ...`; direct answer to path containment.
2. `internal/ledger/ledger.go:396-433` — `rejectSymlinkAncestors`: blocks symlink ancestors that would escape containment; complements direct check.
3. `internal/ledger/ledger.go:457-470` — `rejectOpenedFile`: rejects final symlink/non-regular file after opening; guards race/symlink edge cases.
4. `internal/cli/cli.go:191-202` — resolves repository before opening ledger and maps failure to user-facing `"ledger could not be opened"` with next action; shows caller wiring.
5. `internal/ledger/ledger_test.go:236-267` — regression tests for `inside repository`, final symlink, and ancestor symlink rejection; confirms intended behavior.

This ranking is obtained by combining normalized lexical matches (`ledger`, `repository`, `inside`, `symlink`), AST symbol/call graph expansion from `cli.go` to `ledger.Open`, and path/name priors; it is illustrative until the experiment measures it.

### Tradeoffs
| Layer | Recall for no-literal NL | Latency/cost | Main risk | Verdict |
|---|---|---|---|---|
| `bgrep`/`bfd` literal | Very low (exact tokens only) | Tiny, deterministic | Misses paraphrases and docs/code vocabulary gap | Keep as exact seed + span verifier |
| Go BM25 lexical | Medium; strong on identifiers/errors | Low, CPU, stdlib | Vocabulary mismatch ("audit trail" vs `ledger`) | Mandatory baseline |
| AST/symbol graph + PPR | High on cross-file/architectural queries | Build cost parser; query low | Generic hubs/noisy references; language coverage | Build for Go first; measure delta |
| Local dense embeddings | High on paraphrase/semantics | Local model + vector cache; CPU/GPU/RAM | Weak exact symbols; model/index cost | Optional if measured gain |
| Learned reranker | Refines top-K only | Highest query latency/compute | Small gain, domain mismatch, tuning cost | Opt-in after paired experiment |

### Gaps
- Ranked context is hand-constructed from repository inspections (ledger/cli/test paths), not output of an implemented benchmark; exact order would depend on weights and labels.
- Tradeoff table uses qualitative plus cited CoIR/reranker/design evidence; no measured latency or recall numbers for this proposed OwnScout pipeline yet.
- Augment's claimed benchmark savings and graph/semantic capabilities could not be independently validated from the vendor page; verify with a reproducible benchmark before making competitive performance claims.
