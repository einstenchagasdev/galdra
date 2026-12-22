# ADR 0002: Minimal Cohesive Dependency Closure and Annotated PR Blast-Radius Tree

- **Status:** Accepted
- **Date:** 2026-12-22
- **Owner:** Staff Systems Architect (`einstenchagasdev`)
- **Decision Class:** Class 2 (Reversible Governance & Tooling Standard)
- **Scope:** Pull Request sizing, Odometer slice decomposition, and `galdra pr preview` output across `galdra` and child repositories
- **Authority:** Human Sovereign Signatory (`docs/axioms-graph/separation-of-powers.md`)

## Y-Statement Executive Summary

In the context of Galdra's Odometer Pull Request workflow, facing multi-problem 40+ file Pull Requests and bare unannotated diff listings that erode human review awareness, we decided for **Minimal Cohesive Dependency Closure (`1 PR = 1 resolved problem`) paired with an Annotated PR Blast-Radius Tree in `galdra pr preview`** and neglected strict single-file-per-PR and unbounded phase-level mega-PRs, to achieve rapid, high-confidence human review with green CI on every commit, accepting more frequent sequential Pull Requests across multi-domain goals.

## Context & Drivers

- `[OBSERVED]` During `G-03` (`v1.2.0`), `PR #3` bundled 43 files mixing an independent PR visualization feature with archived foundation packages (`internal/gh/`, `internal/draft/`, `internal/md/`) that had zero active callers in that slice.
- `[OBSERVED]` Empirical industry guidance (Google Engineering Practices for small changelists) shows review defect detection peaks when each Pull Request encapsulates one cohesive problem with minimal surface area.
- `[AUTHORIAL]` A Pull Request should act as an auditable snapshot of one resolved problem, where the reviewer inspects both the exact directory footprint and a single-line purpose comment for every changed file.
- **Ranked Drivers:** (1) Human review comprehension and sovereignty; (2) Green compilation and CI on every commit; (3) Zero speculative dead code.

## Considered Options & Null Hypothesis Defeat

- **H0 (Status Quo — Unbounded Phase Mega-PRs):** Good: fewer PR ceremonies. Bad: mixes unrelated problems, obscures failure isolation, and forces rubber-stamp reviews. Defeated by `PR #3` (43 files).
- **Option 1 (Strict Single-File-Per-PR):** Good: smallest possible diff. Bad: breaks statically typed Go compilation whenever file A imports file B, violating green-CI-per-commit.
- **Option 2 (Chosen — Minimal Cohesive Dependency Closure + Annotated Blast-Radius Tree):** Good: smallest indivisible dependency closure that compiles and passes CI, paired with automatic per-file purpose annotations in `galdra pr preview`. Bad: splits multi-domain restorations into sequential Odometer PR slices (`1.2.0.1`..`1.2.0.5`).

## Decision Outcome & Optional Topological Delta

We will adopt **Minimal Cohesive Dependency Closure (`1 PR = 1 resolved problem`)** and enforce an **Annotated Blast-Radius Tree** inside `internal/pr/tree.go` and `internal/pr/preview.go`. No file or package enters a Pull Request speculatively before its direct consumer exists in the same slice. Both `.githooks/pre-commit` (`--staged`) and `.github/workflows/ci.yml` (`--format github-summary`) invoke `galdra pr preview` automatically so every commit and Pull Request displays `[A]`/`[M]`/`[D]`/`[R]` markers plus a deterministic `# <purpose>` comment extracted from each file header.

## Consequences, Negative Limits & Security Surface Delta

- **Positive:** Reviewers verify scope containment, zone isolation, and file intent in seconds; CI remains green on every commit; dead speculative code cannot sneak into `main`.
- **Negative Limits:** Multi-domain goals require disciplined sequential PR slicing rather than single-shot merges; files lacking clear top-level headers fall back to basename-derived annotations until documented.
- **Security Surface Delta (`DeltaSigma`):** Read-only Git diff parsing (`git diff --name-status -z`) and bounded single-line header reads introduce zero network I/O, zero write surfaces, and zero third-party dependencies.

## Confirmation, Reversal Path & Review Trigger

- **Confirmation:** `internal/pr/tree_test.go` verifies deterministic sorting, rename handling, and comment extraction; `galdra ci` (`8/8`) and GitHub Actions `Verify` + `Security Gate` run on every PR.
- **Reversal Path:** Revert `internal/pr/tree.go` and its call site in `internal/pr/preview.go`; no other CLI domain depends on the tree renderer.
- **Review Trigger:** Re-evaluate if a repository's single-PR diff routinely exceeds 100 changed files and requires collapsible directory depth thresholds.

## Causal Graph Links

- Governed by `docs/axioms-graph/separation-of-powers.md` and `stg-prx-graphs/goals.md`.
- Paired with `docs/adr-graph/0003-anti-code-vulgarization-and-pragmatic-math.md` and `docs/spec-graph/distribution-and-ci.md`.

<!-- meta:start -->
```yaml
id: GALDRA-ADR-0002
title: "ADR 0002: Minimal Cohesive Dependency Closure and Annotated PR Blast-Radius Tree"
node_type: adr
layer: infometria
mutability: living
domain: galdra
created_at_utc: 2026-12-22T00:40:00Z
updated_at_utc: 2026-12-22T00:40:00Z
governed_by:
  - "docs/axioms-graph/separation-of-powers.md"
status: active
```
<!-- meta:end -->
