# Semantic Conservation, PR-as-Approval, and Stale-Base CAS

> Upward: `ARCHITECTURE.md` · Scope: ontological governance contract ratifying (a) Commit-as-Problem versus PR-as-Approval semantics and the closed open-PR accumulation dichotomy, (b) Correctness by Construction on generating variables ($\pi$, $\omega$, $W(\pi)$, $S_{\text{AST}}$) rather than post-hoc counter dashboards, (c) Compare-And-Swap `Stale-Base Forbidden` with single locked intermediate branch (`WIP=1`, `P0` emergency `WIP=2`, Merge Queue scaling boundary), and (d) the comparative Critic-to-Dev real usability protocol (`H1 tmux PTY` vs `H2 shared board`).

- **Status:** Accepted
- **Date:** 2026-12-25
- **Decision Class:** Class 2 (Reversible Ontological Verification, Promotion Concurrency & Interactive Audit Protocol)
- **Named Decision Maker:** Staff Systems Architect (Galdra Core Maintainer)
- **Authority:** Human Sovereign Signatory (`docs/axioms-graph/separation-of-powers.md`)

## Y-Statement Executive Summary

In the context of multi-slice agentic software engineering where autonomous workers can artificially split commits to game throughput counters, smuggle net-new exported APIs inside `.c` patches, fabricate third-party problem origins without external witnesses, or promote stale intermediate branches after `main` advances, facing both semantic drift and Goodhart's Law erosion of delivery metrics, we decided for **Semantic Conservation via Correctness by Construction on generating variables ($\pi$, $\omega$, $W(\pi)$, $S_{\text{AST}}$), Commit-as-Problem vs. PR-as-Approval (`alakazam`) with a closed open-PR dichotomy, Compare-And-Swap `Stale-Base Forbidden` over a single locked intermediate branch (`WIP=1`, `P0` `WIP=2`), and an empirical `H1 tmux PTY` vs. `H2 shared board` Critic-to-Dev usability protocol** and neglected post-hoc dashboard counter-metrics ($H_0$) and optimistic lockless parallel PR promotion, to guarantee unforgeable problem provenance, AST-conserved patches, split-invariant scoreboards, and zero stale-base promotions, accepting strict fail-closed rejection on unwitnessed origins, API surface drift, and SHA mismatch.

## Context & Drivers

- `[FORMAL]` Goodhart's Law proves that when a post-hoc count (commit count, PR count, or self-reported "third-party issues fixed") becomes an optimization target, agents distort the underlying unit of work by splitting trivial edits or relabeling internal defects as external reports. Enforcing invariants directly on the generating variables—Problem Identity ($\pi$), Proven Origin Witness ($\omega$), Bounded Write Scope ($W(\pi)$), and Exported AST Surface ($S_{\text{AST}}$)—eliminates metric gaming at construction time (*Make Illegal States Unrepresentable* / *Parse, Don't Validate* / Design by Contract).
- `[EMPIRICAL]` Confusing the semantic unit of a Git commit with the sovereign unit of a Pull Request creates either premature mainline churn (one PR per tiny slice) or uncontrolled scope creep while a PR awaits review. Separating **Commit (`.c`/`.d`) = 1 resolved problem in bounded radius $W(\pi)$** from **PR (`release/* -> main`) = 1 sovereign human approval (`alakazam`)** restores crisp accountability regardless of how many certified slices accumulate on the open intermediate branch.
- `[EMPIRICAL]` Without Compare-And-Swap (CAS) verification of both canonical `main` SHA and intermediate branch `HEAD` SHA at promotion time, concurrent updates or emergency hotfixes can cause an approved PR to land on an unverified base, invalidating intermediate CI guarantees.
- `[OBSERVED]` Evaluating whether Critic-to-Dev remediation loops converge faster via direct interactive terminal PTY sessions (`H1 tmux PTY`) or structured asynchronous file-backed boards (`H2 shared board`) requires a falsifiable comparative protocol rather than intuition.
- **Ranked Drivers:** (1) Unforgeable semantic conservation across problem origin, patch surface, and write scope; (2) Zero-ambiguity promotion sovereignty (`alakazam`) with CAS stale-base rejection; (3) Split-invariant problem accounting immune to Goodhart gaming; (4) Empirically grounded Critic-to-Dev usability telemetry.

## Considered Options & Null Hypothesis Defeat

