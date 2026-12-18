# Microsoft Research and GitHub coding-agent evidence

## What evidence gets lost in issue-to-PR flows?

### Takeaway
Published sources describe broad context carrying and productivity, but do not quantify loss of specific citations between issues, agents, branches, and pull requests. That is a gap, not evidence that loss is absent.

### Cited Findings
- GitHub says cloud sessions preserve conversation/context across clients and attach files, issues, or PRs; MCP servers and connectors extend retrieval — [GitHub Docs](https://docs.github.com/en/copilot/concepts/agents/coding-agent/about-coding-agent), checked 16 Dec 2026.
- GitHub's older Actions-based agent sessions retain chat data for 28 days and only access the working repository's issue/PR context by default; cloud sandboxes retain chat data for the account's life — [GitHub Docs](https://docs.github.com/en/copilot/concepts/agents/coding-agent/about-coding-agent), updated for the current "Copilot in the cloud" experience.
- GitHub reports >2,000 survey responses and a controlled JavaScript task experiment (95 professional developers): Copilot users finished 55% faster (1h11m vs 2h41m), with 78% vs 70% task completion — [GitHub Research](https://github.blog/news-insights/research/research-quantifying-github-copilots-impact-on-developer-productivity-and-happiness/), 7 Sep 2022, updated 21 May 2024; experiment conducted with Microsoft's Office of the Chief Economist. Caveat: measures a narrow greenfield task, not issue-to-PR evidence retention or agent handoffs.
- GitHub recommends eval-driven skill development: define success criteria, use real examples, require repeated runs because output varies, and check that agents did not weaken graders or copy test inputs into skills — [GitHub Blog](https://github.blog/ai-and-ml/github-copilot/how-to-use-evals-to-make-github-copilot-more-effective/), 16 Dec 2026. Caveat: product guidance, not an independent field study.

### Inferences
- OwnScout's README addresses a specific seam these materials leave implicit: stale file/line citations after branches move. Its re-hash and `--relocate` behavior fits a handoff check rather than a productivity metric.

### Gaps
- Neither Microsoft Research publication pages fetched nor a primary internal-engineering study of coding-agent artifact handoffs was found; two guessed Microsoft Research URLs returned 404. No source measured citation drift, reproducer loss, or stale evidence rates in issue-to-PR flows.

## What existing services cover it?

### Takeaway
Existing coverage centers on shared session context, repository retrieval, review, and evals. None of the reviewed material specifies independent re-hashing of cited working-tree spans or a tamper-evident verification ledger.

### Cited Findings
- GitHub provides session context, Copilot Spaces, custom instructions, MCP, connectors, code review, and session logs — [GitHub Docs](https://docs.github.com/en/copilot/concepts/agents/coding-agent/about-coding-agent).
- GitHub says session logs "do not replace your own review and testing" — [GitHub Docs](https://docs.github.com/en/copilot/concepts/agents/coding-agent/about-coding-agent).
- GitHub Copilot Evals tests skills against stimuli and graders, including repeated runs and model comparisons — [GitHub Blog](https://github.blog/ai-and-ml/github-copilot/how-to-use-evals-to-make-github-copilot-more-effective/), 16 Dec 2026.

### Inferences
- OwnScout is complementary to retrieval/session services: it can verify a narrow evidence packet at consumption time without supplying memory, search, or grading.

### Gaps
- This review did not establish exhaustive coverage; other verification and provenance services may exist.

## What measurable experiment should we run?

### Takeaway
Test whether OwnScout verification reduces downstream wrong-file or stale-span consumption without increasing handoff time.

### Cited Findings
- GitHub's eval guidance supports measuring repeated runs, correctness criteria, and failure modes — [GitHub Blog](https://github.blog/ai-and-ml/github-copilot/how-to-use-evals-to-make-github-copilot-more-effective/), 16 Dec 2026.

### Inferences
- Proposed experiment: 40 paired issue-to-PR handoffs in a real repo, randomizing agent teams to plain issue/PR text versus OwnScout packet plus verification command. Before consumer work, inject a header above cited lines in half the handoffs. Measure stale-citation detection rate (primary), false accept rate, handoff completion time, and reviewer corrections. Pre-register thresholds and report per-repo results. This is a proposal, not an established result.

### Gaps
- No sample-size or effect-size estimate is available from reviewed sources.
