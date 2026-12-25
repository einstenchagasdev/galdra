# Branch-Only Galdra Engineering, Personal Features Quarantine, and Anti-Dilution Guard

> Upward: `ARCHITECTURE.md` · Scope: normative workspace hygiene and OPSEC isolation decision enforcing Zero Local Harness Engineering (pure branch-only Galdra development), fail-closed `personal-features/` gitignore quarantine, and the static Anti-Dilution Guard (`internal/guard/antidilution.go`, `err_anti_dilution`) plus programmatic FSM verification (`internal/guard/fsm.go`).

- **Status:** Accepted
- **Date:** 2026-12-24
- **Decision Class:** Class 1 (Foundational Governance, OPSEC & Supply-Chain Boundary)
- **Named Decision Maker:** Staff Systems Architect (`einstenchagasdev`)
- **Authority:** Human Sovereign Signatory (`docs/axioms-graph/separation-of-powers.md`)

## Y-Statement Executive Summary

In the context of developing Galdra's CLI, skills, formal proofs, and harness adapters across multi-profile workstations and shared public Git repositories, facing recurring drift where direct edits to local harness installs (`~/.gemini/config/plugins/galdra/`), personal experiments, or silent test/proof dilutions could corrupt `main`, we decided for **Pure Branch-Only Galdra Engineering paired with Fail-Closed `personal-features/` OPSEC Quarantine, Static Anti-Dilution (`internal/guard/antidilution.go`), and Programmatic Odometer/Receipt FSM Enforcement (`internal/guard/fsm.go`)** and neglected both direct local harness patching ($H_0$) and soft `.gitignore`-only conventions, to guarantee reproducible `Repo == Installed Harness` parity and zero silent verification dilution, accepting that every legitimate Galdra change traverses a Git branch and pre-commit guard before reaching local harnesses.

## Context & Drivers

- `[OBSERVED]` OpenSSF repository hygiene guidance establishes that `.gitignore` alone is strictly a convenience filter that cannot prevent `git add --force` leaks and must be paired with automated pre-commit and CI scanners.
- `[OBSERVED]` Direct edits to installed local harness directories (`~/.gemini/config/plugins/galdra/`, `~/.agy-profiles/*`) create irreproducible workstation states that break `Local == CI` parity and vanish on `galdra update`.
- `[OBSERVED]` Anthropic's Rattle assumption-ledger threat model demonstrates that LLM-assisted loops can silently dilute verification by inserting proof bypasses (`sorry`, `admit`, `axiom`), CI skip flags (`continue-on-error: true`, `--no-verify`, `//nolint`), or deleting `TestXxx` functions.
- `[OBSERVED]` Leslie Lamport (*Specifying Systems*, 2002) establishes that release state machines require mechanical inductive invariants rather than manual tracking; enforcing 4-part SemVer odometer, `stg -> prx` SHA-256 binding, and `release/*` per-commit bounds programmatically eliminates manual calculation drift.
- **Ranked Drivers:** (1) Zero divergence between Git-versioned Galdra and local harnesses; (2) Fail-closed OPSEC quarantine for `personal-features/`; (3) Zero-token mechanical anti-dilution and FSM enforcement.

## Considered Options & Null Hypothesis Defeat

- **H0 (Status Quo — Ad-Hoc Local Harness Edits + Manual FSM Audits + `.gitignore`-Only Hygiene):** Good: fast one-off local tweaks. Bad: breeds local harness drift, allows `git add -f personal-features/*` leaks, misses silent test/proof dilution, and burdens operators with manual odometer/SHA-256 checks. Defeated by OPSEC and verification soundness.
- **Option 1 (`.gitignore` Entry + Prose Rules in `AGENTS.md` Only):** Good: zero Go code added. Bad: unenforceable at Git/CI boundaries; fails against forced adds, proof `sorry` injection, CI `continue-on-error: true`, or orphan `-prx.md` receipts.
- **Option 2 (Chosen — Branch-Only Galdra Engineering + `personal-features/` OPSEC Guard + `internal/guard/antidilution.go` + `internal/guard/fsm.go`):** Good: quarantines `personal-features/` in `.gitignore` and `isOPSECPrivatePath` (`exit 2`, `err_opsec_leak`), blocks Lean bypasses / CI-hook-Go bypasses / silent Go test deletion (`exit 2`, `err_anti_dilution`), verifies `stg -> prx` SHA-256 and monotonic attempts (`1..3`) plus per-commit bounds on `release/*` accumulation branches, and certifies core FSM laws in Lean 4.37.1. Bad: adds a branch cycle for every Galdra change and requires clean test refactoring discipline.