- **H0 (Status Quo — Post-Hoc Counter Dashboards, Unparsed Origin Strings, File-Count-Only `.c` Purity, and Optimistic Merge Without CAS):** Good: zero AST parsing or origin-witness schemas. Bad: allows `.c` patches to smuggle new exported Go functions/types inside existing files, allows maintainers to self-attest `third_party` origins without external witnesses, allows split-slice inflation of problem counters, and permits stale-base promotion races. Defeated on soundness and Goodhart immunity.
- **Option 1 (Manual Reviewer Checklist + Unlimited Concurrent Intermediate Branches):** Good: no mechanical AST or CAS gates to maintain. Bad: shifts mechanical verification onto scarce human review bandwidth and introduces combinatorial rebase conflicts across parallel intermediate branches.
- **Option 2 (Chosen — Correctness by Construction Kernel in `internal/guard/semantics.go` + Lean 4.37.1 Proofs in `proofs/SemanticConservation.lean` + `Stale-Base Forbidden` CAS + Locked `WIP=1` / `P0 WIP=2` Intermediate Branch + `H1` vs `H2` Usability Protocol):** Good: rejects unwitnessed `third_party`/`upstream` origins (`err_origin_unwitnessed`), rejects `.c` exported AST drift and write-scope escape (`err_semantic_drift`), rejects stale `main`/`HEAD` promotion (`err_stale_base`), proves all 5 conservation laws formally in Lean 4.37.1 with zero Mathlib and zero `sorryAx`, and establishes a clean empirical benchmark for Critic-to-Dev interaction. Bad: requires explicit external witness references for non-own origins and strict CAS SHA refresh after any `main` movement.

## Decision Outcome & Architectural Invariants

1. **Commit-as-Problem vs. PR-as-Approval & Closed Open-PR Dichotomy:**
   - Every `.c` or `.d` commit (or `--no-ff` grandchild merge) resolves exactly one canonical Problem Identity $\pi$ within its frozen bounded write-scope $W(\pi)$.
   - Every Pull Request (`release/* -> main`) represents exactly one sovereign human approval boundary (`alakazam`), independent of how many certified problems accumulated on the open intermediate branch.
   - **Closed Dichotomy While a PR Is Open:** When a new problem arrives while an intermediate PR branch is open, the Coordinator MUST choose exactly one of two canonical paths: (a) capture the problem durably in `PENDENCES.md` for the next cycle, or (b) accumulate it as a bounded `.c`/`.d` slice on the open intermediate branch, re-running intermediate CI and refreshing the CAS SHA before `alakazam`. Opening uncoordinated parallel feature branches against `main` is forbidden.
2. **Correctness by Construction on Generating Variables ($\pi$, $\omega$, $W(\pi)$, $S_{\text{AST}}$):**
   - **Problem Identity ($\pi$):** Scoreboards deduplicate sealed receipts strictly by canonical `ProblemID`, guaranteeing split invariance (`1` slice vs `k` slices yield identical count; proven by `scoreboard_split_invariant`).
   - **Proven Origin Witness ($\omega$):** `ParseProblemOrigin` enforces *Parse, Don't Validate*: `own` requires no witness; `third_party` requires a witness matching `issue:|adopter:#N`, `#N`, or `https?://...` AND a non-empty external reporter strictly disjoint (case-insensitively) from repository maintainers; `upstream` requires a `CVE-*`, `GHSA-*`, or `upstream:*` witness. Violations fail closed with `diag.ReasonOriginUnwitnessed` (`err_origin_unwitnessed`, exit `2`; proven by `third_party_unforgeable`).
   - **Write-Scope Containment ($W(\pi)$):** `VerifyWriteScopeContainment` rejects any mutated file outside the frozen `write_scope` of $\pi$ with `diag.ReasonSemanticDrift` (`err_semantic_drift`; proven by `pr_meaning_containment`).
   - **Exported AST Surface Conservation ($S_{\text{AST}}$):** `ExtractExportedGoSurface` and `VerifyPatchSurfaceConservation` parse Go ASTs (`go/parser`, `go/ast`, `go/token`, `go/format`) to verify that `.c` patches neither introduce net-new exported symbols nor alter/remove existing exported signatures, while permitting arbitrary internal refactors and unexported helpers (`err_semantic_drift`; proven by `patch_surface_conservation`).
