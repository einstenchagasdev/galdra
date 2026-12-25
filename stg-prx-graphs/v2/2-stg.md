# Galdra v2.0.0 — Epoch Constitution: Mathematical Sterilization & Zero-Trust Kernel

> Frozen Major Epoch Constitution (`Regime II: Breaking Epoch 1.x -> 2.0.0`) governing Space ($S(v')$, $L(v')$, curated `research/` monograph zone, and sterilized verification TCB) preparing Galdra for formal-semantic verification (*Transcendence*).

## 1. Epoch Regime & Target

- **Regime:** Regime II — Breaking Epoch Transition (`1.x -> 2.0.0`), anchored on `origin/main @ 06a2202` (`1.2.9.32`, `0` open PRs).
- **Lineage Axiom:** **"SOTA as the base, fundamentals and history as the root."**
- **Minimalism Law:** Apply Steve Jobs's radical minimalism and Elon Musk's first-principles deletion law (delete unnecessary parts and processes until `>= 10%` must be restored) before adding *Transcendence* or the `v2.1+` roadmap.

## 2. Rupture Thesis & Null Hypothesis ($H_0$) Defeat

- **Null Hypothesis ($H_0$):** Keep all `v1.x` scripts, unwired guard files, tautological Lean files, and the `1,712`-LOC `cli.go` monolith intact and add `v2` features additively inside `v1.2.x`.
- **Empirical Defeat of $H_0$:** Forensic audit of `main @ 06a2202` proved that `18/21` Lean theorems were definitional tautologies uncoupled from Go, `11` exported guard/FSM/semantics functions had `0` production callers (`flow_fsm.go` 4/4 unwired, `semantics.go` 3/4 unwired), `scripts/galdra-pr-review-hook.py` (`33.5 KB` with test script) duplicated `internal/hook/pr_review.go`, and `internal/cli/cli.go` reached `1,712` LOC. Removing dead surfaces, retiring legacy Lean filenames and Python hooks, and tightening monotonic file-size and package-cap laws breaks prior `v1.x` contracts and therefore mandates an honest Major `v2.0.0` boundary rather than smuggling breaking deletions into `v1.2`.

## 3. Epoch Constitution ($S(v')$, $L(v')$, Environment)

- **Static Binary & Dependency Law:** Go `1.27+` static binary (`CGO_ENABLED=0`), strictly `0` third-party dependencies in `go.mod`, `<= 12` flat packages in `internal/` enforced mechanically by `internal/substrate/topology.go`.
- **Zero-Trust Stratified Verification Law:** No LLM self-certification. Hot checks (`< 10ms` static/ratchets, `< 50ms` Go-to-Lean differential and mutation oracles) run compiled Go; Lean 4 kernel (`~200ms` warm LSP / `< 1s` cold CLI) verifies non-tautological inductive theorems in `proofs/GaldraCore.lean` (`0 sorryAx`).
- **Monotonic Quality Ratchet:** `internal/guard/bounds.go` enforces both per-PR SmartBear/Google bounds (`<= 10` semantic code files, `<= 400` added SLOC) AND a monotonic total file-size ratchet (`newLines <= oldLines` for any grandfathered file `> 400` LOC; `<= 400` LOC for every new production `.go` file).
- **In-Flight Thesis-Kill Protocol:** Every architectural thesis declares rival hypotheses ($H_1$ vs $H_2$), pre-committed Kill Criteria, Wald `< 10`-minute falsifying spikes, and a Lakatos Degeneration Stop (`>= 2` consecutive plumbing `.c` patches on the same mechanism).
- **Curated Research Zone (`research/`):** English-only, OPSEC-scrubbed, zero-table foundational monographs with explicit `[EMPIRICAL]`, `[LEAN4-PROVED]`, `[SIMULATED]`, and `[AUTHORIAL HYPOTHESIS]` tags.

## 4. Breaking Changes Ledger & 1:1 Migration Map

- **Break 1 — Retire Legacy Python Hook (`scripts/galdra-pr-review-hook.py`, `scripts/test-pr-review-hook.sh`):** Replaced 1:1 by native Go `galdra hook pre-invocation` and `galdra hook stop` (`internal/hook/pr_review.go`). Migration: run `scripts/install.sh --install-harness`. Rollback: `git checkout 06a2202 -- scripts/galdra-pr-review-hook.py scripts/test-pr-review-hook.sh`.
- **Break 2 — Delete Unwired `internal/guard/flow_fsm.go` & Dead Helpers (`ValidateOdometerTransition`, `PhiScore`, `ShouldPreempt`, `ValidateUnabbreviatedTree`):** Zero external CLI impact; internal Go imports calling these test-only functions migrate to live wired `guard.Check` (`VerifyPatchSurfaceConservation`, `VerifyWriteScopeContainment`, `VerifyStaleBaseCAS`) or the upcoming Proof-First `galdra state` Release-Boundary FSM. Rollback: `git checkout 06a2202 -- internal/guard/flow_fsm.go`.
- **Break 3 — Consolidate `proofs/*.lean` (`JudiciaryAndModularity.lean`, `PipelineFlowFSM.lean`, `SemanticConservation.lean`) into `proofs/GaldraCore.lean`:** Replaces 18 definitional tautologies with non-tautological inductive proofs coupled to Go via `internal/guard/lean_differential_test.go`. Rollback: `git checkout 06a2202 -- proofs/`.
- **Break 4 — Tighten `galdra dag check` & `galdra audit` Gates:** Live `.c` patch surface conservation, frozen `write_scope` containment, monotonic total file-size ratchet, and `<= 12` flat `internal/` package enforcement will reject previously accepted non-compliant commits. Rollback: revert the gate clause in a superseding `.c` slice.

## 5. Support / EOL Policy & RC Verification Plan

- **Support / EOL Policy:** Clean Cut (Zero LTS). Upon sealing `v2.0.0` on `main`, `v1.x` enters immediate EOL and all subsequent `.b`/`.c` development targets `v2.x`.
- **RC & Tier 2 Verification Plan:** Complete clean-room Tier 2 closure on `release/2.0` (`go test -race ./...`, `galdra audit .`, `galdra ci` 8/8, `lean proofs/GaldraCore.lean` `0 sorryAx` + negative control, `scripts/test-adversarial-docker.sh`, `scripts/test-user-side-external-dag-docker.sh` on external `tailscale/golink`, and Read-Only Macro-Critic `PASS`) before tagging `v2.0.0-rc.1` / `v2.0.0`.

## 6. Promotion Gate

- All `2.0.0.1..2.0.0.k` slices sealed with Read-Only Critic `PASS` and SSH Ed25519 `'G'` signatures on `release/2.0`.
- Zero unwired guard/semantics exports, `internal/cli/*.go` every file `<= 400` LOC, zero legacy Python hook files, `research/` OPSEC-clean and repaired LaTeX, `1:1 Docs == Code` parity in `ARCHITECTURE.md` and `skills/`, and explicit Human Sovereign `alakazam` approval.

<!-- meta:start -->
```yaml
id: GALDRA-STG-2
title: "Galdra v2.0.0 — Epoch Constitution: Mathematical Sterilization & Zero-Trust Kernel"
node_type: stg
layer: estratografia
mutability: frozen
domain: galdra
created_at_utc: 2026-12-25T18:28:00Z
updated_at_utc: 2026-12-25T18:28:00Z
governed_by:
  - "stg-prx-graphs/goals.md"
  - "docs/adr-graph/sota-base-fundamentals-history-root-and-thesis-kill.md"
  - "docs/adr-graph/mathematical-sterilization-and-zero-trust-kernel.md"
status: active
```
<!-- meta:end -->
