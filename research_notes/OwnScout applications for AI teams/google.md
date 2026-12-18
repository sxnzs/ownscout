# Google and DeepMind software engineering with agents: evidence and OwnScout application

Research cutoff: 16 Dec 2026. Primary source URLs and publication dates verified by direct fetch on 16 Dec 2026:

- Google Research blog, “AI in software engineering at Google: Progress and the path ahead” — **6 Jun 2024** — https://research.google/blog/ai-in-software-engineering-at-google-progress-and-the-path-ahead/
- Ziftci et al., “Migrating Code At Scale With LLMs At Google,” arXiv:2504.09691v1 (accepted at FSE 2025) — **13 Apr 2025** — https://arxiv.org/abs/2504.09691 (full text: https://arxiv.org/html/2504.09691)
- Google DeepMind blog, “Introducing CodeMender: an AI agent for code security” — **6 Oct 2025** — https://deepmind.google/discover/blog/introducing-codemender-an-ai-agent-for-code-security/

## What do published deployments in Google software development actually measure?

### Takeaway
Published Google/Google DeepMind reports primarily measure **adoption and workflow throughput** — accepted or generated edits, upstreamed patches, reviewer uptake and self-reported time saved — while quality is controlled by **process gates** (AST/build/tests, program analysis and human review). I found no public Google/DeepMind measurement of line-citation staleness or of a line-evidence verifier's false-pass rate.

