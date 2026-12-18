# OwnScout applications for scientific software and ML experiment reproducibility

## How do scientists bind code, data, configs, environments and results now?

### Takeaway
Current practice is a stack of tools, each binding a different layer: Git-backed data/model versioning (DVC), environment capture/provenance bundles (ReproZip or containers), experiment tracking, and venue-specific checklists/artifact evaluation. No single tool revalidates that a cited code span still matches the working tree.

### Cited Findings
- The NeurIPS 2019 reproducibility program combined three mechanisms: a code submission policy, a community reproducibility challenge, and a Machine Learning Reproducibility checklist embedded in paper submission — [Pineau et al., arXiv:2003.12206v4, revised 30 Dec 2020](https://arxiv.org/abs/2003.12206).
- The current NeurIPS Paper Checklist is mandatory (papers omitting it are desk rejected); item 5 asks for code, data and instructions, and says instructions "should contain the exact command and environment needed to run to reproduce the results" — [NeurIPS Paper Checklist Guidelines, NeurIPS 2026 (accessed 16 Dec 2026)](https://neurips.cc/public/guides/PaperChecklist).
- DVC captures dataset and model versions in Git commits via metafiles while storing large files in local/cloud remotes; it also versions pipelines, metrics and parameters and can reproduce experiments (`dvc repro`) — [DVC docs, "Versioning Data and Models" (accessed 16 Dec 2026)](https://dvc.org/doc/use-cases/versioning-data-and-models).
- ReproZip automatically packs data files, libraries, environment variables and options into a self-contained `.rpz` bundle that can recreate the environment on another machine or OS, with unpackers for Docker, Vagrant and Singularity; development is open source since 2013 at NYU VIDA — [ReproZip project site (accessed 16 Dec 2026)](https://www.reprozip.org/).
- Artifact evaluation is an established venue workflow: ACM REP 2025 (29–31 July 2025) accepted papers include longitudinal artifact-review studies ("Lessons from Five Years of Reviewing Artifacts at EuroSys") and tooling papers such as "Checklists for Computational Reproducibility in Social Sciences" and "Similarity-Based Assessment of Computational Reproducibility in Jupyter Notebooks" — [ACM REP 2025 accepted papers](https://acm-rep.github.io/2025/accepted/).
- A Nature news feature reports a survey of 1,500 scientists on reproducibility, published 25 May 2016 — [Baker, Nature 533:452–454, 25 May 2016](https://www.nature.com/articles/533452a). (Full text was paywalled in this fetch; only title, author, date and metadata were verified.)

### Inferences
- Scientists currently bind layers separately: code/config via Git, datasets/models via DVC-style remotes, runtime environments via ReproZip/containers, and claimed results via checklists and artifact evaluation. There is a gap for checking that a *specific cited file/line span* in an evolving artifact repository is still current at review or reuse time.

### Gaps
- Could not verify Baker 2016's specific survey percentages from the paywalled page; do not quote specific figures without obtaining the full text or supplementary data.
- Did not fetch primary MLflow/W&B docs (MLflow endpoint returned empty), so experiment-tracking details are not cited here.

## What useful small workflow could OwnScout provide, what can't it replace and what to measure?

### Takeaway
OwnScout fits as a narrow "citation currency" check for research artifacts: pin code/config line spans that a paper, reproduction README or checklist relies on, then revalidate them before submission, review or reuse. It complements — not replaces — environment bundling, data/model versioning, experiment tracking or actual reruns.

### Cited Findings
- OwnScout validates a strict packet contract, re-hashes cited line spans with SHA-256 from the working tree, evaluates a dependency graph of work items, and appends results to an append-only, hash-chained ledger outside the repository; `--relocate` reports where moved content went but never changes a failure verdict — [OwnScout README](README.md) (lines 13–18, 152–162, 204–217).
- The README states the trust boundary: no network, no daemon, no repository mutation; "A passing check means the cited lines still match, not that the function is correct" — [OwnScout README](README.md) (lines 20–23, 219–229).
- The optional `ownscout-blood` collector turns a search into a packet of paths, line ranges and content hashes, which another agent or reviewer can verify without repeating the search — [OwnScout README](README.md) (lines 58–88).
- The README notes line ranges are fragile: inserting lines above a citation makes a previously true packet fail, and the tool checks cited content, not Git history or search completeness — [OwnScout README](README.md) (lines 80–84, 152–156).
- Reducing ML reproducibility to a mandatory checklist plus code/data/instructions is already institutionalized, so any new check must add value beyond checklist attestation — [Pineau et al., arXiv:2003.12206v4, 30 Dec 2020](https://arxiv.org/abs/2003.12206); [NeurIPS Paper Checklist, NeurIPS 2026](https://neurips.cc/public/guides/PaperChecklist).
- Artifact bundles and environment capture already address machine/OS and dependency differences — [ReproZip project site (accessed 16 Dec 2026)](https://www.reprozip.org/); data/model version binding is handled by Git-linked metafiles and remotes — [DVC docs (accessed 16 Dec 2026)](https://dvc.org/doc/use-cases/versioning-data-and-models).

### Inferences
- Useful small workflow: a lab "artifact citation packet." When an artifact or paper claims "split logic at `data.py:40-58`", "metric at `eval.py:112-130`" or "hyperparameters at `configs/base.yaml:1-20`", run the collector at submission/release time, validate the packet, and have reviewers/CI run `contract validate` + `evidence verify` (optionally `node verify` with an external ledger) before accepting the artifact or citing it in a follow-up paper. Re-run after rebasing or editing; use `--relocate` to point authors to moved spans. This is purely opt-in and offline, matching lab/HPC constraints.
- What it cannot replace: container/OS/package capture (ReproZip, Docker/Apptainer), dataset/checkpoint versioning and remotes (DVC), experiment tracking/metric logging, numeric result comparison, or re-execution. It also cannot establish that a cited implementation is the one actually run, or that a claim is correct; it only checks byte-identity of cited text at a given path/line range.
- Best fit is small, text-based, Git-hosted research software and ML repos where readers follow precise code pointers (supplements, artifact appendices, reproduction READMEs, LLM-assisted code review). Frozen, DOI-archived artifacts and containers gain less because their bytes are already immutable; the marginal value is highest while repos evolve between submission, review and camera-ready/reuse.
- What to measure (proposed, not yet tested): (1) true-positive detection of stale spans after realistic edits (e.g., inserted headers, refactored configs) and zero false accepts; (2) false-rejection rate on unchanged evidence; (3) time and CI overhead per artifact verification; (4) marginal detection over pinning a Git commit SHA or DOI alone, especially for uncommitted working-tree changes; (5) reviewer time saved / number of artifacts checked; (6) usability of the external ledger for audit and reproducibility; (7) author burden of generating packets. These are measurement suggestions, not reported results.

### Gaps
- No published evaluation was found of OwnScout or similar line-span revalidation in scientific/ML artifact workflows; the workflow and metrics above are proposals, not validated findings.
- Did not find longitudinal data on how often code pointers in ML papers/supplements drift before archival; this is a gap for empirical study.
- Did not verify whether major artifact venues (ACM/NeurIPS/USENIX) currently require or recommend line-level provenance checks; their public checklists emphasize code/data/environment availability and instructions.
