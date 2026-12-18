# OwnScout applications for AI teams: technical boundaries

## What is actually checked versus self-reported, and what evidence is supported?

### Takeaway
OwnScout is a strict, deterministic checker that cited working-tree line slices still hash to producer-supplied values. It does not establish semantic correctness, completeness, Git history, genuine authorship, or authorization; most provenance and freshness fields are self-reported and only schema-checked.

### Cited Findings
- The packet contract checks required fields, exact schema v1, outcome/action mapping, freshness/head field agreement, nonnegative budgets with used<=max, degradation rules, evidence field shape/line ordering, verifier-status vocabulary, and some authorization/outcome restrictions — `internal/contract/contract.go:193-250`, `internal/contract/contract.go:252-364`. Strict decoding rejects unknown/duplicate/case-folded fields, bad Unicode, trailing JSON, and input over 1 MiB — `internal/nodepacket/decode.go:26-60`, `internal/nodepacket/decode.go:90-162`.
- Evidence verification re-reads each cited regular file from the working tree, rejects absolute/parent/symlink paths, and compares SHA-256 of normalized selected lines; a packet passes only if every declared span verifies — `internal/evidence/evidence.go:49-84`, `internal/evidence/evidence.go:121-165`, `internal/evidence/evidence.go:180-241`. It explicitly does not trust or update `verifier_status` — `internal/evidence/evidence.go:49-52`.
- Verification does not compare packet `commit`, `head_commit`, `freshness`, `issued_at`, `source`, `authorization`, `provenance`, or budget counters against external reality; these are structurally validated only — `internal/contract/contract.go:199-247`, `internal/contract/contract.go:252-364`. The README likewise says verification checks cited content, not Git history or search completeness — `README.md:82-84`, `README.md:204-205`.
- The optional collector (`ownscout-blood`) runs literal `bfd`/`bgrep` search, hashes observed lines, rechecks them with OwnScout, and confirms HEAD is unchanged before emission; it itself sets `outcome: complete`, `freshness: current`, `authorization: manual`, and provenance — `tools/ownscout-blood/main.go:81-117`, `tools/ownscout-blood/search.go:20-61`, `tools/ownscout-blood/search.go:124-153`.
- `node verify` validates the envelope, packet ID, canonical packet binding, unique IDs, dependencies/cycles, size/reference limits, and requires every node's verifier to be exactly `evidence.current`; a node passes only when all its cited evidence IDs verified and all dependencies pass — `internal/node/validate.go:28-104`, `internal/node/validate.go:106-133`, `internal/node/node.go:70-113`. It evaluates no tests, claims, diffs, or semantic correctness.
- The ledger appends one record per run containing envelope SHA-256, packet binding SHA-256, tool version, and node results; verification checks sequence, previous-hash linkage, canonical record hash, strict JSON shape, and node-result shapes — `internal/ledger/ledger.go:46-55`, `internal/ledger/ledger.go:160-238`, `internal/ledger/ledger.go:522-563`, `internal/ledger/ledger.go:746-806`. It records no packet evidence contents or timestamps, and the chain is unkeyed SHA-256 — `internal/ledger/ledger.go:46-55`, `internal/ledger/ledger.go:845-853`.
- Supported claim: the cited working-tree bytes still match at verification time. The README explicitly says a passing check does not mean the function is correct — `README.md:20-23`.

### Inferences
- A green result supports only “these byte slices exist at these locations now.” Treat it as a freshness/integrity primitive for citations, not an evaluation of an AI agent's work.

### Gaps
- No external standards, threat model, or user studies were reviewed; conclusions are from the repository's Go source, README, and contract behavior.

## Which surprising edge cases can invalidate product claims even when passes are genuine?

### Takeaway
Genuine passes can coexist with misleading claims because the hash covers only normalized line content, while identity, provenance, Git revision, coverage, and temporal stability are producer-controlled or outside scope.