## Decision Outcome & Optional Topological Delta

We will adopt **Branch-Only Galdra Engineering, `personal-features/` Quarantine, Static Anti-Dilution (`P-18`), and Programmatic FSM Verification** across `.gitignore`, `AGENTS.md`, `internal/guard`, `proofs/`, and CI Security Gate surfaces. Agents MUST NOT mutate installed local harness directories during Galdra development; all changes live strictly on Git branches. Personal extensions live strictly inside git-ignored `personal-features/`. `internal/guard` MUST fail closed (`exit 2`) on `personal-features/` leaks, Lean/CI/test dilution, or broken `stg -> prx` dyads.

```text
galdra/
├── .gitignore                        # [M] Quarantine /personal-features/
├── .github/{workflows/ci.yml,CODEOWNERS} # [M] Add internal/guard/ and proofs/ to DeltaSigma
├── internal/guard/
│   ├── antidilution.go               # [A] P-18 static anti-dilution sensor (err_anti_dilution)
│   ├── fsm.go                        # [A] Odometer, stg->prx SHA-256, and Phi(x) hysteresis FSM
│   └── guard.go                      # [M] OPSEC personal-features/ + P-18 + FSM wiring
└── proofs/JudiciaryAndModularity.lean # [M] Theorems 6-8 (odometer & Phi hysteresis, 0 sorryAx)
```

## Consequences, Negative Limits & Security Surface Delta

- **Positive:** Eliminates local-vs-repo harness drift permanently; blocks `git add -f personal-features/` and proof/CI/test dilution at `0` LLM tokens; mechanizes `stg -> prx` and `release/*` per-commit bounds verification.
- **Negative Limits:** Legitimate mass test refactors that rename tests across files without matching names must keep net per-file test count non-decreasing; `release/*` accumulation branches still enforce `<= 10` semantic files and `<= 400` SLOC on every individual commit.
- **Security Surface Delta:** `Positive Hardening (OPSEC + Anti-Dilution + DeltaSigma Expansion)`. Narrows trust boundaries by adding deterministic `exit 2` fail-closed guards, expanding `CODEOWNERS`/`SENSITIVE_RE` to `internal/guard/` and `proofs/`, and replacing `mktemp -u` in `scripts/install.sh`.

## Confirmation, Reversal Path & Review Trigger

- **Confirmation:** Verified by `internal/guard/antidilution_test.go`, `internal/guard/fsm_test.go`, `TestReleaseBranchPerCommitBoundsVsFeatureRangeBounds`, `lean proofs/JudiciaryAndModularity.lean` (8/8 theorems, zero `sorryAx`), `actionlint`, `zizmor --persona=pedantic --no-ignores`, and 18/18 clean-room Docker probes in `scripts/test-adversarial-docker.sh`.
- **Reversal Path:** Supersede this ADR via signed PR and remove the corresponding sensors from `internal/guard/`.
- **Review Trigger:** Re-evaluate if Galdra adopts a formal versioned third-party extension API superseding `personal-features/` or if static anti-dilution FPR exceeds `1%` across `.d` slices.

## Causal Graph Links

- **Upward Architecture:** `ARCHITECTURE.md`, `docs/axioms-graph/separation-of-powers.md`
- **Governed Specs & Skills:** `docs/spec-graph/cli-and-errors.md`, `docs/spec-graph/distribution-and-ci.md`, `AGENTS.md`
- **Sibling ADRs (zero silent contradiction verified):** Complements `docs/adr-graph/0001-unified-root-topology.md`, `docs/adr-graph/empirical-pr-bounds-and-mechanical-exceptions.md`, and `docs/adr-graph/judiciary-seal-integrity-and-remote-only-uncertified.md`.

<!-- meta:start -->
```yaml
id: GALDRA-ADR-BRANCH-ONLY-AND-PERSONAL-ISOLATION
title: "Branch-Only Galdra Engineering, Personal Features Quarantine, and Anti-Dilution Guard"
node_type: adr
layer: infometria
mutability: living
domain: galdra
created_at_utc: 2026-12-24T12:55:00Z
updated_at_utc: 2026-12-24T12:55:00Z
governed_by:
  - "ARCHITECTURE.md"
  - "docs/axioms-graph/separation-of-powers.md"
  - "docs/adr-graph/0001-unified-root-topology.md"
status: active
```
<!-- meta:end -->
