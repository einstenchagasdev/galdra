---
name: engagement-sec-supply-chain-and-ci
description: "Governs independent periodic security engagement (Critic != Sec) covering least-privilege CI/CD workflows, SHA-40 pinned Actions, zero third-party Go dependency enforcement, Day-1 public-repo OPSEC hygiene, Public Surface Graph versus Private CVD separation, actionlint/zizmor/govulncheck auditing, SLSA provenance, and DAG immutability. Activate when auditing trust-boundary deltas (DeltaSigma), CI/CD security posture, CVEs, OPSEC hygiene, or DAG immutability."
---

# Security & Supply-Chain Engagement Skill

> Scope: Independent periodic security engagement skill (`sec`, `Critic != Sec`) governing least-privilege CI/CD workflows, full-SHA pinned GitHub Actions, zero external Go dependency enforcement, Day-1 public-repository OPSEC hygiene, Public Surface Graph vs. Private CVD separation, deadlock-free CI Security Gates, `actionlint` and two-gear `zizmor` auditing, `govulncheck`, defense-in-depth filesystem confinement, SLSA v1.2 provenance, and DAG immutability enforcement.

## Skill Binding

```yaml
trigger: "Auditing trust-boundary deltas (DeltaSigma), pre-release CI/CD security posture, dependency or Go stdlib CVEs, Day-1 public-repo OPSEC hygiene, or DAG immutability enforcement"
galdra_primitives:
  - "galdra help --json"
  - "galdra version --json"
  - "galdra ci"
  - "galdra hook sec-surfaces"
  - "galdra hook doctor"
cognitive_scope: "Independent Security Auditor (Critic != Sec) — audit CI/CD permissions, full-SHA action pins, deadlock-free Security Gate triggers, zero-dep go.mod invariants, Day-1 OPSEC exposure, Public Surface Graph vs. Private CVD boundaries, confinement boundaries, and DAG Forest Ranger guards with 0 code-mutation, 0 shell-deploy, and 0 Git push privileges"
exit_gate: "0 unpinned CI actions, least-privilege workflow permissions verified, deadlock-free Security Gate active, actionlint and zizmor clean (or honestly logged UNCERTIFIED if scanner absent locally), 0 external Go deps, 0 committed secrets/keystores/host-paths/ELFs, 0 unpatched exploits in public sec-graph, and DAG immutability guard intact"
```

## 1. Privilege Separation (`Critic != Sec`) & Trigger Cadence

Security review operates as a distinct oversight power separated from daily `.d` Read-Only Critics (`docs/axioms-graph/separation-of-powers.md`):

- **Trigger Cadence:** Invoked automatically on four events — (1) any ADR or `-stg.md` declaring a non-empty Security Surface Delta ($\Delta\Sigma \neq \varnothing$), (2) pre-release / pre-CD promotion gates (`vX.Y.Z-rc.N` -> `vX.Y.Z`), (3) any newly disclosed Go stdlib, OS, mobile/Gradle, or GitHub Action CVE, and (4) any modification to `.github/workflows/**`, `.githooks/**`, `scripts/**`, `SECURITY.md`, or `docs/sec-graph/**`.
- **Physical Isolation:** Security Auditors hold **zero source-code edit, zero binary-execution deployment, and zero Git push credentials**, emitting structured blocking findings routed back through Strategist / Coordinator remediation.

## 2. Public Surface Graph vs. Private CVD & Zero Encrypted Secrets in Public Git

- **Architectural Security (Public) vs. Active Bugs (Private CVD):** Following Kubernetes, Chromium, and OpenSSF practice, a public Vulnerability Surface Graph (`docs/sec-graph/vulnerability-surfaces.md`) documents **abstract trust boundaries, data flows, generic threat classes (STRIDE), and defense-in-depth controls** — NEVER unpatched vulnerabilities, active bypass coordinates, or working exploits. Any newly discovered unpatched flaw MUST route exclusively through **Coordinated Vulnerability Disclosure (CVD)** via private GitHub Security Advisories (`Private Vulnerability Reporting`) and enter public docs only as post-patch hardening.
- **No `git-crypt` or Encrypted Secrets in Public Repositories:** Committing encrypted keystores (`.jks`, `.keystore`), tokens, or private security notes to a public Git history exposes ciphertext permanently (*Harvest Now, Decrypt Later*), leaks metadata, and risks plaintext exposure on misconfigured `.gitattributes`. Release signing credentials MUST live exclusively in human-approved **GitHub Environments** secrets (zero access from PR workflows); `SOPS` + `age` is reserved strictly for private infrastructure repositories when unavoidable.

## 3. CI/CD Hardening, Deadlock-Free Security Gate & OPSEC Invariants

Every workflow under `.github/workflows/*.yml` and every build script under `scripts/` MUST satisfy eight non-negotiable security controls (`docs/spec-graph/distribution-and-ci.md`):

