# Pre-Main Reversible DAG Control and 2D Product Odometer

> Upward: `ARCHITECTURE.md` · Scope: Staff-grade Git DAG control laws proving zero irreversible errors prior to `main` promotion via guarded pruning/re-anchoring, coupled with strict 2D `(c, d)` odometer increments for `.c` modifications and `.d` additions.

Date: 2026-12-25 | Status: Accepted

## 1. Y-Statement Executive Summary

In the context of multi-commit accumulation on an unmerged intermediate branch (`release/a.b`) and external open-source repository DAGs governed by Galdra, facing both coordinate drift (`.c` modification subbranches erroneously incrementing `.d`) and fear of unrecoverable history errors prior to merge, we will adopt **a Guarded Pre-Main Reversible DAG Pruning Law (`galdra dag prune`) coupled with a Mechanical 2D Product Odometer (`step_c` increments `c`, `step_d` increments `d`)** and neglect both locked-`c` pre-seal numbering ($H_0$) and unguarded manual `git reset --hard` rewrites, to guarantee strict algebraic fidelity between operation type and coordinate while proving zero irreversible errors exist before `main`, accepting explicit backup refs before every pre-main prune.

## 2. Context & Drivers

- `[OBSERVED]` Modern DAG version-control architectures (`Jujutsu` `jj abandon` / `jj op undo` and Meta `Sapling` `sl hide`) distinguish strictly between **immutable trunk commits** (already promoted to `main`) and **mutable pre-trunk commits**, proving that pre-main DAG pruning and re-anchoring are completely reversible when every graph mutation snapshots its prior state before modifying branch refs.
- `[OBSERVED]` Galdra previously locked `(a, b, c)` during `release/a.b` construction so `.c` modification subbranches (`sub/release-1.2/c/...`) still incremented the fourth digit `d` (`1.2.0.30..33`), creating a semantic mismatch where the branch declared `.c` while the coordinate reported `c = 0`.
- `[OBSERVED]` Probabilistic Contingency Chains (`PCC`) and ACGRF prove that clean DAG maintenance requires preserving Ring-3 fail-closed backup anchors while pruning or re-anchoring unmerged vertical branches via strict rank-preserving transitions.
- **Ranked Drivers:** (1) Zero irreversible errors for Staff engineers on unmerged pre-main DAGs; (2) Exact 1:1 bijection between operation type (`.c` modification vs. `.d` addition) and odometer digit (`c` vs. `d`); (3) Absolute immutability of promoted `main` commits (`exit 2` fail-closed on any attempt to prune trunk).
- **Decision Class:** `type_2_high_cost` (alters odometer FSM, Lean 4 theorems, and adds guarded DAG pruning CLI surface).
- **Named Decision Maker:** Staff Systems Architect (`einstenchagasdev`).

## 3. Considered Options & Null Hypothesis Defeat

- **H0 (Status Quo — Locked `c` Pre-Seal and Manual Ad-Hoc Git Resets):**
  - *Good, because* it preserves the original v1.0 1D `.d` counter without editing `fsm.go`.
  - *Bad, because* `.c` modification subbranches display `c = 0` while advancing `d`, and ad-hoc manual `git reset` commands risk losing unreferenced commits or accidentally targeting `main`. Defeated by algebraic honesty and reversibility drivers.
- **Option 1 (Drop `.c`/`.d` Subbranch Typing on Intermediate Branches):**
  - *Good, because* it eliminates the coordinate mismatch by treating every pre-main commit identically.
  - *Bad, because* it destroys Operation Purity (`modification` vs. `addition`) and weakens bisection visibility between new surfaces and surgical defect contractions.
- **Option 2 (Chosen — 2D Product Odometer `(c, d)` + Guarded `galdra dag prune`):**
  - *Good, because* `.d` addition strictly maps `(a, b, c, d) -> (a, b, c, d + 1)` and `.c` modification strictly maps `(a, b, c, d) -> (a, b, c + 1, d)` with strict $L_1$ monotonicity `c + d` increasing by `+1` per slice; simultaneously, `galdra dag prune` verifies the target branch is NOT `main`/`master` and target commits are NOT ancestors of `origin/main`, writes an atomic backup ref `refs/galdra-backup/<slug>-<ts>` before resetting or deleting the unmerged branch, and proves reversibility via ref restoration.
  - *Bad, because* teams must understand that pre-main `c` counts modification slices before `seal(a, b, c, d) -> (a, b, c, 0)` (or `(a, b, 0, 0)` when explicitly sealing a fresh Minor).

