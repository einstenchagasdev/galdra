---
name: delivery-ci
description: "Governs repository-native CI pipelines, Local == CI mechanical parity, SHA-40 pinned GitHub Actions, deadlock-free DeltaSigma Security Gate activation, Day-1 OPSEC scanning, and reproducible double-build SHA-256 verification. Activate when authoring, hardening, or auditing GitHub Actions workflows, Makefile recipes, pre-commit hooks, CODEOWNERS, or scripts/check-invariants.sh."
---

# Delivery CI Skill — Local == CI Parity & Deadlock-Free Security Gate

> Scope: Canonical operational skill governing repository-native CI pipelines (`.github/workflows/ci.yml`, `Makefile`, `scripts/check-invariants.sh`, `.githooks/pre-commit`, `.github/CODEOWNERS`) across Galdra and Output A child projects, enforcing Local == CI mechanical parity, SHA-40 pinned Actions, deadlock-free `Security Gate (sec)` activation on $\Delta\Sigma$, Day-1 public-repo OPSEC scanning, and reproducible double-build SHA-256 verification.

## Skill Binding

```yaml
trigger: "Authoring, hardening, or auditing GitHub Actions CI workflows, Makefile verification recipes, pre-commit hooks, CODEOWNERS, or scripts/check-invariants.sh"
galdra_primitives:
  - "galdra ci"
  - "galdra audit"
cognitive_scope: "Staff Delivery & Supply-Chain Engineer — enforce 100% Local == CI parity, SHA-40 pinned Actions, SHA-256 verified linters, deadlock-free Security Gate triggering on DeltaSigma, and Day-1 OPSEC leak blocking without self-certifying remote runs"
exit_gate: "make verify or galdra ci exits 0 locally, actionlint and two-gear zizmor pass, double-build SHA-256 matches, 0 unpinned Actions, 0 pull_request_target, and unexecuted remote checks logged verbatim as UNCERTIFIED"
```

## 1. Non-Negotiable CI/CD Parity Laws

- **Single Mechanical Oracle (`Local == CI`):** The exact verification command executed by `.githooks/pre-commit` (`make verify` or `galdra ci`) MUST execute identically inside `.github/workflows/ci.yml`.
- **Zero-Deadlock `Security Gate (sec)` Activation:** Never place `paths:` filters at root `on.pull_request:` on required workflows (which causes branch-protection deadlocks on doc-only PRs). Instead, run an always-executing `Security Gate` job that inspects `git diff --name-only` (zero third-party filter actions) for $\Delta\Sigma$ paths (`.github/workflows/**`, `.githooks/**`, `scripts/**`, `SECURITY.md`, `docs/sec-graph/**`, `docs/adr-graph/**`, security-critical code). When $\Delta\Sigma \neq \varnothing$, automatically enforce `zizmor --persona=pedantic --no-ignores`, `govulncheck ./...`, and explicit $\Delta\Sigma$ review paired with `.github/CODEOWNERS`.
- **Hardened Supply-Chain Baseline:** Top-level `permissions: {}`, job-level `contents: read`, `persist-credentials: false`, zero `pull_request_target`, 40-char commit SHA pinning on every `uses:`, SHA-256 checksum verification for downloaded linter binaries (`actionlint`, `zizmor`), and deterministic `double-build` SHA-256 equality (`CGO_ENABLED=0 -trimpath -buildvcs=false -ldflags="-s -w -buildid="`).
- **Day-1 Public-Repo OPSEC Guard:** `scripts/check-invariants.sh` MUST mechanically block secrets (`PRIVATE KEY`, `ghp_`, `github_pat_`, `AIza`), VPS/private IPs, local host paths (`/home/<user>/`, `com.termux`, `/sdcard/`), personal non-`noreply` emails, and committed binaries/keystores (`.apk`, `.aar`, `.jks`, `.keystore`, `.env`).

## 2. Negative Operational Limits

- **Honest `UNCERTIFIED` Reporting:** Local CI execution never proves remote GitHub Actions runners or online CVE databases; any scanner absent locally (e.g., `govulncheck`) MUST emit `UNCERTIFIED: <reason>` rather than faking `PASS`.

<!-- meta:start -->
```yaml
id: GALDRA-DELIVERY-CI-SKILL
title: "Delivery CI Skill — Local == CI Parity & Deadlock-Free Security Gate"
node_type: leaf
layer: infometria
mutability: living
domain: galdra
created_at_utc: 2026-12-21T18:39:00Z
updated_at_utc: 2026-12-21T18:39:00Z
governed_by:
  - "docs/axioms-graph/separation-of-powers.md"
  - "docs/spec-graph/distribution-and-ci.md"
  - "skills/engagement/sec/supply-chain-and-ci/SKILL.md"
status: active
```
<!-- meta:end -->
