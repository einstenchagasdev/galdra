# Legislative Mode and Phi-Driven Dynamic PR Scheduling

> Upward: `ARCHITECTURE.md` · Scope: normative governance decision establishing a dedicated **Legislative Mode** (`skills/engagement/stg/legislative/SKILL.md`) and replacing chronological FIFO scheduling with **Smith–Reinertsen Prismatic Leverage ($\Phi(x)$)** dynamic priority queuing across Galdra and child systems.

- **Status:** Accepted
- **Date:** 2026-12-23
- **Decision Class:** Class 2 (Reversible Governance & Scheduling Standard)
- **Named Decision Maker:** Staff Systems Architect (`einstenchagasdev`)
- **Authority:** Human Sovereign Signatory (`docs/axioms-graph/separation-of-powers.md`)

## Y-Statement Executive Summary

In the context of sequencing multi-wave engineering roadmaps and Pull Request slices after raw problems exit private capture (`PENDENCES.md`), facing suboptimal chronological FIFO execution and recurring palliative single-step proposals that ignore downstream efficiency multipliers, we decided for a canonical **Legislative Mode** paired with **Smith–Reinertsen Prismatic Leverage ($\Phi(x)$)** dynamic priority scheduling and neglected chronological FIFO queues ($H_0$) and ad-hoc mid-execution re-scoping, to maximize systemic efficiency and risk reduction across remaining PRs with full projected tree visibility before mutating code, accepting deliberate upfront architectural deliberation and hysteresis gating overhead.

## Context & Drivers

- `[OBSERVED]` Chronological FIFO ordering of scheduled `.c`/`.d` PRs forces high-leverage infrastructure, verification guards, or review accelerators to wait behind earlier-planned feature slices, imposing a cumulative efficiency and risk tax across every downstream PR executed in the meantime.
- `[OBSERVED]` Without an explicit deliberation boundary, coding agents tend to propose isolated palliative patches or repeat stale queue items without showing the complete projected system tree, primary-source grounding, or non-blind causal verification plan.
- `[OBSERVED]` Operations-research scheduling theory proves that sequencing jobs by Cost of Delay divided by size minimizes total waiting loss (Wayne E. Smith, 1956, *Various Optimizers for Single-Stage Production*, Naval Research Logistics Quarterly; Donald G. Reinertsen, 2009, *The Principles of Product Development Flow*).
- `[AUTHORIAL]` Static execution rules are compiled heuristics; when formal downstream efficiency calculations ($\Phi(x)$) demonstrate superior systemic leverage above switching cost, logic must legitimately govern and re-order the queue without collapsing into ad-hoc thrashing.
- **Ranked Drivers:** (1) Minimize cumulative downstream rework and defect-escape risk across all remaining PRs ($N_{\text{rem}}$); (2) Separate zero-mutation strategic legislation from bounded tactical execution (`separation-of-powers.md`); (3) Prevent arbitrary priority thrashing via an explicit hysteresis threshold ($H_{\text{switch}}$).

## Considered Options & Null Hypothesis Defeat

- **H0 (Status Quo — Chronological FIFO Minor Queue & Inline Patch Suggestions):** Good: zero scheduling math and simple linear progression. Bad: pays an avoidable efficiency tax across all downstream slices whenever a small high-leverage enabler (e.g., static anti-dilution guard or PR review engine) waits behind earlier items, and tempts agents into palliative single-step recommendations without whole-system visibility. Defeated by Smith–Reinertsen Cost-of-Delay optimality and observed operational friction.
- **Option 1 (Unbounded Ad-Hoc Preemption During Execution):** Good: reacts immediately to newly discovered ideas. Bad: causes priority thrashing, violates frozen `.d` write scopes, mixes deliberation with code mutation, and hides cumulative architectural impact from the human signatory.
- **Option 2 (Chosen — Canonical Legislative Mode + $\Phi(x)$ Dynamic Priority Queue with Hysteresis):** Good: isolates read-only multi-wave deliberation under explicit activation triggers (`skills/engagement/stg/legislative/SKILL.md`), ranks dependency-unblocked candidates by $\Phi(x) = (V_{\text{direct}}(x) + N_{\text{rem}}(x)\cdot(\Delta C_{\text{saved}}(x) + \Delta R_{\text{cut}}(x))) / W(x)$, preempts only when $\Phi(x) > \Phi(y) + H_{\text{switch}}$, and demands a complete projected target tree plus non-blind causal verification proofs before `HUMAN GO`. Bad: requires honest estimation of $N_{\text{rem}}$ and adds a deliberation turn when genuinely competing waves emerge.

