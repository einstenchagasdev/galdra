# v2.0 Mathematical Sterilization, Zero-Trust Verification Kernel, and Research Monograph Zone

> Upward: `ARCHITECTURE.md` · Scope: architectural specification for Galdra v2.0.0 sterilizing tautological proofs and unwired code, enforcing monotonic file-size ratchets and `< 50ms` Go-to-Lean differential oracles, and establishing the curated English `research/` archive preparing for Transcendence.

Date: 2026-12-25 | Status: Accepted

## 1. Y-Statement Executive Summary

In the context of preparing Galdra for Epoch `v2.0.0` and future formal-semantic verification (*Transcendence*), facing `18/21` tautological Lean theorems uncoupled from Go, `11` unwired guard functions, a `1,712`-LOC CLI monolith, a duplicate Python hook, and uncurated off-repo research manuscripts, we will adopt **a Zero-Trust Stratified Verification Kernel (deleting dead surfaces, wiring load-bearing guards live, consolidating non-trivial Lean proofs with `< 50ms` Go differential/mutation oracles, and enforcing monotonic file-size ratchets) plus a curated OPSEC-clean `research/` zone** and neglect both keeping bloated v1.x artifacts intact ($H_0$) and running synchronous `> 150ms` Lean LSP calls inside the CLI hot loop, to establish a minimal, strictly verified TCB with zero reliance on LLM mathematical memory, accepting one-time breaking removals in `v2.0.0`.

## 2. Context & Drivers

- `[OBSERVED]` Forensic inspection of `main @ 06a2202` proved four structural defects: (1) `internal/guard/flow_fsm.go` (4/4 exports) and `internal/guard/semantics.go` (`VerifyPatchSurfaceConservation`, `VerifyWriteScopeContainment`, `VerifyStaleBaseCAS`) had zero production callers; (2) `proofs/*.lean` (`555` LOC, `21` theorems) mixed `3` genuine inductive theorems with `18` definitional tautologies and `0` differential Go tests; (3) `internal/cli/cli.go` reached `1,712` LOC because `bounds.go` only capped per-PR added lines rather than total file size; and (4) `scripts/galdra-pr-review-hook.py` (`12.8 KB`) plus `scripts/test-pr-review-hook.sh` (`20.7 KB`) duplicated `internal/hook/pr_review.go`.
- `[OBSERVED]` Empirical Lean 4.37.1 latency benchmarking on the verification host recorded `951ms` cold CLI and `156–207ms` warm LSP edits, confirming that sub-50ms hot verification must execute compiled Go checked against Lean models via differential and mutation testing rather than invoking the Lean process on every CLI call.
- `[OBSERVED]` De Bruijn's criterion, Proof-Carrying Code (Necula 1997), TigerStyle (bounded assertions in positive and negative space), Google Tricorder monotonic ratchets, and *Parse, Don't Validate* (Alexis King) prove that untrusted stochastic agents must be gated strictly by small, deterministic, content-addressed verification kernels.
- **Ranked Drivers:** (1) Zero trust in LLM mathematical self-certification; (2) Strict coupling between formal Lean 4 semantics and production Go execution; (3) Monotonic prevention of file monoliths, dead exports, and duplicate scripts; (4) Curated English primary research provenance under `research/`.
- **Decision Class:** `type_1_irreversible` (Epoch `v2.0.0` breaking sterilization and topology baseline).
- **Named Decision Maker:** Staff Systems Architect (`einstenchagasdev`).

## 3. Considered Options & Null Hypothesis Defeat

- **H0 (Status Quo — Keep All v1.x Artifacts and Add v2 Features Additively):**
  - *Good, because* no legacy scripts, tests, or Lean filenames change.
  - *Bad, because* `flow_fsm.go` dead exports, tautological Lean proofs, the `1,712`-LOC CLI monolith, and the retired Python hook persist as permanent drift and false-assurance hazards. Defeated by minimalism and zero-trust drivers.
- **Option 1 (Synchronous Lean 4 Daemon Inside Every `galdra` CLI Command):**
  - *Good, because* every CLI invocation would invoke the Lean kernel directly.
  - *Bad, because* warm LSP latency (`156–207ms`) breaches the `< 100ms` hot-loop Kill Criterion and introduces an external runtime dependency on `lean` for end-user installations, breaking Galdra's standalone static binary law.
- **Option 2 (Chosen — Stratified Zero-Trust Sterilization + Curated `research/` Archive):**
  - *Good, because* it deletes retired Python hooks and unwired `flow_fsm.go`/unused helpers, wires `semantics.go` live into `guard.Check`, enforces the `<= 12` flat `internal/` package cap in `topology.go`, adds a Google Tricorder monotonic total-file-size ratchet in `bounds.go`, decomposes `internal/cli/cli.go` into `5` cohesive files (`<= 380` LOC each), consolidates `proofs/*.lean` into a single non-tautological `proofs/GaldraCore.lean` coupled via `< 50ms` Go-to-Lean differential and mutation tests, and adds an English OPSEC-clean `research/` monograph zone.
  - *Bad, because* removing `scripts/galdra-pr-review-hook.py`, `internal/guard/flow_fsm.go`, and legacy `proofs/*.lean` filenames constitutes an intentional Major `v2.0.0` breaking surface contraction.

