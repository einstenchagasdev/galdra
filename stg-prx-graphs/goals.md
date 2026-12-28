# Galdra — Strategic Goals Radar

> Scope: Plane 1 living organizational radar projecting Galdra odometer state $(a, b, c, d)$, WIP locks, Major epoch transitions, GQM KPIs, guardrails, and Plane 2 house handoffs without duplicating internal specs.

## 1. Epoch Baseline & Concurrency State

- **Sealed Main Baseline:** `2.7.0` (Signed public tag `v2.7.0` on `main @ 3507f9f`, PR #46 merged with remote CI Run `52192631859` PASS, `0` open PRs).
- **Active Minor Wave In Flight:** `2.8.0` (`release/2.8`, Scale-Invariant Issue 4-Tuple, Two-Speed `/issue` Skill & GitHub Issue Forms Wave — authoring `docs/adr-graph/issue-arena-and-routing.md`, `skills/delivery/issue/SKILL.md`, `.github/ISSUE_TEMPLATE/bug-report.yml`, `.github/ISSUE_TEMPLATE/feature-proposal.yml`, `.github/ISSUE_TEMPLATE/qa-finding.yml`, and `.github/ISSUE_TEMPLATE/config.yml`, and synchronizing `docs/spec-graph/causal-flow-and-feature-map.md` and `ARCHITECTURE.md` Revision 15, advancing `#42` and `#28` with `0` Go mutations, governed by `stg-prx-graphs/v2/2-stg.md` and `stg-prx-graphs/v2/2.8/2.8-stg.md`).
- **Lineage & Minimalism Law:** **"SOTA as the base, fundamentals and history as the root."** Enforce Jobs/Musk radical deletion, In-Flight Thesis-Kill sensors (Lakatos/Popper/Wald), Empirical SmartBear/Google PR bounds (`<= 10` semantic code files AND `<= 400` added SLOC plus monotonic total file-size ratchet), and Zero-Trust Stratified Verification (`< 50ms` Go-to-Lean differential & mutation oracles).
- **Anti-Vulgarization & Package Cap (ADR 0003):** `0` third-party Go deps, `<= 12` flat packages in `internal/` (currently `10/12`, enforced mechanically in `topology.go`), and explicit `[EMPIRICAL]` / `[LEAN4-PROVED]` / `[AUTHORIAL HYPOTHESIS]` tagging.
- **Active WIP Lock:** `WIP = 1` (Scale-Invariant Issue Protocol Infometry Wave `v2.8.0` on `release/2.8`, `0` Go code mutations).

## 2. Strategic Diagnosis (Rumelt Kernel)

- **Diagnosis:** Forensic audit of `main @ 06a2202` exposed mathematical theater (`18/21` tautological Lean theorems uncoupled from Go, `11` unwired guard/FSM/semantics functions), a `1,712`-LOC `cli.go` monolith, and a duplicate `33.5 KB` Python hook. Building *Transcendence* or the `v2.1+` Release-Boundary FSM atop unsterilized foundations would compound hidden entropy.
- **Guiding Policy:** Execute a clean Regime II `v2.0.0` sterilization epoch first — enshrining ADRs, curating an English OPSEC-clean `research/` monograph archive, deleting dead surfaces, wiring load-bearing guards live with `< 50ms` Go-to-Lean differential oracles, splitting `cli.go`, and installing a monotonic file-size ratchet — before opening `v2.1` (`galdra state` Release-Boundary FSM, `galdra lease`, `machine-assisted-proof/`, and *Transcendence*).

## 3. Active Objectives (`G-01` to `G-12`) — GQM KPIs, Guardrails & Appetite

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
  appetite: Completed and sealed across 10 slices (2.0.0.1..2.0.0.10) at 90525e0 (tag v2.0.0, PR #19)
  state: sealed
  depends: 1.2.0
  open: none
  d_pulse: v2.0.0 sealed on main @ 90525e0 with signed tag v2.0.0, 8/8 galdra ci, 37/37 Adversarial Docker, 9/9 External OSS Docker, 11/11 -race, 5/5 Lean theorems, Macro-Critic PASS, and remote CI Run #51837315080 PASS
  path: stg-prx-graphs/v2/2.0/

- G-05: Wave 1 — Cold-Start Causal Wave Algorithmics Skill and Empirical Gap Probe (v2.1.0)
  house: .b -> 2.1.0
  gqm_question: Can a zero-history cold agent reproduce Galdra causal-wave planning, k* stopping / R- vs. R+ filtering, above-the-code formal modeling, and an actionable Empirical Gap Map on the .b/.c/.d release-boundary enigma using only SKILL.md and Git state?
  baseline: 2026-12-25 — main @ 90525e0 (tag v2.0.0 sealed; planning rigor previously relied on long chat context)
  kpi: Uranus Gate C PASS (11/11, <=180 lines), 0-context cold-start probe PASS on Gemini Hydrogen (Low), positive/negative activation evals PASS, persisted Zero-Amnesia probe artifact, galdra audit 0 violations, galdra ci 8/8 PASS, Read-Only Micro-Critic PASS
  guardrail: 0 production Go code mutations in Wave 1, 0 meta-layers beyond k*, 0 Markdown tables, W(Delta) <= 16
  appetite: Completed and sealed across slice 2.1.0.1 at 9e2fbdf (tag v2.1.0, PR #25)
  state: sealed
  depends: 2.0.0
  open: none
  d_pulse: v2.1.0 sealed on main @ 9e2fbdf with signed tag v2.1.0, Uranus Gate C 11/11, cold-start 5/5 + router 4/4 PASS, Micro-Critic PASS, and remote CI Run #51856168425 PASS
  path: stg-prx-graphs/v2/2.1/

- G-06: Wave A — Dedicated Planning Separation, Hooks Lifecycle Map, and Anti-Legacy Hook Doctor (v2.2.0, Issue #23)
  house: .b -> 2.2.0
  gqm_question: Are compulsory per-output next-action footers removed across Galdra rules/skills, every Git and harness hook cataloged in an authoritative lifecycle map, and retired/duplicate/unmapped Galdra hooks deterministically rejected by galdra hook doctor?
  baseline: 2026-12-25 — main @ 9e2fbdf (tag v2.1.0 sealed; compulsory Dual-Track footers caused premature planning drift and live host plugins/galdra/hooks.json retained retired galdra_harness_guard.py)
  kpi: Zero compulsory footer planning rules, docs/spec-graph/hooks-lifecycle-map.md <=320 lines 0 violations, galdra hook doctor 10/10 checks catching legacy Python/ephemeralMessage/duplicate/unmapped/sibling drift with 0 false positives on third-party plugins, Clean-Room Docker 39/39 + External OSS 9/9 PASS, Macro-Critic PASS
  guardrail: 0 third-party Go deps, internal/hook/doctor.go <= 400 LOC, 0 silent host plugin mutations, 0 Markdown tables
  appetite: Completed and sealed across 3 slices (2.2.0.1..2.2.0.3) at 0754a5b (tag v2.2.0, PR #30, Issue #23 CLOSED)
  state: sealed
  depends: 2.1.0
  open: none
  d_pulse: v2.2.0 sealed on main @ 0754a5b with signed tag v2.2.0, 10/10 hook doctor, 39/39 Adversarial Docker, 9/9 External OSS Docker, Macro-Critic PASS, and remote CI Run #51867155245 PASS
  path: stg-prx-graphs/v2/2.2/

- G-07: Wave B — Interactive Two-Boundary Sovereign Keys and Fail-Closed PreToolUse Gate (v2.3.0, Issue #21)
  house: .b -> 2.3.0
  gqm_question: Does Galdra provision mode-0600 gitignored git_release_key and outbound_action_key with zero public defaults in galdra init, enforce strict cross-boundary and indirect-injection rejection in native Go PreToolUse, and block key leakage in pre-commit OPSEC?
  baseline: 2026-12-26 — main @ 0754a5b (tag v2.2.0 sealed; no native Go PreToolUse gate or local two-boundary key provisioning yet)
  kpi: Zero public default keys, mode-0600 .galdra/sovereign-keys.local, 5/5 Issue #21 adversarial vectors blocked in Go -race and Clean-Room Docker (44/44), 0 false positives on read-only actions, guard.go untouched at 466 LOC, Macro-Critic PASS
  guardrail: 0 third-party Go deps, every touched Go file <= 400 LOC, <= 12 flat internal/ packages (10/12), 0 Markdown tables
  appetite: Completed and sealed across 3 slices (2.3.0.1..2.3.0.3) at b6933d0 (tag v2.3.0, PR #32, Issue #21 CLOSED)
  state: sealed
  depends: 2.2.0
  open: none
  d_pulse: v2.3.0 sealed on main @ b6933d0 with signed tag v2.3.0, 44/44 Adversarial Docker, 9/9 External OSS Docker, Macro-Critic Attempt #2 PASS, and remote CI Run #51877296148 PASS
  path: stg-prx-graphs/v2/2.3/

- G-08: Pure Infometric Knowledge Graph and Planning Discipline Upgrades (v2.4.0, Issue #40 CLOSED)
  house: .b -> 2.4.0
  gqm_question: Are the M/C/O Wave Trichotomy Quarantine, Dual-Axis Mature Proof Heuristic Compression, and Cookie-Less Transcription Cascade crystallized as Uranus Gate-C ADRs and synchronized across ARCHITECTURE.md, AGENTS.md, causal-flow-and-feature-map.md, and stg skills with zero Go code mutations?
  baseline: 2026-12-26 — main @ b6933d0 (tag v2.3.0 sealed; 3 session-born ADRs unpersisted in Git and ARCHITECTURE/AGENTS/causal-flow lagged v2.3.0)
  kpi: 3/3 new ADRs Uranus Gate C 14/14 PASS, 3 updated stg skills <=180 lines, ARCHITECTURE/AGENTS/causal-flow synced (<=50 cols diagrams), galdra audit 0 violations, galdra ci 8/8 PASS, Micro/Macro-Critic PASS
  guardrail: 0 Go source mutations, 0 script mutations, 0 Markdown tables, strict English, W(Delta) <= 16 per slice
  appetite: Completed and sealed across 2 slices (2.4.0.1..2.4.0.2) at f6cc2ae (tag v2.4.0, PR #43, Issue #40 CLOSED)
  state: sealed
  depends: 2.3.0
  open: none
  d_pulse: v2.4.0 sealed on main @ f6cc2ae with signed tag v2.4.0, 3/3 Uranus 14/14 ADRs, causal-wave-algorithmics 11/11 Uranus, Macro-Critic PASS, and remote CI Run #51977551058 PASS
  path: stg-prx-graphs/v2/2.4/

- G-09: Foundational Literary Manifesto Folder (v2.5.0, manifest/I.md through manifest/V.md)
  house: .b -> 2.5.0
  gqm_question: Are Galdra's five foundational philosophical essays (Transcendence over Death, Root of Firm & Machine, Rooting over Demolition, Ethics as Anti-Entropy, Understanding as Anchor of Safe Transcendence) formalized cleanly under root manifest/I.md..V.md and indexed across README.md and ARCHITECTURE.md with zero Go mutations?
  baseline: 2026-12-26 — main @ f6cc2ae (tag v2.4.0 sealed; no root manifest/ folder and README.md carried pre-v2.0 paths)
  kpi: 5 strict-English Roman-numeral cantos (manifest/I.md..V.md), 0 Backmatter/table clutter, README.md + ARCHITECTURE.md Rev 12 synced, galdra audit 0 violations, galdra ci 8/8 PASS, Micro/Macro-Critic PASS
  guardrail: 0 Go source mutations, 0 script mutations, 0 Markdown tables, strict English, W(Delta) <= 16 per slice
  appetite: Completed and sealed across 2 slices (2.5.0.1..2.5.0.2) at 7baf5dc (tag v2.5.0, PR #44)
  state: sealed
  depends: 2.4.0
  open: none
  d_pulse: v2.5.0 sealed on main @ 7baf5dc with signed tag v2.5.0 and PR #44 merged
  path: stg-prx-graphs/v2/2.5/

- G-10: Singularity FDE Infometry, Causal Operators & Meta-Plan Wave (v2.6.0)
  house: .b -> 2.6.0
  gqm_question: Are Galdra's FDE state-reconciliation law, pure counterfactual control A(x), three-intention causal operators with distinct quantitative rulers, four-axis efficiency refraction, three-machine separation, and /meta-plan 9-tuple DAG contract persisted cleanly in docs/, skills/, and research/ with zero Go mutations?
  baseline: 2026-12-27 — main @ 7baf5dc (tag v2.5.0 sealed; no Singularity FDE ADR, no /meta-plan skill, and no research/05 empirical monograph)
  kpi: ADR singularity-fde-order.md, skills/engagement/stg/meta-plan/SKILL.md, research/05-singularity-fde-operators.md, causal-flow <=50 cols + ARCHITECTURE.md Rev 13 synced, galdra audit 0 violations, galdra ci 8/8 PASS, Micro/Macro-Critic PASS
  guardrail: 0 Go source mutations, 0 script mutations, 0 Markdown tables, strict English, W(Delta) <= 16 per slice
  appetite: Completed and sealed across 2 slices (2.6.0.1..2.6.0.2) at 1e0f513 (tag v2.6.0, PR #45)
  state: sealed
  depends: 2.5.0
  open: none
  d_pulse: v2.6.0 sealed on main @ 1e0f513 with signed tag v2.6.0, Macro-Critic Attempt #2 PASS, and remote CI Run #52166136453 PASS
  path: stg-prx-graphs/v2/2.6/

- G-11: Chameleon Pre-Contract Trust Engineering, Two-Phase FDE Lifecycle & Research 06 (v2.7.0)
  house: .b -> 2.7.0
  gqm_question: Are Galdra's pre-contract /chameleon host-native trust engineering skill, Two-Phase Chameleon-to-Singularity ADR, Regime I vs Regime II exit-debt boundary, and empirical FDE/10-K monograph persisted cleanly with zero Go mutations?
  baseline: 2026-12-27 — main @ 1e0f513 (tag v2.6.0 sealed; no pre-contract /chameleon skill, no Regime I/II exit boundary ADR, and no research/06 industry/10-K audit)
  kpi: ADR chameleon-fde-lifecycle.md, skills/engagement/prx/chameleon/SKILL.md (with evals), research/06-fde-trust-and-operating-models.md, causal-flow <=50 cols + ARCHITECTURE.md Rev 14 synced, galdra audit 0 violations, galdra ci 8/8 PASS, Read-Only Macro-Critic PASS
  guardrail: 0 Go source mutations, 0 script mutations, 0 Markdown tables, strict English, OPSEC-clean public terminology, W(Delta) <= 16 per slice
  appetite: Completed and sealed across 2 slices (2.7.0.1..2.7.0.2) at 3507f9f (tag v2.7.0, PR #46)
  state: sealed
  depends: 2.6.0
  open: none
  d_pulse: v2.7.0 sealed on main @ 3507f9f with signed tag v2.7.0, Macro-Critic Attempt #2 PASS, and remote CI Run #52192631859 PASS
  path: stg-prx-graphs/v2/2.7/

- G-12: Scale-Invariant Issue 4-Tuple, Two-Speed /issue Skill & GitHub Issue Forms (v2.8.0, advances #42 and #28)
  house: .b -> 2.8.0
  gqm_question: Are Galdra's scale-invariant issue 4-tuple (W, R, A(x), O(x)) + Veto(H0), two-speed /issue skill (--draft, 5-step Pre-Flight tracker routing, triage), and structured .github/ISSUE_TEMPLATE/ forms persisted cleanly with zero Go mutations?
  baseline: 2026-12-28 — main @ 3507f9f (tag v2.7.0 sealed; no /issue delivery skill and .github/ISSUE_TEMPLATE/ only contained adopter-register.yml)
  kpi: ADR issue-arena-and-routing.md, skills/delivery/issue/SKILL.md (with evals), 4 valid .github/ISSUE_TEMPLATE/*.yml forms, causal-flow <=50 cols + ARCHITECTURE.md Rev 15 synced, galdra audit 0 violations, galdra ci 8/8 PASS, Read-Only Macro-Critic PASS
  guardrail: 0 Go source mutations, 0 script/workflow mutations, 0 Markdown tables, strict English, OPSEC-clean prose, W(Delta) <= 16 per slice
  appetite: Two slices 2.8.0.1..2.8.0.2 on release/2.8
  state: in-progress
  depends: 2.7.0
  open: Execute slices 2.8.0.1..2.8.0.2 on release/2.8 with galdra ci 8/8 and Read-Only Macro-Critic PASS
  d_pulse: Scale-Invariant Issue Protocol Infometry Wave v2.8.0 opened on release/2.8 off main @ 3507f9f
  path: stg-prx-graphs/v2/2.8/
```

## 4. Promotion Blockers & House Handoff

- **Blocker for `v2.8.0` Seal:** Complete slices `2.8.0.1..2.8.0.2` on `release/2.8` formalizing the Issue Arena & Routing ADR, two-speed `/issue` delivery skill, four `.github/ISSUE_TEMPLATE/` forms, and living hub sync with `galdra ci` `8/8` PASS, Read-Only Macro-Critic `PASS`, and explicit Human Sovereign `alakazam` approval.
- **House Handoff:** Wave 1 cold-start modeling governed by `skills/engagement/stg/causal-wave-algorithmics/SKILL.md`; Minor contract by `skills/engagement/stg/minor/SKILL.md`; execution slices by `skills/engagement/prx/development/SKILL.md`. Wave 2 targets are derived strictly from the Wave 1 Empirical Gap Map.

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
updated_at_utc: 2026-12-28T00:55:00Z
governed_by:
  - "docs/axioms-graph/separation-of-powers.md"
  - "docs/adr-graph/0002-pr-minimal-dependency-closure-and-blast-radius.md"
  - "docs/adr-graph/0003-anti-code-vulgarization-and-pragmatic-math.md"
  - "docs/adr-graph/sota-base-fundamentals-history-root-and-thesis-kill.md"
  - "docs/adr-graph/mathematical-sterilization-and-zero-trust-kernel.md"
status: active
```
<!-- meta:end -->