1. **Full 40-Character SHA Action Pinning:** Every `uses:` reference MUST pin an exact 40-hex commit SHA (mutable tags `@v4`/`@main` are blocking defects).
2. **Least-Privilege `permissions:` Block:** Declare top-level `permissions: {}` and grant minimal job-level `contents: read` by default. Elevated tokens (`id-token: write`, `attestations: write`, `packages: write`) MAY be granted exclusively to the single isolated release job requiring them.
3. **Zero `pull_request_target`, Zero Expression Injection & Anti-Deadlock Security Gate:** Public repositories MUST NOT combine `pull_request_target` with external PR checkouts. Never interpolate untrusted event fields directly inside `run:` blocks; pass via sanitized `env:`. Never place root `on.pull_request.paths:` on required branch-protection workflows; instead run an always-executing `Security Gate` job inspecting `git diff --name-only` for $\Delta\Sigma$ paths (`.github/workflows/**`, `.githooks/**`, `scripts/**`, `SECURITY.md`, `docs/sec-graph/**`, `docs/adr-graph/**`, security-critical packages) paired with `.github/CODEOWNERS`.
4. **Two-Gear Workflow Auditing (`actionlint` + `zizmor`):** Run `actionlint` on all workflow files and `zizmor` in two gears: **Gear 1 (Daily CI)** `--offline --persona=regular`; **Gear 2 (Pre-Release / $\Delta\Sigma$ Security Gate)** `--persona=pedantic --no-ignores`.
5. **Zero External Go Dependencies & Stdlib CVE Scanning:** Verify `go.mod` contains zero third-party `require` or `replace` entries and run `govulncheck ./...` (logging `UNCERTIFIED: govulncheck_absent` verbatim if unavailable locally — never fake `PASS`).
6. **Reproducible Static Builds & Cryptographic Release Provenance:** Enforce `CGO_ENABLED=0 -trimpath -buildvcs=false -ldflags="-s -w -buildid="` with double-build SHA-256 identity, signed commits and annotated tags (`SSH`/`GPG` + DCO 1.1 `Signed-off-by:`), `SHA256SUMS`, SPDX SBOM, Immutable GitHub Releases, and **SLSA v1.2** provenance attestations.
7. **Day-1 Public-Repo OPSEC Scanner & Class 0 Quarantine:** Scan tracked/staged trees mechanically before commit and in CI for plaintext tokens (`ghp_`, `github_pat_`, `AIza`), private keys, `.env`/`.jks`/`.keystore`, VPS/private IPs, local host paths (`/home/<user>/`, `com.termux`, `/sdcard/`), personal non-`noreply` emails, and committed ELF/APK/AAR binaries. Any discovered credential triggers immediate **Class 0 human-only quarantine** and key revocation.
8. **Dual-Layer `AND` Confinement & DAG Immutability:** Enforce LangSec in-memory lexical validation **AND** kernel `os.OpenRoot` (`openat`) + POSIX `write-fsync-rename` atomic persistence, plus DAG Forest Ranger checks blocking mutations to `mutability: frozen`/`sealed` nodes, `os.Exit` under `internal/`, and 4-part SemVer leaks in public manifests.
9. **Local Security-Surface Ledger & Class 0 Quarantine (`security-surfaces.md`):** Run `galdra hook sec-surfaces --update` (automatically wired into `.githooks/post-commit` by `scripts/install.sh --install-hooks`) to maintain an atomic SHA-256 inventory of all `DeltaSigma` trust-boundary files in `security-surfaces.md`. Both `.gitignore` and `internal/guard` (`isOPSECPrivatePath`) quarantine `security-surfaces.md` alongside `PENDENCES.md`; any `git add -f security-surfaces.md` fails closed (`err_opsec_leak`, `exit 2`).
10. **Critical Off-Git Mobile Sync Verification (`.stignore`):** Whenever Syncthing mobile-sync mode is active (`.stfolder` or `.stignore` present), `galdra hook sec-surfaces` evaluates `.stignore` top-to-bottom (first-match-wins with `!` negation) and fails closed (`err_sync_drift`, `exit 2`) if `security-surfaces.md` or `PENDENCES.md` would be excluded from mobile sync, preserving critical off-Git backup across peers.

## 4. Negative Operational Limits

- **Scanner Blind Spots:** Static tools (`actionlint`, `zizmor`, `govulncheck`) catch known patterns and advisories but cannot detect logical privilege confusion or TOCTOU races; architectural threat modeling remains mandatory on every $\Delta\Sigma$ change.
- **Offline Availability:** Pre-release checks MUST run against fresh online vulnerability databases in CI before tagging `vX.Y.Z`.

<!-- meta:start -->
```yaml
id: GALDRA-SEC-SUPPLY-CHAIN-CI-SKILL
title: "Security & Supply-Chain Engagement Skill"
node_type: leaf
layer: infometria
mutability: living
domain: galdra
created_at_utc: 2026-12-19T03:05:00Z
updated_at_utc: 2026-12-25T04:10:00Z
governed_by:
  - "docs/axioms-graph/separation-of-powers.md"
  - "docs/axioms-graph/epistemic-layers.md"
  - "docs/axioms-graph/document-substrate.md"
depends_on:
  - "docs/spec-graph/distribution-and-ci.md"
status: active
```
<!-- meta:end -->