## Decision Outcome & Optional Topological Delta

We will adopt **Legislative Mode** (`skills/engagement/stg/legislative/SKILL.md`) as Galdra's canonical deliberation protocol and **Prismatic Leverage ($\Phi(x)$)** as the governing priority function for scheduled `.c`/`.d` queues once raw items exit capture. Legislative Mode runs strictly read-only (`0` source-code mutations), computes $\Phi(x)$ across competing waves—including auditing whether optional subsystems such as Progressive Disclosure RAG indexes yield positive or negative net efficiency—and emits a complete projected target tree (`[A]`/`[M]`/`[D]`), primary-source citations, and non-blind causal verification methods (formal proof negative controls, clean-room Docker sabotage probes, real-PTY oracles, or paired unit-economics benchmarks) prior to requesting `HUMAN GO`.

## Consequences, Negative Limits & Security Surface Delta

- **Positive:** Eliminates silent FIFO efficiency taxes; gives the human CTO/PM full topological visibility before authorizing new waves; keeps `main` and active branches protected from speculative mid-flight re-scoping; pairs naturally with Universal Minimal-Context Tree Blast Radius and Dual-Track (`.d` vs. `.c`) handoffs.
- **Negative Limits:** Over-invoking Legislative Mode on trivial single-file bugs or unambiguous P0 hotfixes wastes deliberation turns (mitigated by strict anti-paralysis scope bounds); $\Phi(x)$ inputs ($\Delta C_{\text{saved}}, \Delta R_{\text{cut}}$) begin as explicit `[AUTHORIAL]` estimates until calibrated empirically from sealed `-prx.md` receipts.
- **Security Surface Delta ($\Delta\Sigma$):** `N/A — No Trust Boundary Delta` (governance and skill layer only; zero new network endpoints, credentials, or privileged runtime paths).

## Confirmation, Reversal Path & Review Trigger

- **Confirmation:** Mechanically enforced by `TestLegislativeModeSkillAndADRContracts` in `internal/guard/zones_test.go` and `galdra ci` (`ValidateMarkdownTree` verifying skill frontmatter, Backmatter, ADR anchors, and wiring in `AGENTS.md` + `skills/engagement/stg/goals/SKILL.md`).
- **Reversal Path:** Supersede this ADR (`status: superseded`), retire `skills/engagement/stg/legislative/SKILL.md`, and revert `skills/engagement/stg/goals/SKILL.md` to strict chronological sequencing.
- **Review Trigger:** Re-evaluate if two consecutive legislative cycles trigger mid-Minor preemption churn without measurable reduction in review latency or rework across sealed `-prx.md` receipts.

## Causal Graph Links

- **Upward Architecture:** `ARCHITECTURE.md`
- **Governed Skills & Sensors:** `skills/engagement/stg/legislative/SKILL.md`, `skills/engagement/stg/goals/SKILL.md`, `skills/delivery/pr-and-dag/SKILL.md`, `AGENTS.md`, `internal/guard/zones_test.go`
- **Sibling ADRs (zero silent contradiction verified):** `docs/adr-graph/0002-pr-minimal-dependency-closure-and-blast-radius.md`, `docs/adr-graph/0003-anti-code-vulgarization-and-pragmatic-math.md`, `docs/adr-graph/strategic-refraction-over-minor-atomization.md`

<!-- meta:start -->
```yaml
id: GALDRA-ADR-LEGISLATIVE-MODE-PHI
title: "Legislative Mode and Phi-Driven Dynamic PR Scheduling"
node_type: adr
layer: infometria
mutability: living
domain: galdra
created_at_utc: 2026-12-23T15:40:00Z
updated_at_utc: 2026-12-23T19:40:00Z
governed_by:
  - "ARCHITECTURE.md"
  - "docs/axioms-graph/separation-of-powers.md"
  - "docs/adr-graph/strategic-refraction-over-minor-atomization.md"
status: active
```
<!-- meta:end -->
