# OwnScout for code review, PR comments, stale findings and CI

Scope: applying OwnScout to GitHub/GitLab review anchoring, baselines and developer pain, through 16 Dec 2026. Repo baseline: OwnScout verifies only that cited line spans still hash byte-identically in the working tree; `--relocate` reports moves but still fails, and a pass does not prove correctness ([README](https://github.com/sxnzs/ownscout)).

## Where does line-level evidence improve existing review tools, if at all?

### Takeaway
Native review tools already anchor comments to diff positions and commits, and track "outdated" text, but they do not verify that a cited evidence span still matches the cited bytes. OwnScout can usefully guard machine-generated line citations and detect stale bot findings, but it should not replace semantic review or claim defect correctness.

### Cited Findings
- GitHub review comments carry `path`, `commit_id`, `line`/`side`, optional `start_line`/`start_side`, plus retained `original_*` fields and `position`; the API says `position` is closing down and warns that not using the latest commit SHA "may render your comment outdated if a subsequent commit modifies the line" ([GitHub REST API docs, version 2026-03-10](https://docs.github.com/en/rest/pulls/comments)).
- GitHub exposes resolved/unresolved/outdated conversations in the Files changed conversation menu, and users can resolve conversations manually ([GitHub Docs, accessed 2026-12-16](https://docs.github.com/en/pull-requests/collaborating-with-pull-requests/reviewing-changes-in-pull-requests/commenting-on-a-pull-request)).
- GitLab merge-request diff notes carry a `position` object with `base_sha`, `start_sha`, `head_sha`, old/new paths and lines, and `line_range`/`line_code`; creating one requires reading latest MR versions and supplying matching SHAs ([GitLab Discussions API, accessed 2026-12-16](https://docs.gitlab.com/api/discussions/)). A 2021-03-17 GitLab issue reported that `createDiffNote` forces clients to compute both old/new line positions for unchanged lines, including tracking line shifts ([GitLab issue #325161, opened 2021-03-17, closed 2025-06-16](https://gitlab.com/gitlab-org/gitlab/-/issues/325161)).
- GitHub code scanning shows PR alerts as annotations on lines in the diff; fixing the issue closes the alert and removes the annotation, while dismissing requires a reason and optional comment ([GitHub triage docs, accessed 2026-12-16](https://docs.github.com/en/code-security/how-tos/manage-security-alerts/manage-code-scanning-alerts/triage-alerts-in-pull-requests)). Multiple scan configurations can report the same alert, and GitHub documents removing stale configurations/alerts from a branch ([GitHub code scanning alerts docs, accessed 2026-12-16](https://docs.github.com/en/code-security/concepts/code-scanning/code-scanning-alerts)).
- A 2026-11-06 codeql-action issue reports a stale PR comparison check remaining neutral with pending/obsolete categories after successful uploads, and recommends independently validating generated SARIF results rather than trusting the UI comparison ([github/codeql-action issue #4308, opened 2026-11-06](https://github.com/github/codeql-action/issues/4308)).

### Inferences
- Existing anchors answer "where was this comment attached in the diff at that commit?"; OwnScout adds "does the cited span still equal the recorded bytes at the checked-out head?" That is complementary, not a replacement for GitHub's outdated-position or GitLab's line-code machinery.
- Highest-value niche: bot/LLM review comments that quote or cite specific lines, where a verified span can be rechecked on each push and a moved span can be reported. Low value: prose-only comments, file-level comments, and judgments about whether code is correct.
- Platform stale-state bugs (e.g., GitHub comparison check/SARIF lag) mean CI should treat platform summaries as signals, not sole evidence of freshness.

### Gaps
- No primary quantitative study was found measuring developer time lost to stale review comments or the false-positive rate of stale-finding detectors. The 2026 codeql-action issue is a single observed case, not a prevalence estimate.
- GitLab's public docs/issue do not establish whether GitLab automatically reanchors or expires bot diff notes by content hash; the issue covers client-side position computation, not content verification.

## Propose one small implementable pilot and acceptance metrics, including false positives

### Takeaway
Pilot a non-blocking GitHub Action that re-verifies only line-cited bot review comments against each new PR head and replies with a single evidence-status note; do not auto-resolve threads or fail CI. Measure precision, coverage, overhead and reviewer trust, with explicit human adjudication of false positives.

### Cited Findings
- GitHub allows reading/creating replies on PR review comments with `commit_id`, `path`, `line`/`side` and `in_reply_to`, and its docs show review conversations can be marked resolved/outdated ([GitHub REST API docs, version 2026-03-10](https://docs.github.com/en/rest/pulls/comments)).
- GitHub documents that PR code-scanning alerts are shown only when all alert lines are in the PR diff, and annotations are removed when fixed; this suggests piloting on PR-head diffs aligns with current platform behavior ([GitHub triage docs, accessed 2026-12-16](https://docs.github.com/en/code-security/how-tos/manage-security-alerts/manage-code-scanning-alerts/triage-alerts-in-pull-requests)).
- OwnScout's strict contract hashes cited line spans and `--relocate` reports moved content without changing a failing verdict; a pass proves only content currency, not correctness ([README](https://github.com/sxnzs/ownscout)).

### Inferences
- Concrete pilot: in one repo, trigger on `pull_request` `synchronize`; fetch review comments authored by one analysis bot that include `commit_id`, `path`, `line`; create a packet for each cited span from the comment's `original_commit_id`/`path`/`original_line` (or the stored diff mapping); run `ownscout evidence verify --relocate` against the new PR head checkout; post at most one reply per comment when verification fails ("cited evidence moved/absent at <head>"), and post nothing when it passes. Never resolve, edit, or mark findings dismissed automatically.
- Acceptance metrics over 20-50 bot comments or 2 weeks: (1) coverage: >=80% of line-cited bot comments yield a valid packet; (2) precision of "stale" replies: >=90% human-confirmed, i.e. false-positive rate <=10%; (3) recall on human-confirmed stale comments: >=80%; (4) noise: <=1 reply per comment per head and zero duplicate replies; (5) latency: median <=30s added per PR, no CI merge blocking. False positive definition: pilot flags a comment stale but a reviewer judges the finding still applies at that head (e.g., because the cited span is evidence only, or an unrelated line shift changed hashing) or the packet captured the wrong span. Also count false negatives: unchanged cited bytes while surrounding code makes the finding obsolete (OwnScout would pass and miss it).

### Gaps
- No benchmark of review-comment staleness rate or acceptable bot-reply noise threshold was found; the 10% false-positive and 20-50 comment sample targets are proposed pilot thresholds, not measured findings.
- Need to confirm in a live test whether GitHub returns `original_line`/`line` reliably for comments on outdated commits and whether reply-only workflow permissions suffice; docs describe fields but not bot-scoped rate limits or stale-comment edge cases.
