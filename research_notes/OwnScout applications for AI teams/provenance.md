# Developer-facing build provenance and CI attestations: where OwnScout evidence belongs

All four web sources below were fetched and verified on 2026-12-16. Local claims come from the repository's `README.md`, `specs/packet-v1.md`, and `internal/ledger/ledger.go` as read on 2026-12-16.

## What can and cannot be concluded from each, particularly authenticity and reproducibility?

### Takeaway
OwnScout proves correspondence between a packet's cited spans and a local working tree at verification time, plus internal integrity of its local ledger; it does not authenticate a producer, establish trusted time, prove search completeness, or show reproducible builds. in-toto/SLSA and Sigstore address producer and artifact authenticity, but they also do not by themselves prove reproducibility or the truth of signed claims.

### Cited Findings
**Local packet and ledger**
- OwnScout packets carry file paths, line ranges, commit metadata, and content hashes. `evidence verify` re-reads and SHA-256 hashes cited working-tree content. A pass means the cited lines still match, "not that the function is correct"; the working tree may contain uncommitted changes, and verification checks cited content, not Git history or search completeness ([README.md](../../README.md)).
- The ledger is append-only JSONL hash-chained with SHA-256. Records contain `envelope_sha256`, `packet_binding_sha256`, `ownscout_version`, and node results. It rejects ledgers inside the repository, caps files at 1 MiB, and includes no timestamps, so ledger bytes are reproducible ([README.md](../../README.md); [internal/ledger/ledger.go](../../internal/ledger/ledger.go)).
- Records contain no signature; `hashRecord` is SHA-256 over canonical JSON. Anyone who can rewrite the file can recompute a self-consistent chain. Chain validation therefore establishes internal consistency, ordering, and detection of naive edits—not who wrote the ledger, when it was written, or whether an earlier version existed ([internal/ledger/ledger.go](../../internal/ledger/ledger.go)).

**in-toto and SLSA**
- in-toto attestation envelopes handle serialization and authentication via digital signatures; the payload is a signed Statement. Authenticity depends on the verifier trusting the signing key or identity; a signature authenticates the signer's statement, not the truth of its claims ([in-toto Envelope specification](https://github.com/in-toto/attestation/blob/main/spec/v1/envelope.md)).
- SLSA defines provenance as verifiable information about where, when, and how an artifact was produced. Verification checks a trusted builder identity, the envelope signature, the statement's subject digest against the artifact, the predicate type, and expected values such as canonical source repository, build type, and external parameters. Provenance is not actionable without preconfigured expectations and roots of trust. SLSA Build L3 assumes trust in the build platform and does not cover compromise of the platform itself; recursive dependency checks are optional, and completeness of `resolvedDependencies` is not required ([SLSA v1.2: Verifying artifacts](https://slsa.dev/spec/v1.2/verifying-artifacts)).

