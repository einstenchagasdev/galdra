# Galdra — Strategic Goals Radar

> Scope: Plane 1 living organizational radar projecting Galdra odometer state $(a, b, c, d)$, WIP locks, Major private-to-public graduation boundary, Official-Sources-Only WebSearch law, GQM KPIs, guardrails, and Plane 2 house handoffs without duplicating internal specs.

## 1. Epoch Baseline & Concurrency State

- **Sealed Main Baseline:** `1.1.0` (Published public release `v1.1.0` at `a0dae5e`, GitHub Actions Run `50931112667` PASS, double-build SHA-256 verified; patches `1.1.1`..`1.1.4` subsequently merged on `main` via PR #10..#13)
- **Active Minor In Flight:** `1.2.0` (Merged on `main @ c37fea9`: PR #4 `1.2.0.1`, PR #5 `1.2.0.2`, PR #7 Strategic Refraction ADR, PR #8 `1.2.0.3`, PR #9 `1.2.0.4`, PR #14 `1.2.0.5`, PR #16 `1.2.0.6`..`1.2.0.24`, and PR #17 `1.2.0.25`..`1.2.8.32`)
- **Versioning & PR Law (ADR 0002 + Empirical PR Bounds):** Every Pull Request represents 1 orthogonally refracted (or causally coupled summed) problem satisfying Empirical SmartBear/Google PR Bounds (`<= 10` semantic code files AND `<= 400` executable production SLOC, with typed `google_lsc_mechanical_refactor` and `lean4_machine_checked_proof` exceptions) and displays its Canonical PR Identity Card, Semantic Leaf Diff, and Annotated Blast-Radius Tree (`galdra pr preview` / `galdra pr review`) for Human Sovereign Approval (`alakazam`).
- **Anti-Vulgarization & Math Law (ADR 0003):** Invariant-first reuse, categorical grouping once `internal/` exceeds 12 packages (currently `10` flat packages), pragmatic minimum math (Boolean/FSM/order invariants, optional Lean 4 on VPS), and explicit `[EMPIRICAL]` vs `[AUTHORIAL HYPOTHESIS]` separation.
- **Active WIP Lock:** `WIP = 1` (Nephele child fabrication paused until further notice).

## 2. Strategic Diagnosis (Rumelt Kernel)

- **Diagnosis:** Oversized multi-package PRs erode human review comprehension and hide cross-cutting coupling; operational commands (`galdra rec`, `galdra hrc`, `galdra eng`, `galdra full`) must be restored through orthogonally refracted `.d` slices governed by active skills and mechanical blast-radius sensors.
- **Guiding Policy:** Apply Strategic Refraction ($M = \sum c_i e_i$) to decompose `v1.2.0` into small, verifiable `.d` slices obeying Empirical SmartBear/Google PR Bounds (`<= 10` semantic code files AND `<= 400` executable SLOC, with typed LSC/Lean exceptions), pairing governance/sensor hardening with sequential restoration of `rec`, `hrc`, `eng`, and `full`.

## 3. Active Objectives (`G-01` to `G-03`) — GQM KPIs, Guardrails & Appetite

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

- G-03: Establish Strategic Refraction Governance & Restore Operational Pipeline (v1.2.0)
  house: .b -> 1.2.0
  gqm_question: Does every PR enforce Empirical PR Bounds (<= 10 semantic files, <= 400 executable SLOC) with an Annotated Blast-Radius Tree, and do init, rec, hrc, eng, and full restore cleanly across orthogonally refracted human-approved .d slices?
  baseline: 2026-12-22 — v1.1.0 sealed on main; PR #4 (1.2.0.1), PR #5 (1.2.0.2 init), and PR #7 (Strategic Refraction ADR) merged
  kpi: 100% pass on go test -race and galdra ci per .d slice, <= 10 semantic files & <= 400 executable SLOC per PR (with typed LSC/Lean exceptions), Read-Only Critic PASS per slice, and full Conservation of Intent upon v1.2.0 seal
  guardrail: 0 third-party Go deps, <= 12 flat packages in internal/ before categorical grouping, 0 speculative unused dependencies per PR
  appetite: Orthogonally refracted Dev Odometer .d slices (1.2.0.1..1.2.8.32+)
  state: in-progress
  depends: 1.1.0
  open: Frontier roadmap slices (galdra lease + AST lock, go/types apidiff, local merge queue bisection, SLSA v1.2) and refracted galdra rec/hrc/eng/full operational pipeline slices (or seal v1.2.0 Governance Foundation and open v1.3.0)
  d_pulse: 1.2.0.1-1.2.0.24 (PR #16 @ a819f07) and 1.2.0.25-1.2.8.32 (PR #17 @ c37fea9) merged on main: Semantic Conservation + 2D Product Odometer + 21/21 Lean 4.37.1 theorems, <5s pr short + [FORMAL] + micro color + robotic receipt, scoreboard + zero-DB adopter ledger, native Go PreInvocation/Stop/Sec/Doctor/Install hooks, guarded galdra dag prune, 3 Uranus Gate C ADRs, 37/37 Clean-Room Adversarial Docker probes, and 9/9 External OSS DAG Docker checks on tailscale/golink; 1.2.9.32 pins Actions v7 and syncs radar
  path: stg-prx-graphs/v1/1.2/
```

## 4. Promotion Blockers & House Handoff

- **Blocker for `v1.2.0` Seal:** Either seal `v1.2.0` as the completed Governance, Formal Proofs & Native Hooks Foundation (opening `v1.3.0` for `rec`/`hrc`/`eng`/`full` + Frontier Roadmap) or continue delivering orthogonally refracted `.d` slices on `release/1.2` under `skills/engagement/prx/development/SKILL.md` with Read-Only Critic `PASS` (`skills/engagement/critic/read-only-audit/SKILL.md`).
- **House Handoff:** New Minor planning delegates to `skills/engagement/stg/minor/SKILL.md`; production defects on `main` delegate to `skills/engagement/prx/patch/SKILL.md`; `.d` slices delegate to `skills/engagement/prx/development/SKILL.md`.

## 5. Explicit Non-Goals & Reconsideration Triggers

- **No Nephele Child Fabrication During `v1.2.0`:** Paused until the user explicitly lifts the WIP lock after `galdra` operational commands stabilize.
- **No Premature Multi-Harness Propagation Without Lease Isolation:** Coordinate multi-harness work after cross-harness `galdra lease` + AST Diff Intent Lock lands.

<!-- meta:start -->
```yaml
id: GALDRA-STG-GOALS-RADAR
title: "Galdra — Strategic Goals Radar"
node_type: hub
layer: estratografia
mutability: living
domain: galdra
created_at_utc: 2026-12-19T03:05:00Z
updated_at_utc: 2026-12-25T15:10:00Z
governed_by:
  - "docs/axioms-graph/separation-of-powers.md"
  - "docs/adr-graph/0002-pr-minimal-dependency-closure-and-blast-radius.md"
  - "docs/adr-graph/0003-anti-code-vulgarization-and-pragmatic-math.md"
  - "docs/adr-graph/strategic-refraction-over-minor-atomization.md"
  - "docs/adr-graph/empirical-pr-bounds-and-mechanical-exceptions.md"
  - "docs/adr-graph/judiciary-seal-integrity-and-remote-only-uncertified.md"
  - "docs/adr-graph/semantic-leaf-diff-and-pr-review-contract.md"
  - "docs/adr-graph/branch-only-engineering-and-personal-features-isolation.md"
  - "docs/adr-graph/intermediate-branch-ci-flow-fsm-and-isolated-test-profiles.md"
  - "docs/adr-graph/unabbreviated-trees-operation-purity-and-subbranch-dag.md"
  - "docs/adr-graph/legislative-mode-and-phi-scheduling.md"
  - "docs/adr-graph/semantic-conservation-pr-as-approval-and-stale-base.md"
  - "docs/adr-graph/git-native-zero-db-adopter-ledger.md"
  - "docs/adr-graph/algorithmic-epistemology-uncertainty-to-verifiable-proof.md"
  - "docs/adr-graph/pre-main-reversible-dag-pruning-and-2d-odometer.md"
  - "docs/adr-graph/quota-aware-multi-account-fallback-and-low-cost-test-cascade.md"
status: active
```
<!-- meta:end -->
