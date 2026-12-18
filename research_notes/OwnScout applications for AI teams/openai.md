# OpenAI internal software-engineering workflows and OwnScout applications

## Where do engineers check evidence and hand off work?

### Takeaway
OpenAI's observed practice checks evidence at task completion and pull-request review: Codex attaches file/line citations and terminal/test logs, while humans and agents review diffs, CI, linters, and PR feedback. Handoffs move through durable Codex threads/turns, PRs, and repository-local docs/plans rather than chat or copied context.

### Cited Findings
- Codex cloud tasks "provide verifiable evidence of its actions through citations of terminal logs and test outputs"; users review results, request revisions, open a GitHub PR, or integrate locally; OpenAI still says users must "manually review and validate all agent-generated code before integration" — [Introducing Codex, May 16, 2025](https://openai.com/index/introducing-codex/). This is a product launch post mixing observed internal usage ("technical teams at OpenAI have started using Codex as part of their daily toolkit") with product guidance.
- Codex's published system message requires citations in the final response using file-path citations (`【F:<file_path>†L<line_start>(-L<line_end>)?】`) and terminal-output citations, and requires running AGENTS.md programmatic checks after code changes — [Introducing Codex, May 16, 2025](https://openai.com/index/introducing-codex/). This is prescribed product behavior, not an outcome measure.
- In the agent-first internal product experiment, engineers hand work off by prompting Codex to run, open PRs, review its own changes locally, request specific agent reviews, respond to feedback, and iterate until agent reviewers are satisfied; "humans may review pull requests, but aren't required to," with review pushed agent-to-agent — [Harness engineering, February 11, 2026](https://openai.com/index/harness-engineering/). Observed internal team practice (one product; 0 manually written lines; ~1M LOC; ~1,500 merged PRs; 3 engineers growing to 7; ~3.5 PRs/engineer/day).
- That team made repository knowledge the system of record: short `AGENTS.md` (~100 lines) as a map, structured `docs/`, checked-in execution plans with progress/decision logs, and mechanical checks (linters, CI, doc-gardening agent) for freshness and cross-links — [Harness engineering, February 11, 2026](https://openai.com/index/harness-engineering/). They also note the end-to-end autonomy "depends heavily on the specific structure and tooling of this repository and should not be assumed to generalize."
- The Codex App Server exposes durable threads (created/resumed/forked/archived), turns, and typed items with `item/started`, delta, and `item/completed` events; threads persist event history so clients can reconnect, and tool execution can pause a turn for client approval — [Unlocking the Codex harness, February 4, 2026](https://openai.com/index/unlocking-the-codex-harness/). This is observed product architecture for handoff/state, not a study of internal engineering outcomes.
- "How OpenAI uses Codex" says Codex is used daily across internal teams (Security, Product Engineering, Frontend, API, Infrastructure, Performance Engineering) for code understanding, migrations, performance, tests, and incident response; it is based on engineer interviews and internal usage data — [How OpenAI uses Codex, January 14, 2026](https://openai.com/business/guides-and-resources/how-openai-uses-codex/).
- That guide's "Best practices" are explicitly advice: start large changes with an Ask-mode plan, scope tasks to roughly an hour or a few hundred lines, iteratively fix the environment, write prompts like GitHub issues, use the task queue as a backlog, keep persistent context in `AGENTS.md`, and use Best-of-N — [How OpenAI uses Codex, January 14, 2026](https://openai.com/business/guides-and-resources/how-openai-uses-codex/). Do not treat these recommendations as measured effects.

### Inferences
- The natural evidence-check points in OpenAI's observed workflow are (a) inside the agent loop via tests, linters, CI, and local app/observability feedback, and (b) at the PR/diff boundary via citations, review comments, and required checks. OwnScout targets a narrower seam: verifying that file/line citations remain byte-current across an agent-to-agent or agent-to-PR handoff.
- OpenAI's own answer to stale or illegible context is repository-local docs, mechanical freshness checks, and executable plans; citation validation is complementary to those checks, not a replacement for tests or review.

### Gaps
- No primary source found quantifying citation staleness, moved line ranges, or handoff verification failure rates at OpenAI.
- No primary source found describing use of hash-based citation verification or an OwnScout-like ledger in OpenAI's internal workflow.

## What narrow OwnScout experiment fits, with metric and counterargument?

### Takeaway
A fitting experiment is a non-blocking audit of OwnScout-verified code-evidence packets at one agent-to-agent or agent-to-PR handoff: validate the packet contract, re-hash cited spans in the consumer checkout, and log results to an external ledger, without repeating the search.

### Cited Findings
- OwnScout already defines the handoff primitive: a packet records files touched, line ranges, and expected hashes; `evidence verify` re-hashes cited content in the working tree; `--relocate` reports where moved content now lives without changing a failing verdict; `node verify` appends results to an explicit append-only ledger outside the repository — [OwnScout README](README.md). Product surface, not an outcome study.
- OpenAI's harness experiment treats stale documentation as a first-class failure and enforces freshness mechanically with linters and CI, which supports testing whether citation freshness can be enforced at a handoff boundary — [Harness engineering, February 11, 2026](https://openai.com/index/harness-engineering/).
- The same team reports moving to "minimal blocking merge gates" and cheap follow-up corrections as agent throughput exceeded human attention, which argues for auditing OwnScout failures before making the check blocking — [Harness engineering, February 11, 2026](https://openai.com/index/harness-engineering/).
- OpenAI's evidence-checking surfaces (citations of file paths/line ranges and terminal output) align with OwnScout's packet model, but OpenAI also requires tests and manual validation, while OwnScout explicitly says a passing check only means cited lines still match, not that the function is correct — [Introducing Codex, May 16, 2025](https://openai.com/index/introducing-codex/); [OwnScout README](README.md).

### Inferences
- Proposed experiment (narrow scope): instrument one repository's agent handoffs for 2-4 weeks; producer emits an OwnScout packet for citations it would hand off; consumer runs `contract validate` and `evidence verify --relocate` before acting. Do not recollect the search.
- Primary metric: share of handoff packets that fail evidence verification at consumption time because at least one cited span moved or changed since packet creation; report relocation outcomes (moved, absent, budget-stopped) and contract-invalid packets separately. Secondary metric: time from failed verification to corrected citation, versus a control where the consumer repeats the search.
- Counterargument: this measures citation freshness, not decision quality or agent reliability. OpenAI's strong existing checks (tests, linters, CI, PR review) may already prevent bad outcomes, and concurrent edits can stale any line-range citation; if nearly all packets pass, the check adds little, while if agents simply re-search on failure, OwnScout's supposed saved-search benefit disappears. A non-blocking rollout is warranted because the harness team found blocking gates costly at agent throughput.

### Gaps
- No primary source reports the base rate of stale citations or measured impact of citation-verification tools at OpenAI; the proposed metric and counterargument are inferred, not benchmarked.
- No source found on whether OwnScout-style hash verification fits OpenAI's App Server/thread event model beyond the general PR and citation boundaries documented above.
