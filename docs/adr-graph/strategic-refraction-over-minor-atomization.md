# Strategic Refraction over Minor Atomization

> Upward: `ARCHITECTURE.md` · Scope: normative decomposition standard governing how frozen Minor contracts (`a.b-stg.md`) decompose into orthogonal execution slices (`a.b.c.d-stg.md` / `a.b.c.d-prx.md`).

- **Status:** Accepted
- **Date:** 2026-12-22
- **Decision Class:** Class 2 (Reversible Governance & Decomposition Standard)
- **Named Decision Maker:** Staff Systems Architect (`einstenchagasdev`)
- **Authority:** Human Sovereign Signatory (`docs/axioms-graph/separation-of-powers.md`)

## Y-Statement Executive Summary

In the context of decomposing frozen Minor capability contracts (`a.b-stg.md`) into Pull Request execution slices (`a.b.c.d-stg.md`), facing hidden cross-slice coupling and merge friction caused by arbitrary size-based ticket splitting, we decided for **Strategic Refraction** (decomposing intent into orthogonal, causally ordered spectral bands $M = \sum c_i e_i$ validated by conservation of intent) and neglected ad-hoc Minor atomization ($H_0$) and monolithic Minor execution, to achieve independent bisection, disjoint `write_scope` boundaries, and lossless merge reintegration, accepting higher upfront boundary-design effort and over-engineering risk on trivial single-slice changes.

## Context & Drivers

- `[OBSERVED]` Treating Minor decomposition as generic "atomization" encourages slicing work by arbitrary line count or ticket size, which obscures causal precedence, leaks cross-cutting dependencies across slices, and creates merge-time integration friction.
- `[OBSERVED]` During Galdra `v1.2`, separating governance contracts, pure 0-I/O cores (`internal/interpreter`), substrate adapters (`internal/engine`), and CLI/CI surfaces into distinct PR slices yielded faster `go test -race` bisection and cleaner Read-Only Critic audits.
- `[AUTHORIAL]` A Minor contract behaves as a single beam of architectural intent; passing it through a prism of explicit constraints separates orthogonal responsibilities without fragmenting causal direction.
- **Ranked Drivers:** (1) Lossless conservation of Minor intent upon reintegration; (2) Independent bisection and disjoint `write_scope` testability; (3) Predictable causal ordering across sequential Pull Requests.

## Considered Options & Null Hypothesis Defeat

- **H0 (Status Quo — Minor Atomization by Size/Ad-Hoc Heuristics):** Good: fast initial ticket creation with low upfront modeling. Bad: produces homogeneous fragments that hide transversal coupling, lose causal direction, and fail noisily during merge reintegration. Defeated by merge-friction and cross-slice coupling evidence.
- **Option 1 (Monolithic Minor Execution Without Decomposition):** Good: zero inter-slice handoff overhead and no artificial boundaries. Bad: creates oversized PRs that defeat `git bisect`, obscure review blast radius, and violate ADR 0002 Minimal Cohesive Dependency Closure.
- **Option 2 (Chosen — Strategic Refraction by Orthogonality & Causal Precedence):** Good: decomposes intent along orthogonal architectural bands ($M = \sum c_i e_i$ — contract/spec, pure 0-I/O core, substrate adapter, CLI/CI) with strict causal ordering and verifiable intent conservation. Bad: demands upfront architectural effort before coding and can feel heavyweight on trivial single-slice changes.

## Decision Outcome & Optional Topological Delta

We will adopt **Strategic Refraction** as Galdra's normative standard for decomposing Minor contracts (`a.b-stg.md`) into execution slices (`a.b.c.d-stg.md` / `a.b.c.d-prx.md`), retiring "Minor atomization" from new specifications. A Minor contract passes through a three-constraint architectural prism—independent bisection/testability, epistemic `write_scope` orthogonality, and causal precedence—yielding orthogonal components ($M = \sum c_i e_i$) where each slice owns a non-overlapping responsibility band (for example: normative spec/contract, pure 0-I/O core, substrate adapter, or CLI/CI surface). **Validation Criterion (Reversibility / Conservation of Intent):** a refraction is valid if and only if composing all CI-approved, merged slices reconstructs the original Minor intent completely with zero semantic loss and zero residual coupling.

## Consequences, Negative Limits & Security Surface Delta

- **Positive:** Every slice compiles, tests, and bisects independently; Read-Only Critics audit clean non-overlapping `write_scope` boundaries; merged slices recombine into the full Minor intent predictably.
- **Negative Limits:** Architects pay an upfront cognitive cost to identify orthogonal boundaries before writing code; applying full multi-band refraction to trivial single-slice changes risks unnecessary over-engineering (single-slice Minors bypass multi-band splitting).
- **Security Surface Delta (ΔΣ):** `N/A — No Trust Boundary Delta` (governs decomposition methodology and contract structure without altering runtime permissions, network surfaces, or cryptographic boundaries).

## Confirmation, Reversal Path & Review Trigger

- **Confirmation:** Enforce structural compliance via `galdra audit .` (including DSM architectural math in `internal/guard/archmath.go`), empirically grounded PR bounds (`<= 10` semantic code files, `<= 400` semantic production LOC, and explicit Google LSC / Lean 4 exceptions per `docs/adr-graph/empirical-pr-bounds-and-mechanical-exceptions.md`) mechanically enforced in `internal/guard/guard.go` (`err_blast_radius_exceeded`) and surfaced by `galdra pr preview`, disjoint `write_scope` checks in frozen `a.b.c.d-stg.md` contracts, and Read-Only Critic audits in `a.b.c.d-prx.md`.
- **Reversal Path:** Supersede this ADR with a successor ADR restoring an alternative decomposition model; no runtime Go binary code depends on this terminology.
- **Review Trigger:** Re-evaluate if two consecutive Minors suffer repeated cross-slice merge conflicts despite declaring disjoint `write_scope` bands.

## Causal Graph Links

- **Upward Architecture:** `ARCHITECTURE.md`
- **Governed Skills & Sensors:** `skills/engagement/stg/minor/SKILL.md`, `skills/engagement/prx/development/SKILL.md`, `internal/guard/guard.go`, `internal/pr/preview.go`
- **Sibling ADRs (zero silent contradiction verified):** `docs/adr-graph/0001-unified-root-topology.md`, `docs/adr-graph/0002-pr-minimal-dependency-closure-and-blast-radius.md` (complementary Minimal Cohesive Dependency Closure per PR), and `docs/adr-graph/0003-anti-code-vulgarization-and-pragmatic-math.md` (complementary invariant isolation and pragmatic math).

<!-- meta:start -->
```yaml
id: GALDRA-ADR-STRATEGIC-REFRACTION
title: "Strategic Refraction over Minor Atomization"
node_type: adr
layer: infometria
mutability: living
domain: galdra
created_at_utc: 2026-12-22T04:47:00Z
updated_at_utc: 2026-12-23T19:40:00Z
governed_by:
  - "ARCHITECTURE.md"
  - "skills/engagement/stg/minor/SKILL.md"
  - "docs/adr-graph/0002-pr-minimal-dependency-closure-and-blast-radius.md"
status: active
```
<!-- meta:end -->
