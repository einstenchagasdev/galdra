---
name: adversarial-docker-validation
description: >-
  Red-team clean-room Docker validation skill for actively provoking forbidden
  actions, bypass strategies, and sabotage probes against Galdra and child-project
  guards (commit-msg hooks, 4-zone container audit, DAG immutability, and
  install.sh). Use before any Minor/Major release seal or whenever modifying
  hooks, CI workflows, installers, or security invariants.
---

# Adversarial Docker Validation Skill — Red-Team Against the Happy Path

> Scope: Clean-room Tier-2 adversarial verification protocol (`Critic != Sec`) proving that mechanical guards resist active evasion and sabotage inside a disposable non-root Docker container (`agy-sandbox:trixie` or `debian:trixie-slim`), never relying on happy-path tests alone.

## 1. Core Principle — Never Certify on Happy-Path Alone

Passing unit tests and clean installations only proves that compliant inputs work. Before sealing any `vX.Y.Z` release or security-boundary change ($\Delta\Sigma \neq \varnothing$), operators MUST execute active red-team bypass probes inside a fresh, disposable, non-root Docker container with zero inherited host state.

## 2. Mandatory Adversarial Probe Suite (`scripts/test-adversarial-docker.sh`)

Every execution MUST prove fail-closed blocking (`exit 2` or non-zero rejection) across four attack classes:

1. **Commit-Hook Evasion Probes:**
   - *Empty-body header spoofing:* All 5 required headers present with zero substantive body text (`< 5` chars) MUST be rejected.
   - *Fake `Merge ` / `Revert ` prefix bypass:* Subject starting with `Merge ` without an actual `.git/MERGE_HEAD` MUST be rejected.
   - *Malformed DCO trailer:* `Signed-off-by: x` without `Name <email@domain>` MUST be rejected.
2. **Cross-Zone Format Smuggling Probes (`galdra audit`):**
   - YAML Backmatter injected into Civic root (`README.md`, `AGENTS.md`, `ARCHITECTURE.md`) MUST fail with `zone.civic_no_backmatter`.
   - Skill YAML frontmatter (`---`) injected into `docs/` or `stg-prx-graphs/` MUST fail with `zone.graph_no_frontmatter`.
   - Duplicate skill `name:` across `skills/*/SKILL.md` MUST fail with `skill.unique_name`.
   - Temporal `-stg`/`-prx`/`-crt` files smuggled into `docs/` or `skills/`, or standalone `-crt.md` in `stg-prx-graphs/`, MUST fail closed.
3. **DAG Immutability Sabotage Probes (`galdra dag check --staged`):**
   - Retroactive modification of any `mutability: sealed` or `mutability: frozen` artifact MUST fail with `err_dag_immutability_violation` (`exit 2`).
4. **Installer Fail-Closed & Zero-Residue Probes (`scripts/install.sh`):**
   - Missing or unreadable `--from-binary` target MUST fail closed (`exit 2`) with zero partial installation.
   - 2x installation MUST produce byte-identical `manifest.sha256` (`T(T(x)) == T(x)`), and `--uninstall` MUST leave strictly zero residual files.

## 3. Execution & Honest Reporting

Run the canonical suite from repository root:

```sh
./scripts/test-adversarial-docker.sh
```

If Docker is unavailable on the host, log `UNCERTIFIED: docker_absent` verbatim — never claim Tier-2 adversarial validation passed.