## 4. Decision Outcome & Optional Topological Delta

We will adopt **v2.0 Mathematical Sterilization, the Stratified Zero-Trust Verification Kernel, and the curated `research/` monograph zone** as the architectural baseline for Galdra `v2.0.0`. The tie-breaking driver is achieving a minimal, differentially coupled Trusted Computing Base (`0` third-party Go deps, `0` tautological proof bloat, `0` unwired guard code) prior to building the Release-Boundary FSM (`galdra state`) and *Transcendence*.

```text
galdra/ (v2.0.0 Sterilized Topology Delta)
├─ internal/cli/
│  ├─ cli.go, registry.go, pr_cmd.go, dag_ci_cmd.go, hook_ops_cmd.go (each <= 400 LOC)
├─ internal/guard/
│  ├─ guard.go + semantics.go (PatchSurface, WriteScope, StaleBaseCAS WIRED LIVE)
│  ├─ bounds.go (Monotonic Total File-Size Ratchet + Empirical PR Bounds)
│  └─ lean_differential_test.go (<50ms Go <-> Lean 4 differential & mutation oracle)
├─ proofs/
│  └─ GaldraCore.lean (sole non-tautological inductive kernel; replaces 3 bloated files)
├─ research/
│  └─ README.md + 01..04 canonical English OPSEC-clean mathematical monographs
└─ [DELETED] scripts/galdra-pr-review-hook.py, scripts/test-pr-review-hook.sh, flow_fsm.go
```

## 5. Consequences, Negative Limits & Security Surface Delta

- **Positive:** Eliminates `> 33 KB` of duplicate Python scripts and `> 400` LOC of unwired Go/tautological Lean code; guarantees any future divergence between Go guard logic and Lean 4 semantics fails deterministically in `go test -race`; prevents incremental monolith growth via the monotonic file-size ratchet; makes foundational research (PCC, Cartesian Genealogical Bounded Exponentiality, Asymptotic Oracles, Resolution Economics) inspectable in clean English with repaired LaTeX.
- **Negative Limits:** Existing files already over `400` LOC (`preview.go`, `updater.go`, `backmatter.go`, `guard.go`, `pipeline.go`, `topology.go`, `tree.go`, `leafdiff.go`) remain grandfathered under a strict non-growth ratchet (`newLines <= oldLines`) until refactored in dedicated slices; Lean kernel execution inside `go test` runs when `lean` is present on `PATH` and degrades honestly to deterministic Go differential tables in minimal no-Lean containers.
- **Security Surface Delta:** `Positive Hardening (TCB Contraction + OPSEC Scrubbing)`. Removes Python execution surfaces, enforces `<= 12` flat packages mechanically, wires AST surface conservation into live `.c` checks, and enforces zero-PII/zero-hostname scrubbing across `research/`.

## 6. Confirmation, Reversal Path & Review Trigger

- **Confirmation:** Verified automatically by `go test -race -count=1 ./...` (including `lean_differential_test.go` + mutation controls + `internal/gitx` unit tests), `lean proofs/GaldraCore.lean` (`0 sorryAx`), `galdra audit .` (`0` violations + `<= 12` package check), `galdra ci` (`8/8` PASS), and clean-room Docker adversarial (`scripts/test-adversarial-docker.sh`) plus external OSS DAG (`scripts/test-user-side-external-dag-docker.sh`) suites.
- **Reversal Path:** Restore retired scripts or legacy Lean files from sealed `v1.2` commit `06a2202` via `git checkout 06a2202 -- <path>` inside a superseding PR if a downstream consumer requires them.
- **Review Trigger:** Re-evaluate when *Transcendence* (`v2.1+`) introduces automated Go-SSA-to-Lean translation validation or when `internal/` reaches `12/12` flat packages requiring ADR 0003 categorical grouping.

## 7. Causal Graph Links

- **Upward Architecture:** `ARCHITECTURE.md`
- **Governed Contracts:** `stg-prx-graphs/v2/2-stg.md`, `stg-prx-graphs/v2/2.0/2.0-stg.md`, `docs/spec-graph/distribution-and-ci.md`
- **Supersedes / Refines:** Refines `docs/adr-graph/0001-unified-root-topology.md`, `docs/adr-graph/intermediate-branch-ci-flow-fsm-and-isolated-test-profiles.md`, and `docs/adr-graph/semantic-conservation-pr-as-approval-and-stale-base.md`; pairs with `docs/adr-graph/sota-base-fundamentals-history-root-and-thesis-kill.md`.

<!-- meta:start -->
```yaml
id: GALDRA-ADR-V2-MATHEMATICAL-STERILIZATION
title: "v2.0 Mathematical Sterilization, Zero-Trust Verification Kernel, and Research Monograph Zone"
node_type: adr
layer: infometria
mutability: living
domain: galdra
created_at_utc: 2026-12-25T18:25:00Z
updated_at_utc: 2026-12-25T18:25:00Z
governed_by:
  - "ARCHITECTURE.md"
  - "docs/axioms-graph/meta-engineering.md"
  - "docs/axioms-graph/document-substrate.md"
status: active
```
<!-- meta:end -->
