# Empirical PR Bounds, Typed Mechanical Exceptions, and Coupled-Problem Summation

> Upward: `ARCHITECTURE.md` · Scope: normative Pull Request sizing standard for Power 2 Execution/Delivery replacing the uncalibrated `W(Delta) <= 16` file-count shell with empirically grounded SmartBear/Google bounds, explicit typed exceptions (Google LSC mechanical refactors and Lean 4 proofs), and the Coupled-Problem Summation rule.

- **Status:** Accepted
- **Date:** 2026-12-23
- **Decision Class:** Class 2 (Reversible Governance & Sensor Standard)
- **Named Decision Maker:** Staff Systems Architect (`einstenchagasdev`)
- **Authority:** Human Sovereign Signatory (`docs/axioms-graph/separation-of-powers.md`)

## Y-Statement Executive Summary

In the context of governing Pull Request size and blast radius in `internal/guard/guard.go` and `internal/pr/preview.go`, facing an uncalibrated `W(Delta) <= 16` file-count heuristic that silently passed 500+ LOC single-file monoliths while blocking compiler-verified mechanical package renames, we decided for **Empirically Grounded Dual Bounds (`<= 10` semantic code files and `<= 400` semantic production LOC) with Explicit Typed Exceptions (Google LSC mechanical refactors and Lean 4 formal proofs) plus Coupled-Problem Summation** and neglected both the arbitrary `W <= 16` shell ($H_0$) and unbounded PR sizes, to align review limits directly with peer-reviewed defect-detection data while permitting clean mechanical refactors without smuggling, accepting unified-diff inspection overhead inside `EvaluatePRBounds`.

## Context & Drivers

- `[OBSERVED]` The Cisco/SmartBear industrial study (2,500 reviews, 3.2M LOC) established that defect-detection effectiveness peaks under 200–400 LOC and degrades steeply above 400 LOC due to cognitive fatigue ("LGTM" rubber-stamping).
- `[OBSERVED]` Google empirical code-review data (Sadowski et al., ICSE 2018) found that roughly 90% of successful code reviews modify fewer than 10 files, and Microsoft Research (Bacchelli, Bird & Rigby) showed useful comment density falls inversely with file sprawl.
- `[OBSERVED]` Google's Large-Scale Change (LSC / Rosie) practice and Palantir's `policy-bot` conditional predicate gates treat purely mechanical, compiler-verified transformations (such as package renames and import rewrites) as an explicit, auditable exception class rather than applying a blind file ceiling.
- `[OBSERVED]` The prior `W(Delta) = 2|A| + 1|M/D/R| <= 16` rule lacked empirical proof for the constant `16`, allowed a single 2,000-LOC Go file (`W=1/16`) to pass unchecked, and carried zero typed exceptions.
- `[AUTHORIAL]` Separate orthogonal problems belong in separate PRs, whereas causally coupled problems whose modifications directly interact inside the same governance core should be summed into one cohesive problem-resolution snapshot to prevent fragmentation and procrastination.
- **Ranked Drivers:** (1) Basal empirical grounding over uncalibrated magic constants; (2) Zero blind spot for single-file logic monoliths; (3) Explicit, non-smugglable typed exceptions for mechanical refactors and kernel-checked formal proofs.

## Considered Options & Null Hypothesis Defeat

- **H0 (Status Quo — Uncalibrated Weighted File Cap `W(Delta) <= 16` Without Exceptions):** Good: trivial arithmetic on `git diff --name-status`. Bad: zero statistical provenance for `16` or `2:1`, blind to single-file 400+ LOC monoliths, and blocks safe compiler-verified package renames. Defeated by SmartBear/Google empirical data and anti-shell audit.
- **Option 1 (Hard Unexcepted Cap on Raw File Count + Raw LOC Including Tests & Refactors):** Good: catches large single-file diffs. Bad: penalizes writing thorough `*_test.go` regression suites (perverse Goodhart incentive) and blocks pure `git mv` package splits even when verified by `go build`.
- **Option 2 (Chosen — SmartBear `<= 400` Semantic Production LOC + Google `<= 10` Semantic Code Files + Typed Exceptions):** Good: enforces peer-reviewed review bounds on production logic, rewards thorough testing (`*_test.go` tracked transparently without punitive cap), exempts verified mechanical Go renames/import rewrites (`google_lsc_mechanical_refactor`) via unified-diff anti-smuggling inspection and kernel-checked Lean 4 proofs (`lean4_machine_checked_proof`), and surfaces every bucket transparently in `galdra pr preview`. Bad: slightly more complex diff classification logic in `internal/guard/guard.go`.

