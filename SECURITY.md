# Security Policy

## Reporting a Vulnerability

Do NOT open public GitHub issues, pull requests, or discussions for suspected security vulnerabilities, supply-chain weaknesses, or zero-day defects.

- **Private Disclosure Channel:** Report vulnerabilities privately through GitHub Security Advisories (GHSA) on this repository.
- **Required Report Details:** Include the affected version or commit digest, exact reproduction steps or minimal proof-of-concept input, impacted trust boundary or command, and observed vs. expected behavior.
- **Triage & Response Posture:** Maintainers acknowledge private reports within 72 hours, validate reproduction in an isolated clean-room environment, and coordinate a surgical `.c` patch release and advisory publication once a verified fail-before-fix test or scanner gate confirms remediation.

## Supported Versions

Galdra operates on a **Single Production Frontier** policy during the `0.x` stealth epoch (zero LTS backports). Security remediations target the active tip of `main` and ship as surgical patch releases once tagged. Post-`1.0.0` support windows are declared explicitly in each Major epoch constitution (`constitution/engagement/stg/major/SKILL.md`).

## Supply-Chain & Build Security Invariants

Galdra enforces defense-in-depth supply-chain hygiene across code, CI/CD, and release distribution (`spec/distribution-and-ci.md` and `constitution/engagement/sec/supply-chain-and-ci/SKILL.md`):

- **Zero External Go Dependencies:** `go.mod` contains strictly zero third-party `require` directives; every compiler, diagnostic, and CLI component relies solely on the Go standard library, verified automatically in CI and `scripts/check-invariants.sh`.
- **Reproducible Static Binaries:** Release binaries build with `CGO_ENABLED=0 -trimpath -buildvcs=false -ldflags="-s -w -buildid="` and verify double-build SHA-256 identity before publication.
- **Signed Provenance & DCO 1.1:** Commits require Developer Certificate of Origin (`Signed-off-by:`) trailers and cryptographic SSH/GPG signatures (`commit.gpgsign=true`, `tag.gpgsign=true`). Public release bundles ship with `SHA256SUMS`, SPDX SBOM metadata, and target **SLSA v1.2** build and source provenance attestations alongside immutable GitHub Releases.
- **Hardened GitHub Actions CI/CD:** All workflow actions are pinned to immutable 40-character commit SHAs, workflows enforce least-privilege `permissions` (`contents: read` by default), and CI definitions are continuously audited with `actionlint`, `zizmor` (`--offline --persona=regular` in daily CI and `--persona=pedantic --no-ignores` pre-release), and `govulncheck`.
- **Defense-in-Depth Filesystem Confinement:** Planned runtime file operations enforce an `AND` security gate combining pure in-memory lexical path validation with kernel-level `os.OpenRoot` confinement and POSIX `write-fsync-rename` atomic persistence to block symlink escapes, TOCTOU traversal, and partial writes.
- **Separation of Security & Audit Powers:** Daily read-only critics hold zero write tools and zero network search access; periodic security reviews (`sec`) audit trust-boundary deltas independently with zero direct code-mutation or push privileges.
