# Galdra — Strategic Goals Radar

> Scope: Plane 1 living organizational radar projecting Galdra odometer state $(a, b, c, d)$, WIP locks, Major private-to-public graduation boundary, Official-Sources-Only WebSearch law, GQM KPIs, guardrails, and Plane 2 house handoffs without duplicating internal specs.

## 1. Epoch Baseline & Concurrency State

- **Sealed Main Baseline:** `1.0.0` (Published public release `v1.0.0` at `f26a9b5`, GitHub Actions Run `50913161688` PASS, double-build SHA-256 verified)
- **Active Minor In Flight:** `1.1.0` (`1.1.0.1` — Non-blocking Self-Update & Harness Sync FSM)
- **Versioning Law:** Minor (`.b`), Patch (`.c`), and Dev (`.d`) transitions follow the Odometer state machine; Major (`a.`) is governed strictly by crossing the private-to-public or breaking contract boundary.
- **Active WebSearch Law:** Active websearch is restricted strictly to official corporate engineering documentation, international standards, and peer-reviewed academic papers.
- **Active WIP Lock:** `WIP = 1` (Nephele child fabrication paused until further notice).

## 2. Strategic Diagnosis (Rumelt Kernel)

- **Diagnosis:** Installed Galdra binaries and decoupled skills across local hosts and Antigravity (`agy`) harnesses drift silently whenever a new Galdra release ships, unless the control plane offers a safe, non-blocking, cryptographically verified update prompt similar to `agy`.
- **Guiding Policy:** Implement a deterministic finite-state-machine updater (`internal/updater/`) with 24h TTL caching, TTY-only prompting (zero CI/JSON disruption), SHA-256 verification against `SHA256SUMS`, atomic replacement, and an `agy` `SessionStart` hook, proven by both happy-path and adversarial red-team Docker tests recorded infometrically.

## 3. Active Objectives (`G-01` to `G-02`) — GQM KPIs, Guardrails & Appetite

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
  baseline: 2026-12-21 — v1.0.0 sealed on main; no self-update command or harness check exists
  kpi: 100% pass on unit FSM tests, 6/6 happy-path + adversarial Docker clean-room tests (agy-sandbox:trixie), galdra ci 8/8 PASS, and Read-Only Critic PASS
  guardrail: 0 third-party Go deps, 0 prompts emitted when CI=true or --json, 0 binary mutation on SHA-256 mismatch or downgrade
  appetite: 1 atomic Minor slice (1.1.0.1) + infometric test ledger
  state: sealed
  depends: 1.0.0
  open: execute frozen stg-prx-graphs/v1/1.1/1.1.0.1-stg.md and seal 1.1.0.1-prx.md
  d_pulse: 1/1 slices sealed (1.1.0.1-prx.md Critic PASS + 6/6 Docker clean-room PASS)
  path: stg-prx-graphs/v1/1.1/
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
updated_at_utc: 2026-12-21T23:48:00Z
governed_by:
  - "docs/axioms-graph/separation-of-powers.md"
  - "skills/engagement/stg/goals/SKILL.md"
status: active
```
<!-- meta:end -->
