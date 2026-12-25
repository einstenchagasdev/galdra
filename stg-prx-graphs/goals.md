# Galdra — Strategic Goals Radar

> Scope: Plane 1 living organizational radar projecting Galdra odometer state $(a, b, c, d)$, WIP locks, Major epoch transitions, GQM KPIs, guardrails, and Plane 2 house handoffs without duplicating internal specs.

## 1. Epoch Baseline & Concurrency State

- **Sealed Main Baseline:** `1.1.0` (Published public release `v1.1.0` at `a0dae5e`; patches `1.1.1..1.1.4` and `v1.2` governance slices `1.2.0.1..1.2.9.32` converged on `main @ 06a2202`, `0` open PRs).
- **Active Major Epoch In Flight:** `2.0.0` (`release/2.0`, Regime II Breaking Epoch — Mathematical & Architectural Sterilization preparing for *Transcendence*, governed by `stg-prx-graphs/v2/2-stg.md`).
- **Lineage & Minimalism Law:** **"SOTA as the base, fundamentals and history as the root."** Enforce Jobs/Musk radical deletion, In-Flight Thesis-Kill sensors (Lakatos/Popper/Wald), Empirical SmartBear/Google PR bounds (`<= 10` semantic code files AND `<= 400` added SLOC plus monotonic total file-size ratchet), and Zero-Trust Stratified Verification (`< 50ms` Go-to-Lean differential & mutation oracles).
- **Anti-Vulgarization & Package Cap (ADR 0003):** `0` third-party Go deps, `<= 12` flat packages in `internal/` (currently `10/12`, enforced mechanically in `topology.go`), and explicit `[EMPIRICAL]` / `[LEAN4-PROVED]` / `[AUTHORIAL HYPOTHESIS]` tagging.
- **Active WIP Lock:** `WIP = 1` (Nephele child fabrication paused until `v2.0.0` sterilization seals).

## 2. Strategic Diagnosis (Rumelt Kernel)

- **Diagnosis:** Forensic audit of `main @ 06a2202` exposed mathematical theater (`18/21` tautological Lean theorems uncoupled from Go, `11` unwired guard/FSM/semantics functions), a `1,712`-LOC `cli.go` monolith, and a duplicate `33.5 KB` Python hook. Building *Transcendence* or the `v2.1+` Release-Boundary FSM atop unsterilized foundations would compound hidden entropy.
- **Guiding Policy:** Execute a clean Regime II `v2.0.0` sterilization epoch first — enshrining ADRs, curating an English OPSEC-clean `research/` monograph archive, deleting dead surfaces, wiring load-bearing guards live with `< 50ms` Go-to-Lean differential oracles, splitting `cli.go`, and installing a monotonic file-size ratchet — before opening `v2.1` (`galdra state` Release-Boundary FSM, `galdra lease`, `machine-assisted-proof/`, and *Transcendence*).

## 3. Active Objectives (`G-01` to `G-04`) — GQM KPIs, Guardrails & Appetite

