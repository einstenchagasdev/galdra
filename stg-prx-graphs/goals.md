# Galdra — Strategic Goals Radar

> Scope: Plane 1 living organizational radar projecting Galdra odometer state $(a, b, c, d)$, WIP locks, Major private-to-public graduation boundary, Official-Sources-Only WebSearch law, GQM KPIs, guardrails, and Plane 2 house handoffs without duplicating internal specs.

## 1. Epoch Baseline & Concurrency State

- **Sealed Main Baseline:** `1.1.0` (Published public release `v1.1.0` at `a0dae5e`, GitHub Actions Run `50931112667` PASS, double-build SHA-256 verified)
- **Active Minor In Flight:** `1.2.0` (`1.2.0.1`..`1.2.0.5` — Annotated PR Blast-Radius Tree, Anti-Code-Vulgarization ADRs, and Incremental `init`/`rec`/`hrc`/`eng`/`full` Restoration)
- **Versioning & PR Law (ADR 0002):** Every Pull Request represents 1 resolved problem with Minimal Cohesive Dependency Closure and displays its Annotated Blast-Radius Tree (`galdra pr preview`) for Human Sovereign Approval.
- **Anti-Vulgarization & Math Law (ADR 0003):** Invariant-first reuse, categorical grouping once `internal/` exceeds 12 packages, pragmatic minimum math (Boolean/FSM/order invariants, optional Lean 4 on VPS), and explicit `[EMPIRICAL]` vs `[AUTHORIAL HYPOTHESIS]` separation.
- **Active WIP Lock:** `WIP = 1` (Nephele child fabrication paused until further notice).

## 2. Strategic Diagnosis (Rumelt Kernel)

- **Diagnosis:** Unannotated multi-problem PRs erode human review comprehension, and operational commands (`galdra init`, `galdra rec wfull`, `galdra hrc wfull`, `galdra eng wfull`, `galdra full`) need restoration without bloating any single PR with premature unused dependencies.
- **Guiding Policy:** Enforce `1 PR = 1 resolved problem` across 5 focused Odometer slices (`1.2.0.1` Annotated Blast-Radius Tree + Governance ADRs; `1.2.0.2` `galdra init`; `1.2.0.3` `galdra rec wfull`; `1.2.0.4` `galdra hrc wfull`; `1.2.0.5` `galdra eng wfull` + `galdra full`).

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
  d_pulse: v1.1.0 sealed, tagged, published, and installed on host
  path: stg-prx-graphs/v1/1.1/

- G-03: Establish Annotated PR Blast-Radius Governance & Restore Operational Pipeline (v1.2.0)
  house: .b -> 1.2.0
  gqm_question: Does every PR enforce Minimal Cohesive Dependency Closure with an Annotated Blast-Radius Tree, and do init, rec wfull, hrc wfull, eng wfull, and full restore cleanly across sequential human-approved PRs?
  baseline: 2026-12-22 — v1.1.0 sealed on main; PR #3 closed to eliminate 43-file bloat
  kpi: 5 human-approved focused PRs (1.2.0.1..1.2.0.5), 100% pass on go test -race and galdra ci, Uranus Gate C 14/14 on ADRs 0002 & 0003, and Read-Only Critic PASS per slice
  guardrail: 0 third-party Go deps, <= 12 flat packages in internal/ before categorical grouping, 0 speculative unused dependencies per PR
  appetite: 5 atomic Dev Odometer PR slices (1.2.0.1 to 1.2.0.5)
  state: in_progress
  depends: 1.1.0
  open: PR #5 (1.2.0.2 — Restore galdra init with Minimal Cohesive Dependency Closure)
  d_pulse: 1/5 slices merged (PR #4 1.2.0.1 merged; 1.2.0.2 in progress)
  path: stg-prx-graphs/v1/1.2/
```

<!-- meta:start -->
```yaml
id: GALDRA-STG-GOALS-RADAR
title: "Galdra — Strategic Goals Radar"
node_type: hub
layer: estratografia
mutability: living
domain: galdra
created_at_utc: 2026-12-19T03:05:00Z
updated_at_utc: 2026-12-22T00:42:00Z
governed_by:
  - "docs/axioms-graph/separation-of-powers.md"
  - "docs/adr-graph/0002-pr-minimal-dependency-closure-and-blast-radius.md"
  - "docs/adr-graph/0003-anti-code-vulgarization-and-pragmatic-math.md"
status: active
```
<!-- meta:end -->