**Sigstore**
- Cosign verifies signatures using a supplied key or a keyless certificate identity plus OIDC issuer. Bundles can support offline verification, and transparency-log inclusion can be checked directly or via a bundled signed entry timestamp. It authenticates signer identity and signed bytes; with `--check-claims=false`, Cosign still verifies the signature and payload but not the claims in the payload, illustrating that a valid signature is not claim validation ([Sigstore: Verifying Signatures](https://docs.sigstore.dev/cosign/verifying/verify/)).

**Reproducibility**
- A build is reproducible when the same source code, build environment, and build instructions let any party recreate bit-by-bit identical specified artifacts, verified by cryptographic comparison. OwnScout's deterministic ledger bytes and re-hashing are not build-reproduction results: it builds nothing, and packets include issuance/collection timestamps. in-toto, SLSA, and Sigstore authenticate provenance or signatures; none of these sources guarantees bit-reproducible builds ([Reproducible Builds: Definitions](https://reproducible-builds.org/docs/definition/)).

### Inferences
- **Authenticity:** OwnScout has no signer identity or external anchor. A local ledger is an integrity check against accidental or naive edits, not tamper-proof attestation. Signing a ledger checkpoint or tip with a trusted key/identity and publishing it externally would add authenticity. Signing an in-toto envelope still requires a verifier trust policy.
- **Reproducibility:** Canonical ledger bytes make replay, comparison, and cross-language parity testable, but they say nothing about whether a program can be rebuilt identically. That claim needs build instructions and artifact comparison.
- **Freshness:** OwnScout answers about current local bytes at verification time. An attestation records a historical assertion and cannot tell a future consumer that working-tree lines still match unless they rerun verification.

### Gaps
- These four sources cover build provenance, attestation, and reproducibility standards, not AI-agent citation protocols; no standard reviewed here defines "evidence span freshness."
- The local ledger has no trusted timestamp or transparency anchor, so time of verification and historical existence cannot be concluded from it alone.

## Minimal complementary use case, counterargument, and measure of success

### Takeaway
Use OwnScout as a consumer-side, point-in-time citation check and optionally wrap one verification result in a signed CI attestation. Keep the local ledger local, or sign only a digest/checkpoint. Measure success with a citation-drift scenario that build provenance alone misses.

### Cited Findings
- SLSA verification explicitly requires checking provenance against expectations and trusted builders. Build provenance answers where and how an artifact was built, not whether code or text citations in an agent's packet still match a working tree ([SLSA v1.2: Verifying artifacts](https://slsa.dev/spec/v1.2/verifying-artifacts)).
- OwnScout is designed to answer whether cited evidence is current in this working tree now. `--relocate` reports where moved content went but still fails verification, because moved content is not current at the cited location ([README.md](../../README.md)).
- Sigstore keyless verification binds signer identity and OIDC issuer to a signature, and bundles can support offline verification ([Sigstore: Verifying Signatures](https://docs.sigstore.dev/cosign/verifying/verify/)).

### Inferences
- **Minimal use case:** In CI, after checkout, run `contract validate` and `evidence verify` on a packet. Emit a signed in-toto/Sigstore-backed attestation whose subject digest is `packet_binding_sha256` (or the packet digest) and whose predicate records the OwnScout result and verifier version. Consumers verify signer identity, attestation signature, and subject binding, then know that a named verifier observed those cited spans at that revision. For current-tree freshness, rerun OwnScout locally. Do not treat an unsigned local ledger as proof of history unless its checkpoint is externally anchored.
- **Counterargument:** CI provenance already binds the source commit and build artifact, and anyone can recompute file hashes. Wrapping a local hash check adds ceremony and can misleadingly present an ephemeral, possibly uncommitted working-tree result as a durable guarantee. If OwnScout catches only drift that a normal checkout or hash check already catches, it is redundant.
- **Non-redundant value:** It supplies a strict packet contract and deterministic verdicts/diagnostics for cited spans, including moved, absent, and budget outcomes, as a portable evidence predicate for agent-generated citations that ordinary build provenance does not model. The collector does not store source text or the query, only paths, ranges, and hashes, limiting disclosure in a signed artifact ([README.md](../../README.md)).
- **Measure of success:** In a seeded test, a header insertion moves a cited function after packet issuance. Signed build provenance for the original commit still verifies, but OwnScout deterministically rejects the stale citation. An independent verifier checks the signed envelope offline and reproduces the same verdict across the Go, TypeScript, Rust, and Zig implementations. Operational success is one extra CI step/artifact with no manual re-search.
- **Optional stronger ledger goal:** Rewriting every ledger record and recomputing hashes should fail an external checkpoint/signature check. This is a separate enhancement, not part of the minimal use case.

### Gaps
- No empirical study was reviewed on how often agent handoffs suffer stale citations, so no prevalence claim is made.
- This review did not test an actual OwnScout–Sigstore or in-toto integration; offline verification depends on the chosen bundle and tooling.