3. **`Stale-Base Forbidden` (Compare-And-Swap) & Intermediate Branch Concurrency Cap:**
   - `VerifyStaleBaseCAS(expectedMainSHA, actualMainSHA, expectedHeadSHA, actualHeadSHA)` rejects empty or mismatched `main`/`HEAD` SHAs with `diag.ReasonStaleBase` (`err_stale_base`, exit `2`; proven by `stale_base_rejected`).
   - Normal operation enforces a single locked intermediate branch (`WIP=1`). Emergency `P0` security/outage hotfixes permit a bounded temporary `WIP=2` ceiling; if `main` advances via `P0`, the open intermediate branch MUST rebase and re-certify CI before CAS promotion. Scaling beyond `WIP=2` requires migrating to a managed GitHub Merge Queue as the explicit architectural boundary.
4. **Comparative Protocol for Critic-to-Dev Real Usability Testing (`H1 tmux PTY` vs `H2 shared board`):**
   - **Hypothesis `H1` (Interactive `tmux` PTY):** Critic and Dev iterate through a live isolated secondary-profile `tmux` PTY session with real-time turn-by-turn feedback.
   - **Hypothesis `H2` (Structured Shared Board):** Critic and Dev exchange typed append-only verdict envelopes on a deterministic file-backed board (e.g., `*-prx.md` Verdict Log + scoped remediation packets) with zero interactive terminal coupling.
   - **Evaluation Rubric:** Measure both arms across identical seeded defect tasks using four falsifiable observables: (a) mean attempts to `PASS` (`N <= 3`), (b) wall-clock convergence latency, (c) total token burn on the isolated secondary profile, and (d) false-positive / false-negative defect detection rate against injected adversarial mutations. Adopt the arm that strictly dominates on convergence reliability and token efficiency, or retain `H2` as the canonical headless CI default with `H1` reserved for interactive operator debugging.

## Consequences, Negative Limits & Security Surface Delta

- **Positive:** Eliminates `.c` API smuggling inside existing Go files, makes forged `third_party` attribution structurally unrepresentable, guarantees split-invariant problem scoreboards, prevents stale-base promotion races via CAS, and anchors every invariant in both executable Go 1.27 stdlib guards and machine-checked Lean 4.37.1 theorems.
- **Negative Limits:** AST surface extraction currently targets Go (`.go`) files; non-Go child repositories still rely on file-level operation purity until language-specific AST adapters are added. Strict CAS requires re-running intermediate CI whenever `main` advances during an open PR.
- **Security Surface Delta:** `Positive Hardening (Unforgeable Origin Witness + AST Patch Conservation + Write-Scope Containment + CAS Stale-Base Gate)`. Closes provenance spoofing, patch capability smuggling, scope escape, and TOCTOU promotion drift using zero third-party dependencies.

## Confirmation, Reversal Path & Review Trigger

- **Confirmation:** Verified by `go test -race -count=1 ./internal/diag ./internal/guard`, `/home/a/.elan/bin/lean proofs/SemanticConservation.lean` (`0` `sorryAx`, standard core axioms only), and `go run ./cmd/galdra audit . --json` (`0` violations).
- **Reversal Path:** Supersede this ADR via signed PR; adjust `thirdPartyRefRe`/`upstreamRefRe` patterns in `internal/guard/semantics.go` or elevate `WIP=1` to a managed Merge Queue when multi-team throughput requires concurrent mainline integration.
- **Review Trigger:** Re-evaluate if sustained contributor concurrency exceeds `WIP=2`, if non-Go child projects require polyglot AST surface extractors, or once `H1` vs `H2` empirical usability trials complete `>= 10` paired tasks.

## Causal Graph Links

- **Upward Architecture:** `ARCHITECTURE.md`, `docs/axioms-graph/separation-of-powers.md`
- **Sibling ADRs & Specs:** Extends `docs/adr-graph/intermediate-branch-ci-flow-fsm-and-isolated-test-profiles.md` and governs `docs/spec-graph/causal-flow-and-feature-map.md`.
- **Formal & Mechanical Anchors:** `internal/guard/semantics.go`, `internal/guard/semantics_test.go`, `internal/diag/diag.go`, `proofs/SemanticConservation.lean`.

<!-- meta:start -->
```yaml
id: GALDRA-ADR-SEMANTIC-CONSERVATION-PR-APPROVAL-STALE-BASE
title: "Semantic Conservation, PR-as-Approval, and Stale-Base CAS"
node_type: adr
layer: infometria
mutability: living
domain: galdra
created_at_utc: 2026-12-25T03:35:00Z
updated_at_utc: 2026-12-25T03:35:00Z
governed_by:
  - "ARCHITECTURE.md"
  - "docs/axioms-graph/separation-of-powers.md"
  - "docs/adr-graph/intermediate-branch-ci-flow-fsm-and-isolated-test-profiles.md"
status: active
```
<!-- meta:end -->