### Cited Findings
- Line hashing strips `\r` before `\n` and normalizes line joins/final terminators, so CRLF-to-LF or trailing-newline changes can pass — `internal/evidence/evidence.go:269-333`. This is deliberate byte normalization, not raw-file identity.
- `source` and `path` are not cross-checked against the hashed content beyond the cited path's selected lines; any text can be named as `source` while the hash verifies unrelated lines — `internal/contract/contract.go:313-349`, `internal/evidence/evidence.go:150-164`.
- Producer fields can assert a different commit, HEAD, freshness, timestamp, provenance, or budget as long as internal consistency holds; evidence `commit` is not verified against Git — `internal/contract/contract.go:199-247`, `internal/contract/contract.go:252-364`.
- Relocation is diagnostic only and cannot turn failure into success; it searches same-line-count windows by hash, nearest-first, with an 8 MiB byte budget — `internal/evidence/relocate.go:10-32`, `internal/evidence/relocate.go:109-180`, `internal/evidence/relocate.go:190-199`. Duplicate content resolves to the nearest matching window, not a semantic identity.
- Verification is a live working-tree check with no repository snapshot or lock; files can change between verification and consumption, and each span is read sequentially — `internal/evidence/evidence.go:58-84`, `internal/evidence/evidence.go:121-165`.
- A node passes if it cites any one verified evidence ID (and dependencies pass); there is no relevance, minimum-coverage, or whole-task requirement — `internal/node/node.go:96-106`, `internal/node/validate.go:118-130`.
- The ledger hash chain prevents accidental edits but is not a signature/MAC: anyone able to rewrite the file can recompute the chain. Rotation moves a chain to `<ledger>.<tip8>` and each file is audited independently, so archive deletion or cross-chain truncation is not detected by `ledger verify` — `internal/ledger/ledger.go:317-378`, `internal/ledger/ledger.go:522-563`, `internal/ledger/ledger.go:845-853`.
- Search is single-line, case-sensitive, literal, skips hidden/ignored/symlinked files, limits files to 1 MiB, and returns exit 1 with no packet on no match; therefore absence is not represented as verifiable evidence — `README.md:76-88`, `tools/ownscout-blood/search.go:20-61`, `tools/ownscout-blood/main.go:51-54`, `tools/ownscout-blood/main.go:98-100`.
- The collector fails rather than truncating at `--limit` or 1 MiB, and `complete` means all emitted matches verified, not that the search was exhaustive — `README.md:85-88`, `tools/ownscout-blood/search.go:124-141`, `tools/ownscout-blood/main.go:95-129`.

### Inferences
- Reports for AI teams should avoid saying OwnScout proves “the agent used the right evidence,” “this code is correct,” or “this audit log is tamper-proof.” It proves selected-line freshness and strict packet/envelope/ledger shape.

### Gaps
- No explicit threat model for a malicious producer or filesystem attacker is documented in the files reviewed.

## What applications are possible now versus requiring new collection or changes, and what simplest baseline could beat it?

### Takeaway
Immediate fit is bounded, single-repo citation and graph verification with local audit records; commit-exact, authenticated, large-scale, semantic, or absence claims need new collection or architecture.

### Cited Findings
- Hard limits: packet/envelope input 1 MiB; up to 256 nodes, 128 references per node, 4096 total references; ledger 1 MiB with 64 KiB max record; collector up to 512 matches and 1 MiB; relocation 8 MiB per span — `internal/nodepacket/decode.go:18-19`, `internal/nodepacket/decode.go:35-38`, `internal/node/validate.go:10-15`, `internal/node/validate.go:106-132`, `internal/ledger/ledger.go:22-25`, `internal/ledger/ledger.go:213-225`, `README.md:87-88`, `internal/evidence/relocate.go:26-32`.
- The verifier reads each entire evidence file into memory and linearly scans it per evidence span, with no shared cache across spans; repeated citations in large files pay repeated full-file I/O and memory — `internal/evidence/evidence.go:137-164`, `internal/evidence/evidence.go:221-267`.
- Only one working tree is checked; there is no commit-tree checkout, cross-repository graph, or remote verifier; optional collection requires Git and Blood tools — `internal/evidence/evidence.go:94-118`, `README.md:60-84`, `README.md:219-229`.
- Possible now: checking agent-to-agent code-citation handoffs, detecting moved/changed snippets, deterministic graph verdicts, reproducible local audit runs, and trace-equivalence/port testing — `README.md:20-23`, `README.md:136-162`, `README.md:252-315`.
- Requiring new collection/changes: proving a citation against a specific Git commit/PR rather than the live checkout; authenticating producer identity or external timestamping; proving no-match/completeness; semantic claims or test results; repositories exceeding size/node/reference limits; multi-repo or indexed scale — `internal/evidence/evidence.go:58-84`, `internal/contract/contract.go:252-364`, `internal/ledger/ledger.go:46-55`, `internal/node/validate.go:10-15`.
- Simplest baseline: compare a recorded SHA-256 of the cited slice, e.g. `sed -n 'START,ENDp' FILE | sha256sum`, optionally against a commit-selected file, plus an append-only log or Git notes. It is simpler and has no 1 MiB/256-node caps, but lacks strict parsing, path hardening, relocation diagnostics, deterministic violation ordering, and trace-checked ports — cf. `README.md:136-162`, `internal/evidence/evidence.go:180-241`, `internal/ledger/ledger.go:522-563`.

### Inferences
- A small shell/Python baseline may beat OwnScout for simple code-citation checks at AI-lab scale, but OwnScout's comparative value is its hardened contract, deterministic outputs, and test corpus rather than sophisticated provenance.

### Gaps
- No benchmarks were run per constraints; throughput and memory figures beyond asymptotic reading are not verified.
