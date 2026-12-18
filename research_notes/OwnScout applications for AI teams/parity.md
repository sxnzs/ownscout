# OwnScout applications for AI teams: agent-generated ports and tool behavior

## How agent-generated ports and tool behaviors are tested today — and what OwnScout offers

### Takeaway
Agent port work is generally checked by tests or differential execution, while agent-tool benchmarks mostly grade task outcomes. OwnScout's extractable contribution is a compact, mutation-tested, byte-exact CLI conformance harness plus a cheap evidence-currency check.

### Cited Findings
- FLOURINE evaluates five LLMs translating real open-source code to Rust using differential fuzzing for I/O equivalence, without requiring pre-existing tests; the best model translated 47% of benchmarks — [Eniser et al., arXiv:2405.11514](https://arxiv.org/abs/2405.11514) (submitted 19 May 2024; revised 17 Apr 2025).
- Kaizen applies metamorphic source mutation, grammar-based input fuzzing and differential testing to LLM-translated HPC applications, and reports semantic divergences in programs that compile and pass developer tests; compilation is a poor correctness proxy — [Ludwig et al., arXiv:2607.04058](https://arxiv.org/abs/2607.04058) (4 Jul 2026; revised 10 Oct 2026).
- Terminal-Bench tasks pair an instruction with a verification test script and reference solution, run in a sandboxed terminal; it grades task completion rather than byte-level tool-contract equivalence — [Terminal-Bench repository](https://github.com/laude-institute/terminal-bench), cited as an ICLR 2026 paper.
- The executable-contract audit tests 42 tool contracts across four agent benchmarks statically and dynamically, with a two-arm mutation-validation harness; it reports eight defect instances across six classes, including a MedAgentBench write tool that performs no write while its grader reconstructs success from the transcript — [Bellibatlu et al., Zenodo replication artifact](https://doi.org/10.5281/zenodo.22182792) (31 Aug 2026).
- OwnScout records 35 base and 249 edge CLI traces from the Go reference, replays them byte-for-byte against TypeScript, Rust and Zig ports, and adds a mutated-fixture differential fuzzer, a five-mutant reference runner, instrumented coverage replay and protected-path enforcement — [README](../README.md); [docs/PORTS.md](../docs/PORTS.md) (status dated 13 Sep 2026).
- OwnScout's ports were produced by agent lanes; its notes report that model choice mattered and a staged, write-first brief completed ports in 5–13 minutes — [docs/PORTS.md](../docs/PORTS.md#how-they-were-built-not-derivable-from-git).
- Extractable pieces: recorded trace/corpus schema and replay harness; strict-decoder adversarial fixtures (invalid UTF-8, CRLF, duplicate keys, ordering); seed-sweep fuzzer; mutant runner that rebuilds and remeasures corpus kill rates; coverage gate with justified exemptions; protected-path verifier; and the `contract`/`evidence`/ledger model for reproducible audits — [docs/PORTS.md](../docs/PORTS.md); [AGENTS.md](../AGENTS.md).

### Inferences
- Package these as a reusable "CLI/tool contract kit": an adapter captures argv, filesystem effects, stdout/stderr bytes and exit code; a reference recorder freezes cases; replay, mutation, coverage and fuzzing form four quality gates.
- This complements task benchmarks: benchmark tests answer "did the task succeed?", trace conformance answers "does the replacement preserve observable behavior, including failures?" It does not answer "is the behavior or port semantically correct?"

### Gaps
- No reviewed primary study measures how often AI labs benchmark agent-generated ports with held-out trace corpora plus mutation testing; the closest evidence is the translation and HPC differential-testing work above. This is not proof of absence, only no reliable source found.

## Small pilot, false claims and limits

### Takeaway
A useful pilot is small, held-out and adversarial: give an agent a deterministic CLI's contract and base traces, hold back edge traces and fuzz seeds, then measure divergences, surviving mutants and overclaiming. Treat any "tests pass therefore port is equivalent" claim as unsupported.

### Cited Findings
- OwnScout's own fuzz sweeps found divergence classes only at particular seeds, and a forged-ledger gap was invisible to every seed until mutated existing ledgers became an input class; a clean single seed is evidence about that seed only — [docs/PORTS.md](../docs/PORTS.md#what-this-says-about-the-gate).
- Coverage replay exposed never-executed ledger and path functions that ports could skip while green; the ledger package remained at 77.1% coverage — [docs/PORTS.md](../docs/PORTS.md#coverage-which-reference-code-no-case-reaches).
- Five reference mutants were measured, but the recorded table includes mutants surviving both corpora (35/35 base and 249/249 edge), so not every mutation proves a gap; the mutant check costs about 33s — [docs/PORTS.md](../docs/PORTS.md#keeping-the-counts-honest); [README](../README.md#verification).
- The tool-contract audit candidly reports that seven of its eight findings were surfaced by hand, checker recall on injected mutants was weak, open-world validation yielded no usable denominator on one real benchmark, zero of ten replayed gold trajectories tripped a defect, and selection was anchor-driven — [artifact repository](https://github.com/rohithreddybc/tool-contract-conformance) (accessed 16 Dec 2026).
- OwnScout explicitly limits its guarantee: a passing check means cited lines still match, not that the function is correct; `--relocate` never changes a failed verdict — [README](../README.md#how-it-works).

### Inferences
- Pilot proposal: select one dependency-free, deterministic CLI with stable output; record ~10–20 base traces; give the agent the written contract and base traces; hold back OwnScout-style raw-byte edge cases, several fuzz seeds and ledger/state mutations; require the agent to submit its claimed verification evidence. Score byte divergences, surviving mutants, coverage gaps and unsupported claims.
- False claims to reject: finite trace pass implies equivalence; clean one-seed fuzz implies correctness; compilation or existing tests imply behavioral preservation ([Kaizen](https://arxiv.org/abs/2607.04058)); a conformance checker found all defects (audit found 7/8 manually); OwnScout evidence verification implies implementation correctness ([README](../README.md)).

### Limits and Gaps
- Appropriate targets are deterministic CLIs or tool APIs with observable bytes/state. Non-deterministic, network, timing or stateful services need adapters and conformance predicates like the tool-contract audit, not byte traces.
- Owning an exact Go-derived corpus also bakes in Go formatting/decoding quirks and creates maintenance work whenever CLI output changes ([AGENTS.md](../AGENTS.md)); there is a risk of optimizing for incidental formatting rather than intended semantics.
- No pilot result exists yet, so effect sizes for defect detection and false-claim reduction are unknown.

## Ease versus evidence verification

### Takeaway
Evidence verification is the cheapest useful check but has the narrowest guarantee. Trace conformance gives much stronger behavioral assurance per unit of setup for deterministic tools; dynamic tool-contract auditing is heavier and, in the available audit, was better at confirming than discovering defects.

### Cited Findings
- OwnScout evidence verify re-hashes cited spans locally, requires no network or verifier dependencies, and its only write is an external hash-chained ledger; a moved span still fails — [README](../README.md#trust-boundary).
- Trace verification is also local and dependency-free in the ports, but requires building/running each language port, maintaining both corpora, and refreshing the corpus whenever CLI output or errors change — [AGENTS.md](../AGENTS.md); [docs/PORTS.md](../docs/PORTS.md).
- The contract audit needed per-benchmark adapters, pinned benchmark clones, static and dynamic checkers, and disclosure/annotation work; its own README says hand inspection found most defects and checker recall was weak — [artifact repository](https://github.com/rohithreddybc/tool-contract-conformance).
- FLOURINE and Kaizen show that differential fuzzing can find behavioral divergences without pre-written tests, but require executable inputs or input generators and an equivalence oracle — [arXiv:2405.11514](https://arxiv.org/abs/2405.11514); [arXiv:2607.04058](https://arxiv.org/abs/2607.04058).

### Inferences
- Ranking by assurance per effort for a deterministic tool: (1) OwnScout evidence verify for cheap provenance/currency checks; (2) trace corpus plus replay for core behavior; (3) add mutation, coverage and multi-seed fuzzing when a claim of portability or equivalence must be defended; (4) full dynamic contract auditing for stateful/agent benchmarks where behavior is not captured by CLI bytes.
- For AI labs, the highest-leverage extraction is not the OwnScout binary but its verification pattern: explicit contract, frozen observable traces, adversarial hidden cases, mutation-validated tests and a receipt that distinguishes "evidence current" from "implementation correct."

### Gaps
- No published head-to-head cost/benefit measurement compares byte-trace conformance, differential fuzzing and tool-contract conformance on the same porting tasks; the ranking is an inference from documented setup and reported audit limits.
