# ADR 0003: Anti-Code-Vulgarization, Categorical Packaging, and Pragmatic Mathematical Precision

- **Status:** Accepted
- **Date:** 2026-12-22
- **Owner:** Staff Systems Architect (`einstenchagasdev`)
- **Decision Class:** Class 1 (Foundational Engineering & Epistemic Standard)
- **Scope:** Algorithmic reuse, Go `internal/` package taxonomy, mathematical verification rigor, and epistemic labeling across `galdra`
- **Authority:** Human Sovereign Signatory (`docs/axioms-graph/meta-engineering-manifesto.md`)

## Y-Statement Executive Summary

In the context of the agentic software era where low-cost code generation encourages disposable boilerplate, flat package sprawl, and ungrounded prompting, we decided for **Invariant-First Algorithmic Reuse, a 12-Package Categorical Grouping Threshold in `internal/`, Pragmatic Minimum Mathematical Precision (with optional Lean 4 verification on VPS), and Strict Empirical-vs-Authorial Epistemic Tagging** and neglected permissive prompt-driven sprawl and mandatory theorem proving on every commit, to preserve structural longevity and falsifiable correctness, accepting deliberate packaging refactors when `internal/` exceeds 12 packages.

## Context & Drivers

- `[OBSERVED]` Agentic workflows make generating code cheap, creating **code vulgarization**: duplicated logic across commands, flat directories with dozens of unrelated packages, and hidden state-transition bugs.
- `[OBSERVED]` Galdra's Markdown substrate (`internal/md/`) proves that isolating a single reusable invariant (deterministic project resolution and phase checks) serves `rec`, `hrc`, and `eng` without duplication.
- `[OBSERVED]` Computing descends directly from George Boole's algebra of distinction (1854), Tarski's Object-Language vs. Metalanguage hierarchy (1933), Shannon information theory (1948), finite state machines ($M = (Q, \Sigma, \delta, q_0)$), and established architectural modularity theory: Parnas (1972) *Information Hiding*, Steward (1981) & Baldwin–Clark (2000) *Design Structure Matrices (DSM)*, MacCormack, Rusnak & Baldwin (2006) *Propagation Cost*, and Robert C. Martin package Instability ($I = C_e / (C_a + C_e)$).
- `[AUTHORIAL]` Code shapes technological reality and deserves craft; mathematics must serve pragmatically to validate, falsify, or diagnose system logic without speculative fantasy, while clearly separating `[EMPIRICAL]` facts from `[AUTHORIAL HYPOTHESIS]`.
- **Ranked Drivers:** (1) Invariant reuse over copy-paste; (2) Navigational clarity in `internal/`; (3) Falsifiable mathematical rigor without delivery paralysis.

## Considered Options & Null Hypothesis Defeat

- **H0 (Status Quo — Permissive Flat Sprawl & Ad-Hoc Prompting):** Good: zero upfront design friction. Bad: accelerates entropy, duplicated parsing logic, and unverified state transitions. Defeated by maintenance cost and error escalation.
- **Option 1 (Mandatory Lean 4 Formal Proofs on Every Commit):** Good: maximal mathematical certainty. Bad: stalls daily CLI iteration where Go unit/race tests and lightweight FSM invariants already catch defects cheaply.
- **Option 2 (Chosen — Invariant Reuse + >12 Categorical Threshold + Pragmatic Math & Optional Lean 4 + Epistemic Tagging):** Good: balances fast Go delivery with reusable invariants, clean package categories, falsifiable FSM/order math, optional Lean 4 (`v4.37.1` on VPS), and strict epistemic honesty. Bad: requires planned categorization once `internal/` crosses 12 packages.

## Decision Outcome & Optional Topological Delta

We will adopt four anti-vulgarization rules across Galdra: (1) isolate shared invariants by Parnas *Information Hiding* (splitting ambiguous bags like `internal/dag/` into single-secret packages `internal/gitx/` and `internal/guard/`, plus `internal/md/`) and verify acyclicity and DSM Propagation Cost mechanically via `internal/guard/archmath.go` inside `galdra audit`; (2) group `internal/` into explicit domain categories (`control/`, `pipeline/`, `substrate/`) whenever flat packages exceed 12; (3) declare explicit finite state machines, order relations, and invariants for every stateful mechanism, keeping Lean 4 (`v4.37.1` on the Linux VPS compute host) available for high-stakes formal proofs; and (4) tag every foundational axiom or paper with explicit `[EMPIRICAL]` versus `[AUTHORIAL HYPOTHESIS]` boundaries and enforce an **Epistemic Capture Trigger** (immediately persisting verified primary-source foundations discovered during engineering debates into `docs/adr-graph/` or private backlog instead of leaving them solely in ephemeral chat context).

## Consequences, Negative Limits & Security Surface Delta

- **Positive:** Compact, reusable Go core; clear package boundaries as the system scales; falsifiable state logic; honest epistemic separation in all canonical papers.
- **Negative Limits:** Crossing 12 packages in `internal/` triggers a deliberate categorization PR; Lean 4 runs natively on the x86_64 Linux VPS (`graphs`) rather than Android Termux (Bionic `aarch64` lacks native `elan` packages without `proot-distro`).
- **Security Surface Delta (`DeltaSigma`):** Zero third-party Go dependencies added; Lean 4 stays strictly out of the runtime binary and CI critical path unless explicitly invoked for offline formal proofs.

## Confirmation, Reversal Path & Review Trigger

- **Confirmation:** `galdra audit` enforces 4-zone Infometry compliance; `go.mod` verifies zero external deps; `lean --version` verifies VPS formal-verification readiness; Uranus Gate C audits all ADRs.
- **Reversal Path:** Categorical packaging or optional Lean 4 usage can be adjusted via a superseding ADR without breaking any published CLI contract.
- **Review Trigger:** Trigger categorical packaging PR immediately when `find internal -maxdepth 1 -mindepth 1 -type d` exceeds 12 directories.

## Causal Graph Links

- Grounded in `docs/axioms-graph/meta-engineering-manifesto.md` and `docs/axioms-graph/informational-metalanguage-boole-to-fsm.md`.
- Paired with `docs/adr-graph/0002-pr-minimal-dependency-closure-and-blast-radius.md` and `docs/adr-graph/0001-unified-root-topology.md`.

<!-- meta:start -->
```yaml
id: GALDRA-ADR-0003
title: "ADR 0003: Anti-Code-Vulgarization, Categorical Packaging, and Pragmatic Mathematical Precision"
node_type: adr
layer: infometria
mutability: living
domain: galdra
created_at_utc: 2026-12-22T00:40:00Z
updated_at_utc: 2026-12-23T19:40:00Z
governed_by:
  - "docs/axioms-graph/meta-engineering-manifesto.md"
  - "docs/axioms-graph/informational-metalanguage-boole-to-fsm.md"
status: active
```
<!-- meta:end -->
