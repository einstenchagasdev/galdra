# Galdra — Strategic Goals Radar

> Scope: Plane 1 living organizational radar projecting Galdra odometer state $(a, b, c, d)$, WIP locks, Major private-to-public graduation boundary, Official-Sources-Only WebSearch law, GQM KPIs, guardrails, and Plane 2 house handoffs without duplicating internal specs.

## 1. Epoch Baseline & Concurrency State

- **Sealed Baseline:** `0.1.0` -> preparing clean Staff DAG reset for `v1.0.0` graduation (RPC / Control-Plane Plugin System)
- **Versioning Law:** Minor (`.b`), Patch (`.c`), and Dev (`.d`) transitions are governed strictly by the Odometer state machine; Major (`0.x -> 1.0.0`) is governed strictly by crossing the **private-to-public contract line**.
- **Active WebSearch Law:** Active websearch is enabled ONLY for **official corporate engineering documentation**, **international standards (ISO/IEC/IEEE/IETF/NIST/OpenSSF)**, and **peer-reviewed academic papers** — generic SEO blogs, personal tutorials, and unverified forums are prohibited as primary sources.
- **Active WIP Lock:** `WIP = 1` (Strategist owns `goals.md` and frozen `-stg.md`; Execution Worker and Read-Only Critic subagents execute and audit `.d` slices).

## 2. Strategic Diagnosis (Rumelt Kernel)

- **Diagnosis:** Galdra's skills and Go microkernel already pass `galdra ci` locally, but closing `v1.0.0` as an RPC / Control-Plane Plugin System requires (1) a deterministic POSIX installer, upgrader, and child-hook distributor (`scripts/install.sh`), (2) deadlock-free CI `Security Gate (sec)` + `.githooks/commit-msg` enforcement, (3) clean-room Docker proof inside `agy-sandbox:trixie` / `debian:trixie-slim`, and (4) a clean, bisectable, signed Staff Git DAG.
- **Guiding Policy:** Use Nephele as the live Output A child proving ground to surface skill and CI gaps, backport those invariants into Galdra, prove `scripts/install.sh` 2x idempotency + 0-residue uninstall inside clean Docker, and seal a pristine 1-slice-per-commit `v1.0.0` DAG.

## 3. Active Objectives (`G-01` to `G-03`) — GQM KPIs, Guardrails & Appetite

```text
- G-01: Deliver POSIX Installer, Upgrader & Child-Hook Distributor + Hardened CI/Commit Guards (v0.2.0)
  house: .b -> 0.2.0
  gqm_question: Does scripts/install.sh install, upgrade, distribute child hooks, and uninstall galdra + decoupled skills/ idempotently (T(T(x)) == T(x)) with zero residue in clean-room Docker?
  baseline: 2026-12-21 — scripts/install.sh, .githooks/commit-msg, .github/CODEOWNERS, and .github/PULL_REQUEST_TEMPLATE.md not yet materialized
  kpi: 100% pass on galdra ci, zizmor pedantic, negative test on .githooks/commit-msg, and clean-room Docker 2x install + upgrade + child-hook install + 0-residue uninstall
  guardrail: 0 third-party Go deps, 0 unpinned CI actions, 0 OPSEC leaks, 0 residue on --uninstall
  appetite: 1 atomic .d slice (0.2.0.1) executed by Builder subagent and audited by Read-Only Critic subagent
  state: sealed
  open: execute frozen stg-prx-graphs/v0/0.2/0.2.0.1-stg.md and seal 0.2.0.1-prx.md
  d_pulse: 1/1 slices sealed (0.2.0.1-prx.md Critic PASS + Docker clean-room 6/6 PASS)
  path: stg-prx-graphs/v0/0.2/

- G-02: Reset & Rebuild Clean Staff Git DAG (1 Slice/File Per Signed Commit)
  house: .d -> clean genesis DAG
  gqm_question: Does the rebuilt main DAG contain 100% SSH-signed, DCO-signed, 5-dimension bisectable commits with non-1.0 experimental paths excluded via .gitignore?
  baseline: 2026-12-21 — legacy 5-commit history archived safely in ~/archive/galdra-pre-v1-reset-2026-12-21
  kpi: 100% Good git signature + 5-dimension commit-msg compliance + galdra ci green on every commit
  guardrail: 0 loss of archived history and 0 unverified remote pushes without Human Sovereign Signatory
  appetite: 1 clean DAG rebuild sequence after G-01 Critic PASS
  state: candidate
  depends: 0.2.0
  open: complete G-01 and Docker clean-room proof first
  d_pulse: 0/0
  path: stg-prx-graphs/v0/

- G-03: Graduate Galdra v1.0.0 Across Private -> Public Boundary
  house: a. -> 1.0.0 (Private -> Public Major Graduation)
  gqm_question: Is Galdra v1.0.0 publicly auditable, installable via scripts/install.sh, and verified in clean-room Docker + live GitHub Actions?
  baseline: 2026-12-21 — private/pre-1.0 construction
  kpi: Live GitHub Actions Verify + Security Gate green, signed annotated v1.0.0 tag, SHA256SUMS, and clean child-project bootstrap test
  guardrail: 0 4-part SemVer leaks in public manifests and 0 OPSEC leaks
  appetite: 1 Major graduation gate after G-02
  state: candidate
  depends: G-02
  open: freeze v1/1-stg.md upon Human Sovereign Signatory approval
  d_pulse: 0/0
  path: stg-prx-graphs/v1/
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
updated_at_utc: 2026-12-21T18:58:00Z
governed_by:
  - "docs/axioms-graph/separation-of-powers.md"
  - "skills/engagement/stg/goals/SKILL.md"
status: active
```
<!-- meta:end -->