## 4. Decision Outcome & Optional Topological Delta

We will adopt **the 2D Product Odometer `(c, d)` and Guarded Pre-Main Reversible DAG Pruning (`galdra dag prune`)** across `internal/guard`, `internal/cli`, `proofs/JudiciaryAndModularity.lean`, and delivery/odometer skills. The tie-breaking driver is enforcing fail-closed immutability on `main` while giving Staff engineers deterministic, zero-loss control to prune, restart, or re-anchor any pre-main branch or external repository DAG.

```text
internal/guard/
├── fsm.go         # [M] OdometerStepC (c+1, d fixed) + subbranch coord/op coupling
├── prune.go       # [A] Fail-closed pre-main prune/reset with atomic refs/galdra-backup/*
└── prune_test.go  # [A] Positive pre-main prune+restore & negative main-immutability tests
proofs/
└── JudiciaryAndModularity.lean # [M] odometer_step_c_preserves_abd + L1 monotonicity
```

## 5. Consequences, Negative Limits & Security Surface Delta

- **Positive:** Eliminates `.c`/`.d` coordinate contradictions; gives every Staff operator a deterministic, reversible pre-main reset/prune command backed by `refs/galdra-backup/*`; works identically on external open-source Git DAGs.
- **Negative Limits:** Backup refs accumulate locally until explicitly expired; pruning a branch already pushed to a shared remote still requires explicit human authorization before any remote ref update.
- **Security Surface Delta:** `Positive Hardening (Trunk Immutability Guard)`. `galdra dag prune` refuses (`exit 2`, `err_dag_immutability_violation`) any prune targeting `main`/`master` or any commit already reachable from `origin/main`.

## 6. Confirmation, Reversal Path & Review Trigger

- **Confirmation:** Verified by `internal/guard/fsm_test.go`, `internal/guard/prune_test.go`, Lean 4.37.1 theorems `odometer_step_c_preserves_abd` and `odometer_l1_strict_monotonic` (`0 sorryAx`), clean-room Docker Probes, and external OSS repo DAG tests (`scripts/test-user-side-external-dag-docker.sh`).
- **Reversal Path:** Restore any pruned branch directly from its recorded `refs/galdra-backup/*` SHA; supersede this ADR to revert to locked-`c` numbering if needed.
- **Review Trigger:** Re-evaluate if multi-developer shared intermediate branches exhibit ref-rewrite contention requiring server-side merge queues instead of local re-anchoring.

## 7. Causal Graph Links

- **Upward Architecture:** `ARCHITECTURE.md`
- **Governed Specs & Skills:** `docs/spec-graph/cli-and-errors.md`, `skills/engagement/stg/goals/SKILL.md`, `skills/engagement/prx/patch/SKILL.md`, `skills/delivery/pr-and-dag/SKILL.md`
- **Sibling ADRs:** Complements `docs/adr-graph/unabbreviated-trees-operation-purity-and-subbranch-dag.md` and `docs/adr-graph/semantic-conservation-pr-as-approval-and-stale-base.md`.

<!-- meta:start -->
```yaml
id: GALDRA-ADR-PREMAIN-REVERSIBLE-DAG-AND-2D-ODOMETER
title: "Pre-Main Reversible DAG Control and 2D Product Odometer"
node_type: adr
layer: infometria
mutability: living
domain: galdra
created_at_utc: 2026-12-25T05:15:00Z
updated_at_utc: 2026-12-25T05:15:00Z
governed_by:
  - "ARCHITECTURE.md"
  - "docs/axioms-graph/separation-of-powers.md"
  - "docs/adr-graph/unabbreviated-trees-operation-purity-and-subbranch-dag.md"
status: active
```
<!-- meta:end -->