```text
- G-01: Graduate Galdra v1.0.0 Public Release (Private -> Public Major)
  house: a. -> 1.0.0
  gqm_question: Is Galdra v1.0.0 publicly signed, reproducible, auditable, and proven on a real Output A child project (Nephele)?
  baseline: 2026-12-21 — v0.x private construction
  kpi: Signed tag v1.0.0, live GitHub Actions CI + Security Gate green, double-build SHA-256 verified, 8/8 Docker adversarial probes blocked, and galdra audit ~/nephele ok=true
  guardrail: 0 third-party Go deps, 0 OPSEC leaks, 0 unpinned CI actions
  appetite: Completed and sealed at f26a9b5 (tag v1.0.0)
  state: sealed
  open: none
  d_pulse: v1.0.0 sealed and published on GitHub Releases
  path: stg-prx-graphs/v0/

- G-02: Deliver Cryptographic Self-Updater & Harness Sync Prompt (v1.1.0)
  house: .b -> 1.1.0
  gqm_question: Does galdra update + SessionStart hook detect newer releases with 24h TTL caching, prompt interactively on TTY, refuse tampered SHA-256 and downgrade attacks, stay silent in CI/JSON, and upgrade atomically inside clean-room Docker?
  baseline: 2026-12-21 — v1.0.0 sealed on main
  kpi: 100% pass on unit FSM tests, 6/6 Docker clean-room tests, galdra ci 8/8 PASS, Read-Only Critic PASS, and published v1.1.0 release
  guardrail: 0 third-party Go deps, 0 prompts in CI/JSON, 0 binary mutation on tamper/downgrade
  appetite: Completed and sealed at a0dae5e (tag v1.1.0, CI Run 50931112667 PASS)
  state: sealed
  depends: 1.0.0
  open: none
  d_pulse: v1.1.0 sealed, tagged, published, and installed on host; patches 1.1.1..1.1.4 merged on main (PR #10..#13)
  path: stg-prx-graphs/v1/1.1/

- G-03: Establish Strategic Refraction Governance Foundation (v1.2.x -> Superseded into v2.0.0)
  house: .b -> 1.2.0
  gqm_question: Did Strategic Refraction, Empirical PR Bounds, native Go hooks, 2D Odometer, guarded DAG prune, and clean-room Docker adversarial + external OSS suites converge cleanly on main?
  baseline: 2026-12-22 — v1.1.0 sealed on main
  kpi: 41 slices (1.2.0.1..1.2.9.32) merged on main @ 06a2202 with Actions v7, 37/37 Adversarial Docker, 9/9 External OSS DAG Docker, and 0 open PRs
  guardrail: 0 third-party Go deps, 0 OPSEC leaks
  appetite: Governance foundation converged on main @ 06a2202; operational pipeline & sterilization promoted into v2.0.0+
  state: sealed
  depends: 1.1.0
  open: none
  d_pulse: Converged on main @ 06a2202 (PR #4..#18); unfulfilled legacy v1.2 items re-scoped cleanly under v2.0.0+
  path: stg-prx-graphs/v1/1.2/

- G-04: Mathematical & Architectural Sterilization Preparing for Transcendence (v2.0.0)
  house: a. -> 2.0.0
  gqm_question: Is Galdra v2.0.0 stripped of tautological proofs, unwired guard exports, legacy Python hooks, and CLI monoliths, with live semantics wiring, <50ms Go-to-Lean differential/mutation oracles, a monotonic file-size ratchet, and an English OPSEC-clean research/ archive?
  baseline: 2026-12-25 — main @ 06a2202 (18/21 tautological Lean theorems, 11 unwired Go funcs, cli.go 1712 LOC, 33.5 KB Python hook)
  kpi: 0 unwired guard/semantics exports, 0 legacy Python hooks, cli/*.go all <= 400 LOC, non-tautological proofs/GaldraCore.lean with <50ms differential+mutation Go test, <=12 package cap enforced, curated research/ OPSEC-clean, galdra ci 8/8, Clean-Room Docker + External OSS Docker PASS, Macro-Critic PASS
  guardrail: 0 third-party Go deps, 0 OPSEC leaks, 0 tautological Lean bloat, net reduction in dead surface
  appetite: Refracted v2.0.0.1..2.0.0.8 slices on release/2.0
  state: in-progress
  depends: 1.2.0
  open: Slices 2.0.0.1..2.0.0.8 sterilization execution on release/2.0; post-v2.0.0 roadmap (galdra state Release-Boundary FSM, galdra lease, go/types apidiff, merge queue bisection, SLSA v1.2, Transcendence) queued for v2.1+
  d_pulse: Epoch 2.0 opened on release/2.0 off 06a2202 with Uranus Gate C ADRs and Major constitution 2-stg.md
  path: stg-prx-graphs/v2/
```

## 4. Promotion Blockers & House Handoff

- **Blocker for `v2.0.0` Seal:** Complete slices `2.0.0.1..2.0.0.8` on `release/2.0` with full Tier 2 Clean-Room Docker, Lean 4 `0 sorryAx`, Go-to-Lean differential/mutation oracles, Read-Only Macro-Critic `PASS`, and Human Sovereign `alakazam` approval.
- **House Handoff:** Epoch constitution governed by `skills/engagement/stg/major/SKILL.md`; execution slices governed by `skills/engagement/prx/development/SKILL.md`; post-`v2.0.0` roadmap opens `v2.1` (`galdra state` Release-Boundary FSM + `galdra lease` + `machine-assisted-proof/`).

## 5. Explicit Non-Goals & Reconsideration Triggers

- **No New Feature Scope Inside `v2.0.0` Sterilization:** `galdra state`, `galdra lease`, `galdra exit`, and *Transcendence* begin immediately AFTER `v2.0.0` sterilization seals on `main`.
- **No Synchronous Lean Daemon Inside CLI Hot Path:** Empirical warm LSP spike (`156–207ms`) triggered the `< 100ms` Kill Criterion; revisit only if incremental Lean verification drops below `50ms` p99.

<!-- meta:start -->
```yaml
id: GALDRA-STG-GOALS-RADAR
title: "Galdra — Strategic Goals Radar"
node_type: hub
layer: estratografia
mutability: living
domain: galdra
created_at_utc: 2026-12-19T03:05:00Z
updated_at_utc: 2026-12-25T18:28:00Z
governed_by:
  - "docs/axioms-graph/separation-of-powers.md"
  - "docs/adr-graph/0002-pr-minimal-dependency-closure-and-blast-radius.md"
  - "docs/adr-graph/0003-anti-code-vulgarization-and-pragmatic-math.md"
  - "docs/adr-graph/sota-base-fundamentals-history-root-and-thesis-kill.md"
  - "docs/adr-graph/mathematical-sterilization-and-zero-trust-kernel.md"
status: active
```
<!-- meta:end -->
