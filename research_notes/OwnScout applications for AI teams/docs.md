# OwnScout applications for AI teams — documentation drift research notes

## Which developer workflows could reuse the existing verifier?

### Takeaway
OwnScout can be reused as a fail-closed freshness gate for exact source-span citations in docs-as-code CI and agent handoffs; it cannot verify doc semantics or code-example execution. Current prose/code synchronization tools cover executable examples, leaving byte-level citation freshness largely unaddressed.

### Cited Findings
- OwnScout packets carry file paths, line ranges and expected content hashes; `evidence verify` re-reads the working tree and re-hashes with SHA-256, failing closed on mismatch. `--relocate` searches for the same line-count window and reports moved content, but "never changes the verdict": a moved span still fails, because content no longer at the cited location is not current evidence. It distinguishes content moved, absent, file shrunk and budget-stopped outcomes — [OwnScout README](../README.md) (local source).
- The documented safe workflow validates the contract then verifies evidence before consuming a packet; it is read-only on the repository, and the only write is an append-only hash-chained ledger outside the repo. Packets use a strict shared decoder (unknown fields/duplicate keys rejected), and `ownscout-blood` collects literal search matches into a packet with hashes while checking HEAD stayed stable — [OwnScout README](../README.md).
- Outdated documentation is pervasive and difficult to notice: across >3,000 GitHub projects, 28.9% (265/918 analysed) of top-1000 projects and 5.4% (101/1879) of Google projects currently contained an outdated code-element reference, with references averaging 4.7 and 4.2 years outdated respectively; over history, 82.3% (658/800) of top-1000 projects and 29.7% (567/1907) of Google projects were outdated at least once. Their DOCER approach regex-extracts code-element mentions from README/wiki, compares source instances at documentation-update time versus now, and flags references whose instances fell from positive to zero — [Detecting outdated code element references in software repository documentation, Empirical Software Engineering (published 21 Nov 2023)](https://link.springer.com/article/10.1007/s10664-023-10397-6).
- DOCER's reported false positives include references to a removed CMake flag still relevant to users with multiple Python versions and functionality that remains in program logic after a code token disappears; changelog references to deprecated elements and conflicting docs/code are also flagged. The paper notes it cannot detect stale documentation when code elements still exist (e.g., outdated relationships between repository and documentation) — [same EMSE paper](https://link.springer.com/article/10.1007/s10664-023-10397-6).

### Inferences
- **Docs-as-code CI gate:** For documentation that cites exact source spans (audit appendices, generated API guides, code-review evidence, architecture notes), run the existing `contract validate && evidence verify` pipeline as a docs-lint job; a source edit invalidates the citation, and the relocation diagnostic tells the author where the cited content moved. Requires a small bridge that turns doc citations into packet-v1; OwnScout does not parse Markdown or discover citations.
- **Agent handoff / review workflow:** One agent emits a source-citation packet; a reviewer or another agent validates and verifies it without trusting the producer's claim or repeating the search. The existing ledger records every `node verify` run as audit history. This reuses the whole CLI unchanged.
- **Scope boundary:** OwnScout verifies byte-identical cited spans, not that a README code block matches source, that a shell snippet runs, or that prose accurately describes behavior. A documentation code-example checker must remain a separate layer; at most both can be combined in one docs CI.

### Gaps
- No source found showing OwnScout is already integrated with a docs generator or evaluated on open-source documentation; no measured false-alarm rate for exact-byte source citations in docs.
- The EMSE paper's approach is historical symbol-presence detection, not line-citation hashing; no direct comparison data between the two approaches was found.

## How to test with actual OSS docs, what are current substitutes and false alarms?

### Takeaway
The main substitutes are language-native executable-example systems (Rust doctests, Go examples, Python doctest); they test code inside docs, not whether cited source lines remain current. They have documented false negatives (ignored, non-executed or hidden snippets) and false positives (fragile exact output), while OwnScout has expected fail-closed false alarms on line shifts and formatting differences.

### Cited Findings
- **Rustdoc** extracts fenced or indented code blocks from documentation and compiles/runs them as tests. Blocks marked `ignore` are skipped ("almost never what you want"), leading `#` lines are compiled but hidden from rendered docs, `no_run` compiles without running, and `compile_fail` expects compilation failure; rustdoc notes code failing with the current release "may work in a future release." Doctests are expensive: the docs report Rust core library wall time 102s, compile time 775.204s, runtime 15.487s in an example measurement — [The rustdoc book: Documentation tests](https://doc.rust-lang.org/rustdoc/write-documentation/documentation-tests.html) (opened 16 Dec 2026).
- **Go examples** are functions in `_test.go` files compiled and run as part of `go test`; the framework captures stdout and compares it against an `Output:` comment. Removing the output comment means the example is compiled but not executed; examples live in test files rather than arbitrary README code blocks — [Testable Examples in Go, Go Blog (7 May 2015)](https://go.dev/blog/examples) (opened 16 Dec 2026).
- **Python doctest** searches docstrings and text files for interactive `>>>` sessions and executes them, requiring exact output match by default. It provides `SKIP`, `ELLIPSIS`, `NORMALIZE_WHITESPACE`, `IGNORE_EXCEPTION_DETAIL` and other flags/directives. The docs warn exact matching is fragile: set print order is not guaranteed, default object reprs embed addresses, and floating-point output varies across platforms; they recommend workarounds or directives — [doctest — Test interactive Python examples](https://docs.python.org/3/library/doctest.html) (opened 16 Dec 2026).
- **OwnScout** fails on a moved span even when relocation finds the content, because the failed location is not current evidence; hashes cover raw content, with CRLF and invalid-UTF-8 edge cases in its recorded corpus. The collector's literal search and 1 MiB caps mean doc snippets with fences/ellipsis or normalization differences are not byte-identical to source — [OwnScout README](../README.md).
- **Empirical testing signal:** DOCER scanned actual GitHub README/wiki content across two datasets and reported 3.9% (7,910/201,852) of detected code-element references currently outdated in the top-1000 dataset and 2.7% (1,283/48,078) in the Google dataset, with manual issue feedback revealing maintainers contest some flags as still valid for older versions or equivalent behavior — [EMSE paper](https://link.springer.com/article/10.1007/s10664-023-10397-6).

### Inferences
- **Practical OSS-docs test design:** sample README and docs trees from real repositories at pinned commits; extract exact source-span citations and build packet-v1 fixtures; run `make`-independent `contract validate` + `evidence verify` on each commit/PR pair. Compare against (a) native doctest suites (counting ignored/non-executed blocks), (b) DOCER-style symbol presence, and (c) a manual label for true stale docs vs benign source edits.
- **False alarms to measure separately from true doc drift:** (1) unrelated insertion above a cited span — OwnScout fails by design and relocation reports the new location; (2) whitespace/line-ending or formatter changes that alter hashes without changing meaning; (3) snippets copied into docs with fences/ellipses/hidden lines that are not byte-equal to source; (4) renamed/moved files outside the same-file relocation path; (5) DOCER-style valid references to removed APIs/flags retained for historical/versioned reasons; (6) native doctest failures from nondeterministic or platform-dependent output.
- **False negatives to measure:** source symbol renames/removals that DOCER catches while hash-citation checks only catch spans actually cited; stale prose relationships when cited code still exists; ignored, no-run or no-output examples that compile without testing behavior; README snippets never wired into native doctest extraction.
- **Suggested baseline:** report precision/recall and cost per repo for OwnScout freshness citations versus DOCER-style reference detection and native doctests on the same commit pairs, explicitly separating byte-drift events from semantic doc rot.

### Gaps
- No published benchmark or paper evaluating byte-hash line-citation verification on OSS docs was found; empirical false-alarm rates for line shifts, whitespace changes and snippet normalization remain unmeasured.
- No primary source was found measuring how often code examples are copied into README Markdown versus kept in test/docstring sources across projects, so substitute-tool coverage rates are unknown.

### Primary URLs opened 16 Dec 2026
- https://link.springer.com/article/10.1007/s10664-023-10397-6
- https://doc.rust-lang.org/rustdoc/write-documentation/documentation-tests.html
- https://go.dev/blog/examples
- https://docs.python.org/3/library/doctest.html
