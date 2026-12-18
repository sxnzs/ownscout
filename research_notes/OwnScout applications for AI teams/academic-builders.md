# OwnScout applications for AI teams: academic builders

## What artifacts actually exist, and how do academic developers reproduce a run?

### Takeaway
SWE-agent and OpenHands both persist step-level execution records — SWE-agent as per-instance `.traj` JSON plus config, predictions, and logs; OpenHands as an event stream of actions and observations inside a benchmark/evaluation harness — yet neither ships a portable, content-addressed evidence packet for the spans an agent cited.

### Cited Findings
- SWE-agent's main output is `<instance_id>.traj`, JSON with per-step `response`, `thought`, `action`, `observation`, `state`, and `query`; a `config.yaml` per instance repeats the exact run via `sweagent run --config config.yaml`, and `run-batch` produces `preds.json`, logs, and exit statuses — [SWE-agent: Output files](https://swe-agent.com/latest/usage/trajectories/) (verified 16 Dec 2026)
- SWE-agent runs on SWE-bench through `sweagent run-batch` selecting dataset/slice/shuffle; patches go to `preds.json` and evaluation is a separate step; CLI (`sweagent inspect`) and web (`sweagent inspector`) tools visualize `.traj` files — [SWE-agent: Batch mode](https://swe-agent.com/latest/usage/batch_mode/); [Trajectory inspector](https://swe-agent.com/latest/usage/inspector/) (verified 16 Dec 2026)
- SWE-agent is a Princeton/Stanford project (MIT, NeurIPS 2024), paper v3 11 Nov 2024; reported 12.47% on full SWE-bench and 18.0% on Lite with GPT-4 Turbo, with ablations showing edit linting and 100-line file viewer windows matter — [SWE-agent paper](https://arxiv.org/abs/2405.15793); [Repository](https://github.com/SWE-agent/SWE-agent) (verified 16 Dec 2026)
- OpenHands stores state as a chronological event stream of actions and observations in a Docker-sandboxed runtime, exposes 15 integrated benchmarks, and reports CodeActAgent v1.8 (claude-3-5-sonnet) at 26.0% SWE-Bench Lite, avg $1.10/instance — [OpenHands paper v3](https://arxiv.org/abs/2407.16741) (18 Apr 2025, ICLR 2025; verified 16 Dec 2026)
- OpenHands' repository has since become an "Agent Canvas" control center with agent logic in separate `software-agent-sdk` and `automation` repositories, so reproduction steps are split across repositories — [OpenHands repository](https://github.com/OpenHands/OpenHands) (verified 16 Dec 2026)

### Inferences
- Reproduction in both projects depends on re-running the agent against a benchmark sandbox and its config, not on replaying a self-contained evidence record; trajectories record what the agent saw, but no cited-span hash or validity check that survives working-tree change.

### Gaps
- No fetched source quantifies how often citations in trajectories go stale between agent steps; not measured here.

## Where could a packet capture help beyond existing replay?

### Takeaway
A SWE-agent/OpenHands-style trajectory captures what the agent saw at a moment, but OwnScout's packet would let a reviewer re-check whether the exact file and line spans cited during a run are still byte-identical in a later working tree, independent of the agent's narrative.

### Cited Findings
- OwnScout validates packet-v1 strictly, re-hashes cited spans with SHA-256 against the working tree, fails closed on mismatch, and `--relocate` reports where matching content moved without changing the verdict; the optional collector hashes observed lines and caps 64 default / 512 max lines and 1 MiB normalized bytes/encoded packet — [OwnScout README](https://github.com/sxnzs/ownscout) (verified 16 Dec 2026)
- SWE-agent's ACI provides file viewer windows, search results capped at 50 matches, and line-range edit commands — precisely the spans a packet could cite — [SWE-agent paper §3](https://arxiv.org/abs/2405.15793) (v3, 11 Nov 2024; verified 16 Dec 2026)
- SWE-agent reports 51.7% of GPT-4 Turbo trajectories have 1+ failed edits and cascading failed edits account for 23.4% of failures, indicating line-oriented edits are error-prone and worth independently auditing — [SWE-agent paper §5.2](https://arxiv.org/abs/2405.15793) (v3, 11 Nov 2024; verified 16 Dec 2026)
- OpenHands' runtime records action/observation events but its sandbox is per-session Docker, so a post-run check of host-side repository state needs an external verifier — [OpenHands paper §2.2](https://arxiv.org/abs/2407.16741) (v3, 18 Apr 2025; verified 16 Dec 2026)

### Inferences
- Suggested metric: citation-staleness rate = fraction of agent-cited file/line spans that fail OwnScout evidence verification at handoff versus at citation time; secondary metric: fraction recoverable via `--relocate`.
- Mapping to README features: strict contract validation ↔ trajectory schema checks; evidence re-hash + relocate ↔ audit of ACI viewer/search/edit spans; append-only ledger ↔ reproducible audit trail of verification runs (though README stresses no timestamps, so ordering is commit-based).

### Gaps
- Neither project uses content-addressed span packets natively; no published evaluation of OwnScout on agent trajectories was found, so benefit is inferred, not measured.
- OwnScout checks span currency only, not patch correctness, search completeness, or whether the agent's reasoning was sound; 1 MiB caps also limit full-repository capture.
