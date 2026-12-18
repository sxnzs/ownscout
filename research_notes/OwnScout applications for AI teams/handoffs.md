# OwnScout applications for AI teams: searcher-to-editor-to-reviewer handoffs

Research cutoff: 16 Dec 2026. Four verified primary external sources are used: two dated vendor engineering posts, one official documentation page (undated; verified 2026-12-16), and one dated public issue report. OwnScout behaviour is taken from the local `README.md` and `specs/packet-v1.md`. No peer-reviewed prevalence study or controlled coding-agent field experiment was found.

## What evidence of drift and conflicts exists, and what is speculation?

### Takeaway
Primary sources establish plausible mechanisms for handoff drift and conflicts—parallel agents acting on unshared assumptions, worktrees isolating files but not context or uncommitted work, and agent-driven merging importing stale work—plus one concrete contamination incident. They do **not** establish a base rate for stale citations or merge conflicts in professional coding-agent teams.

### Cited Findings
- Parallel agents can make conflicting implicit decisions when they cannot see each other's context; the post argues this makes multi-agent architectures fragile and that agents in 2025 were poor at resolving disagreements by conversation. This is a dated company engineering argument with illustrations, not a controlled measurement or a coding-team incident count. — [Cognition, "Don't Build Multi-Agents", 2025-06-12](https://cognition.ai/blog/dont-build-multi-agents)
- Anthropic's multi-agent research system reports that vague delegation caused duplicated work and gaps, and that durable artifacts or lightweight references reduce information loss across stages. It also states that most coding tasks have fewer truly parallelizable tasks than research and that agents were not yet good at coordinating and delegating in real time. This is a self-reported production research system, not evidence about coding worktrees or line-citation drift. — [Anthropic Engineering, "How we built our multi-agent research system", 2025-06-13](https://www.anthropic.com/engineering/multi-agent-research-system)
- Claude Code worktrees are documented as separate checkouts on separate branches that isolate file edits. By default a worktree branches from the remote default branch (`fresh`), excludes uncommitted and gitignored files unless configured via `.worktreeinclude`, and a subagent worktree takes instruction files from the main conversation rather than loading the worktree's own root `CLAUDE.md`/rules. This is an official statement of mechanism and limitations, not outcome data. — [Claude Code docs, "Run parallel sessions with worktrees", undated, verified 2026-12-16](https://code.claude.com/docs/en/worktrees.md)
- A user report documents a concrete worktree-migration contamination: while migrating a prototype worktree into `master` at step 6 of a plan, Claude ran a three-way `git merge-file` over every differing test file and script-resolved many conflicts instead of porting only step 6. The user interrupted before merged files were copied and reports it would have pulled back older values that earlier reviews had corrected. The issue was drafted from a transcript, is self-reported, and had not been reproduced. — [GitHub issue anthropics/claude-code#117954, created 2026-12-16](https://github.com/anthropics/claude-code/issues/117954)

### Inferences
- **Observed/confirmed by sources:** specific mechanisms exist (unshared decisions, worktree baseline/context gaps, merge-file contamination) and one concrete incident shows merge drift is possible.
- **Speculation, not evidence:** that stale line/range citations are frequent, that hash verification reduces merge conflicts or escaped defects by a given amount, or that 2025 conclusions about parallel-agent fragility still hold for 2026 tooling. Cognition's broad claim is dated opinion/field argument; Anthropic's post explicitly found value in parallel research agents. Neither measures coding handoff failure rates.
- Searcher→editor→reviewer workflows face two distinct problems: **decision/context drift** (the recipient acts on a stale mental model) and **source-anchor drift** (cited bytes move or change). OwnScout can deterministically observe only the latter.

### Gaps
- No verified public quantitative base rate for how often cited code moves or changes between agent handoffs.
- No controlled study in these sources isolating worktree isolation, rebase, or citation verification as causes of reduced conflicts or rework.
- Public issue reports are anecdotal and selected; they prove possibility and mechanism, not prevalence.

## What realistic OwnScout searcher-to-editor-to-reviewer application fits current OwnScout?

### Takeaway
Use OwnScout as a mandatory, read-only, fail-closed gate at **tree transitions**—when the editor accepts the searcher's packet and when the reviewer accepts the editor's packet—not as an orchestrator, merger, or correctness oracle. Isolation and Git integration handle concurrency and history; OwnScout proves that specific cited bytes are still at the cited location in the exact tree being consumed.

### Proposed application and concrete example
Synthesis from local OwnScout contract (`README.md`, `specs/packet-v1.md`), not a published finding:

1. **Searcher.** In the clean base checkout, run `ownscout-blood --repo . --ext go --query 'func VerifyPacket(' > /tmp/oc/seat.json` (keep packet outside the repo). The collector hashes observed lines, rechecks them, requires stable HEAD, and emits a complete packet only on success. Example: it cites `internal/evidence/evidence.go` at the line containing `func VerifyPacket(repoRoot string, packet contract.Packet) (Report, error)`.
2. **Editor entry.** In an isolated worktree, run `ownscout contract validate --packet seat.json` and then `ownscout evidence verify --repo <editor-worktree> --packet seat.json --relocate`. Consume only if both pass. If a new header above the function moved it, verification fails (exit 1); `--relocate` names the new location but never flips the verdict. The editor must not edit the old packet's hash. If the task still needs that span, run a **fresh targeted search** in the editor worktree and issue a new packet; if the worktree simply started from the wrong baseline, align/rebase the baseline and still re-collect because locations changed.
3. **Editor handoff.** Record the editor's own changed spans in a **new** packet (`packet_id`, `head_commit`, content hashes, provenance) rather than overwriting the searcher packet. The searcher packet remains provenance of the original finding.
4. **Reviewer entry.** Check out the exact PR/commit in a clean worktree and re-run `contract validate` and `evidence verify` against the editor's packet. Use `node bind` and `node verify` with an envelope that binds the dependent packet(s) (`packet_binding_sha256`), appending results to an external ledger. A failed verification blocks consumption/auto-merge; the ledger preserves the failed attempt. If the reviewer needs new scope, fresh-search and record a new packet, leaving the failed check in audit history.
5. **Boundary.** A pass means cited lines still match; it says nothing about semantic conflicts, search completeness, design correctness, or untested behavior. Tests, human/agent review, and Git integration remain separate gates.

### Alternatives
- **Fresh search at every handoff:** robust to all changes and simple, but loses the drift signal and provenance and pays search cost each time. Prefer when scope is broad or content has already changed.
- **Rebase/merge only:** resolves ancestry and enables tests on integrated code, but line numbers move and semantic conflicts remain; rebase does not prove the old citation is current. Always re-collect or verify after integration.
- **Worktree isolation + path partitioning:** prevents concurrent write collisions and is useful for parallel editors, but does not guarantee a shared baseline or shared decisions; combine with packet verification at handoff.
- **Prompt/summary-only handoff:** cheap and flexible, but deterministic protection is absent; evidence and issue reports show assumptions and reviewed work can be lost.
- **Re-run OwnScout only in the reviewer, not at editor entry:** catches final drift but wastes editor effort on stale citations and hides where drift occurred.

### Gaps
- Current OwnScout does not verify decision consistency, search completeness, or semantic correctness; those need review/tests or other tools.
- No implementation or evaluation exists for wiring packet bindings into a multi-agent harness; the workflow above is a design proposal.

## Where does packet verification fit versus rebase, isolation and fresh search, and what pilot would measure it?

### Takeaway
Verification fits at the **handoff boundary**: isolation prevents simultaneous collisions, rebase/merge integrates history, fresh search recovers when evidence is stale, and packet verification decides whether previously collected evidence may be consumed in the recipient's actual tree. Pilot it as a paired intervention because public sources give no effect size.

### Cited Findings
- Worktrees isolate file edits, but the default fresh base and untracked/uncommitted exclusions mean an editor's tree can differ from the searcher's tree even without conflicting edits; instruction/context loading can also come from the parent conversation. — [Claude Code docs, "Run parallel sessions with worktrees", undated, verified 2026-12-16](https://code.claude.com/docs/en/worktrees.md)
- Durable artifacts and lightweight references are recommended by Anthropic to avoid information loss between stages; a packet plus its binding digest fits that pattern, but the post does not evaluate OwnScout or line-level verification. — [Anthropic Engineering, "How we built our multi-agent research system", 2025-06-13](https://www.anthropic.com/engineering/multi-agent-research-system)
- The issue report shows that merging worktree/prototype differences can import stale reviewed-away code; a citation check can expose current-vs-cited span drift at the reviewer boundary, while tests/review must catch semantic regressions. — [GitHub issue anthropics/claude-code#117954, created 2026-12-16](https://github.com/anthropics/claude-code/issues/117954)
- Cognition's point that actions carry implicit decisions implies verification of bytes cannot verify intent or conflicting assumptions; those require shared context or human review. — [Cognition, "Don't Build Multi-Agents", 2025-06-12](https://cognition.ai/blog/dont-build-multi-agents)

### Proposed measurable pilot (hypothesis to test, not a finding)
- **Design:** 40 searcher→editor→reviewer tasks drawn from real team work, covering at least four scenarios: (a) benign insertion above cited code, (b) refactor changing cited content, (c) migration from a stale prototype/worktree, and (d) uncommitted parent changes. Randomise within matched task pairs: baseline (worktree + normal handoff summary + tests/Git) versus treatment (baseline plus OwnScout validate/verify at editor entry and reviewer entry, packet bindings in `node verify`, external ledger).
- **Primary metric:** escaped stale citations—claims reaching reviewer/merge whose cited span no longer matches at the consuming commit with no replacement packet. OwnScout classifies failures as moved, changed/absent, or budget-stopped. Target: zero escaped stale citations in treatment, compared with baseline count.
- **Secondary metrics:** reviewer minutes spent locating/reconciling citations; number of fresh searches per task; merge-conflict count; escaped defects/regressions (tests or review finding stale-branch contamination such as #117954); task cycle time; verification overhead in seconds per handoff; avoidable fresh searches after benign relocations.
- **Instrumentation and decision rule:** keep packets/ledger outside the repo; log every verify attempt in the ledger; have reviewers judge defects without knowing treatment assignment where practical. Pre-register, for example, success as at least a 50% relative reduction in escaped stale citations with no more than 10% increase in task time and no material rise in avoidable fresh searches. If baseline stale-citation prevalence is under 10%, or verification overhead exceeds measured rework savings, prefer cheaper baseline alignment/rebase and reserve OwnScout for cross-worktree and long-lived handoffs. Report raw counts with confidence intervals, not only averages.

### Inferences
- If stale-citation prevalence is high, a fail-closed gate at both handoffs should cut reviewer rework and prevent silent merging of stale evidence; if prevalence is low, the gate's cost may not pay off outside risky prototype/long-lived handoffs.
- Rebase and isolation are upstream hygiene; they reduce the chance of stale trees but do not let a reviewer know whether the specific cited bytes survived. Fresh search is the correct recovery action after a failed check, not a replacement for checking.

### Gaps
- Pilot thresholds, scenario mix, and sample size are proposed and unvalidated.
- No public benchmark measures the false-block/avoidable-rework cost of line-level evidence verification in AI coding teams, or OwnScout's effect on merge conflicts and escaped defects.