## Decision Outcome & Optional Topological Delta

We will adopt **Empirical PR Bounds with Typed Exceptions** in `internal/guard/guard.go` (`EvaluatePRBounds`) and `internal/pr/preview.go`. Every Pull Request MUST satisfy `semantic_code_files <= 10` (Google Sadowski) and `semantic_code_loc <= 400` (SmartBear/Cisco), while classifying `mechanical_files` (`google_lsc_mechanical_refactor`, verified against unified diff to block logic smuggling), `formal_proof_files` (`lean4_machine_checked_proof`), `docs_files` (audited by `ValidateMarkdownTree`), and `test_files` explicitly. Causally coupled problems sharing direct mutual effects inside the same subsystem MAY be summed into one cohesive PR snapshot whenever the combined production delta stays within empirical bounds.

## Consequences, Negative Limits & Security Surface Delta

- **Positive:** Eliminates the single-file monolith blind spot; unlocks clean mechanical Go refactors with zero silent overrides; encourages comprehensive unit and adversarial tests; anchors every numeric limit in published industry research and Lean 4 theorem `empirical_bounds_blocks_monolith`.
- **Negative Limits:** Mechanical classification currently inspects Go `package`/`import`/qualifier diffs (`isMechanicalGoUnifiedDiff`); non-Go languages default conservatively to `semantic_code` unless pure `R100` git renames.
- **Security Surface Delta (`DeltaSigma`):** Read-only `git diff -M` unified-diff inspection introduces zero network I/O, zero write surface, and fails closed (`exit 2`, `err_blast_radius_exceeded`) if logic lines are smuggled inside a refactor.

## Confirmation, Reversal Path & Review Trigger

- **Confirmation:** Enforced mechanically by `EvaluatePRBounds` in `internal/guard/guard.go`, `TestCheckEmpiricalPRBoundsAndLSCExceptions` in `internal/guard/guard_test.go`, `proofs/JudiciaryAndModularity.lean` (`empirical_bounds_blocks_monolith`), and Docker Probes 7a–7c in `scripts/test-adversarial-docker.sh`.
- **Reversal Path:** Supersede this ADR and swap constants or classification predicates inside `internal/guard/guard.go` (`internal/pr/preview.go` aliases `guard.PRBoundsReport` directly).
- **Review Trigger:** Re-evaluate thresholds after collecting `>= 20` sealed `-prx.md` receipts with empirical defect-escape and review-latency telemetry.

## Causal Graph Links

- **Upward Architecture:** `ARCHITECTURE.md`
- **Governed Skills & Sensors:** `internal/guard/guard.go`, `internal/pr/preview.go`, `proofs/JudiciaryAndModularity.lean`, `skills/engagement/critic/read-only-audit/SKILL.md`
- **Sibling ADRs (zero silent contradiction verified):** Refines `docs/adr-graph/0002-pr-minimal-dependency-closure-and-blast-radius.md` and `docs/adr-graph/strategic-refraction-over-minor-atomization.md`; complements `docs/adr-graph/judiciary-seal-integrity-and-remote-only-uncertified.md`.

<!-- meta:start -->
```yaml
id: GALDRA-ADR-EMPIRICAL-PR-BOUNDS
title: "Empirical PR Bounds, Typed Mechanical Exceptions, and Coupled-Problem Summation"
node_type: adr
layer: infometria
mutability: living
domain: galdra
created_at_utc: 2026-12-23T19:40:00Z
updated_at_utc: 2026-12-23T19:40:00Z
governed_by:
  - "ARCHITECTURE.md"
  - "docs/adr-graph/0002-pr-minimal-dependency-closure-and-blast-radius.md"
  - "docs/adr-graph/strategic-refraction-over-minor-atomization.md"
status: active
```
<!-- meta:end -->