### Cited Findings
- Google's internal coding tools reported a **37% acceptance rate**, with AI-assisted completion of **50% of code characters** (accepted AI characters divided by manually typed plus accepted AI characters; copy-pastes excluded from the denominator). More than **8% of code-review comments** were addressed with AI assistance, and smart paste accounted for **~2% of code in the IDE** — [Google Research, 6 Jun 2024](https://research.google/blog/ai-in-software-engineering-at-google-progress-and-the-path-ahead/).
- Google says it monitors productivity and satisfaction through extensive logs and online A/B experiments; acceptance-rate targets balance review cost against value. It explicitly warns that **offline metrics are only rough proxies of user value** and that the **code author increasingly becomes a reviewer** — [Google Research, 6 Jun 2024](https://research.google/blog/ai-in-software-engineering-at-google-progress-and-the-path-ahead/).
- The migration case study covered **39 distinct migrations by 3 developers over 12 months**: **595 code changes**, **93,574 edits**, and **306 reviewers** across 149 teams. **74.45% of code changes** had LLM involvement (35.97% LLM-only plus 38.48% LLM-then-human), and **69.46% of edits** were by the LLM. Developers **estimated a 50% reduction in total migration time** compared with earlier manual migrations; the authors state they had **no concrete wall-clock measurements** — [Ziftci et al., 13 Apr 2025](https://arxiv.org/abs/2504.09691).
- The migration pipeline validates LLM changes in order: successful completion, non-whitespace change, AST parse plus non-identical AST, LLM judge (“was the change necessary?”), build, then regression tests. A failure discards the LLM change and marks it for manual migration. All remaining changes receive developer visual review and **code-owner acceptance through Critique** — [Ziftci et al., 13 Apr 2025](https://arxiv.org/abs/2504.09691).
- Location discovery uses **Kythe references up to five hops**, accepting an imprecise, conservative superset; prompts pass the whole file plus suggested line numbers, and the model may edit **anywhere in the file**. Diffs are applied by fuzzy edit distance. Pre-existing test failures can block promotion of otherwise valid automated changes — [Ziftci et al., 13 Apr 2025](https://arxiv.org/abs/2504.09691).
- CodeMender reports **72 security fixes upstreamed** to open-source projects in six months, including projects as large as **4.5 million lines of code**. It validates patches with static and dynamic analysis, differential testing, fuzzing, SMT solvers and an LLM critique tool, and **all CodeMender patches are reviewed by human researchers before upstream submission** — [Google DeepMind, 6 Oct 2025](https://deepmind.google/discover/blog/introducing-codemender-an-ai-agent-for-code-security/).

### Inferences
- “Quality” evidence in these reports is mostly **gate survival and downstream acceptance** (passes validation, is reviewed, is submitted or upstreamed), not controlled measurement of semantic correctness or defect rates.
- The 50% migration-time saving is a **developer estimate**, not measured effort; generated-edit share is an output/interaction metric, not evidence of delivered value.
- The migration workflow handles imprecise locations with **semantic reference indexing, full-file edits and fuzzy diffs**, not stable line numbers. Routine edits can therefore move cited lines even when the migration is correct.

### Gaps
- No published Google/DeepMind metric for how often line/range citations go stale between an agent's search and another agent's use.
- No public randomized trial isolating a line-evidence verifier such as OwnScout in agent handoffs.
- The migration study covers one company, three developers and self-estimated time savings; no independent correctness-rate comparison is published.
- Patch counts and acceptance do not establish general correctness or safety.

## Could a line-evidence check help? Give a falsifiable pilot and objections.

### Takeaway
Yes, plausibly, but only as a **narrow, fail-closed freshness gate**: it can show that bytes cited at handoff are still at the cited location, not that the evidence is relevant, complete or correct. Its value should be tested as an A/B intervention against **stale-evidence consumption and its costs**, not against general code quality.

### Cited Findings
- OwnScout's own contract limits the claim: a passing check means cited lines still match, **not that the function is correct**; `--relocate` reports where moved content went but **never changes the failure verdict** — [OwnScout README](../../README.md).
- Google's migration workflow already validates AST, build and regression tests, then uses human review and code-owner acceptance. A byte-freshness check would be an **additional precondition check**, not a replacement for those semantic validations — [Ziftci et al., 13 Apr 2025](https://arxiv.org/abs/2504.09691).
- Google notes that authors increasingly become reviewers and review cost must be balanced against added value, which makes the **friction and false-alarm rate** of any new gate central — [Google Research, 6 Jun 2024](https://research.google/blog/ai-in-software-engineering-at-google-progress-and-the-path-ahead/).
- CodeMender relies on program analysis, testing and human review for security patches, illustrating that strong agent workflows need more than location integrity — [Google DeepMind, 6 Oct 2025](https://deepmind.google/discover/blog/introducing-codemender-an-ai-agent-for-code-security/).

### Inferences
**Proposed falsifiable pilot (design, not a finding):**
- **Setting and sample:** Recruit 60-100 real agent handoffs (for example, locator → patcher and patcher → reviewer) in a large mutable repository, or replay equivalent tasks with controlled mutations. Pre-register the sample size, outcomes and analysis before collecting data.
- **Intervention:** At handoff, record a packet citing files and line spans. Between production and consumption, allow natural edits and (for a labeled subset) inject realistic drift: header/source line insertions and deletions above the anchor, rebase or formatting changes, file moves, and revert of cited content. Randomize handoffs to **OwnScout-gated** (contract plus evidence verification; fail closed) versus **ungated** consumption. The consumer must use the supplied packet; do not let it silently re-search before the gate decides.
- **Primary outcome:** **Stale-citation consumption rate** — the share of handoffs where the consumer acts on a citation whose cited content moved, disappeared or changed. Establish ground truth from the injected mutations plus blinded semantic audit of natural edits.
- **Secondary outcomes:** true detection rate on induced drift; false-reject rate on content-preserving edits; wrong-file/wrong-span edits; consumer rework; end-to-end task completion and correctness; median latency and extra tool calls; and **gaming rate** (evidence refreshed or re-collected after failure to make the check pass).
- **Falsification threshold (illustrative, to be fixed in advance):** Keep the gate only if it lowers stale-citation consumption by at least 50% relative (or 20 percentage points) with at most 5% false rejects, detects at least 90% of injected line-move/insertion cases, and does not increase median end-to-end latency by more than 10%. Otherwise reject or narrow it. Compare against a no-gate control and a symbol/AST-anchor baseline.
- **Mechanism checks:** Measure the base rate of stale citations in the ungated arm; a low base rate can make even a cheap gate uneconomic. Log whether a failed check causes re-search and re-binding or merely repeated packet regeneration; only the former preserves the warning signal.

**Where it could help:** asynchronous multi-agent handoffs where search and use happen in different checkouts, branches move or files change in between, and the consumer has no reason to re-run the search. **Where it likely adds little:** a single agent acting on its immediate context, or pipelines where CI/tests already re-run and provide stronger semantic evidence.

### Gaps
- No public measurement of the real-world base rate of stale line citations in agent workflows.
- No production-repo evidence for OwnScout's effect on downstream errors, rework or developer trust.
- The proposed thresholds and outcomes are pilot design choices, not empirical findings from Google or DeepMind.

### Objections to address
1. **Validity and false confidence:** hash/location checks do not establish semantic relevance or correctness, absence of missed references, test adequacy or migration completeness. A “pass” may be read as “verified correct,” which Google's own gate stack and OwnScout's README warn against.
2. **False rejects and drift:** formatting, generated files, rebases and non-local edits break line anchors cheaply. Google's migration work reports that suggested lines are only suggestive and models may change elsewhere in the file; a line-based gate may reject legitimate handoffs. Symbol/AST anchoring may be more stable but more expensive.
3. **Gaming and Goodharting:** if a producer or consumer can regenerate the packet or re-run search until the check passes, the gate becomes a compliance ritual. Enforcement needs an append-only ledger outside the repo, separation of producer and consumer, and a rule that failed evidence requires explicit re-validation rather than silent hash refresh.
4. **Cost and low prevalence:** packet construction, extra handoffs and ledger operations add friction; if stale citations are rare or tests catch most semantic breakage, savings may not cover cost. Measure total cost, not just detection.
5. **Security-workflow mismatch:** CodeMender-style safety claims require execution, program analysis, testing and human review. Treating a passing line-freshness packet as security assurance would be unjustified.
6. **Scope limits:** line evidence cannot verify “no other call sites,” test coverage, or migration completeness; those need reference analysis, tests or rollout monitoring. A pilot should not attribute such outcomes to OwnScout alone.
