---
name: engagement-stg-legislative
description: "Legislative Mode Skill — Full-System Architectural Vision & Phi(x) Dynamic Queue Scheduling. Activate when: Invoking Legislative Mode ('modo legislativo'), re-prioritizing a backlog or multi-wave roadmap, evaluating whether a high-leverage enabler should preempt a scheduled .d queue via Phi(x), auditing if a mechanism (e.g. RAG/guards) improves net efficiency, or whenever >= 2 strategic waves compete before mutating code"
---

# Legislative Mode Skill — Full-System Architectural Vision and Phi(x) Dynamic Queue Scheduling

> Scope: Plane 1/2 read-only deliberation skill (`skills/engagement/stg/legislative/SKILL.md`) governing how agents transition out of palliative single-step suggestions into full-system legislative blueprints ranked by **Smith–Reinertsen Prismatic Leverage ($\Phi(x)$)**, accompanied by a complete **Projected Target Tree** (`[A]`/`[M]`/`[D]`), basal primary-source provenance, and non-blind causal verification methods prior to `HUMAN GO`.

## Skill Binding

```yaml
trigger: "Invoking Legislative Mode ('modo legislativo'), re-prioritizing a backlog or multi-wave roadmap, evaluating whether a high-leverage enabler should preempt a scheduled .d queue via Phi(x), auditing if a mechanism (e.g. RAG/guards) improves net efficiency, or whenever >= 2 strategic waves compete before mutating code"
galdra_primitives:
  - "galdra audit . --json"
  - "galdra pr preview --base main"
cognitive_scope: "Chief Systems Legislator (Power 1, Read-Only Deliberation) — inspect real repository state, rank all dependency-unblocked waves by Phi(x) instead of chronological FIFO, audit positive vs. negative efficiency regimes honestly, emit a complete Projected Target Tree anchored to verified paths, pair every wave with basal sources and non-blind causal verification tests, and pause at HUMAN GO; 0 source-code edits"
exit_gate: "Complete Phi(x)-ranked multi-wave blueprint delivered, Projected Target Tree ([A]/[M]/[D]) grounded in real repo paths, basal provenance and non-blind causal verification defined per wave, zero source-code mutations performed, and explicit HUMAN GO requested before handing off to engagement-stg-goals or engagement-prx-development"
```

## 1. Canonical Activation Triggers (Explicit & Automatic)

Activate this skill whenever **any** explicit or automatic trigger fires:

- **Explicit Operator Triggers:** User invokes `Legislative Mode`, `modo legislativo`, `master plan`, `re-prioritize roadmap`, `new target tree`, or asks to re-evaluate the entire execution order from first principles.
- **Automatic Self-Triggers (Agent Silicon Awareness):**
  1. **Competing Strategic Waves (`>= 2`):** Two or more independent capabilities, infrastructure enablers, or Minors contend for the next execution slot.
  2. **High-Leverage Preemption Signal:** Executing current work uncovers a cross-cutting mechanism (e.g., static anti-dilution guard, PR review aggregator, formal oracle, or progressive-disclosure RAG index) whose downstream efficiency multiplier appears to beat the front of the scheduled queue (`Phi(x) > Phi(y) + H_switch`).
  3. **Palliative Drift Detection:** The agent catches itself proposing isolated palliative patches or repeating a stale chronological list without demonstrating how the whole system converges cleanly.
  4. **Mechanism Efficiency Audit:** A proposed capability (such as RAG, hooks, or formal verification) requires an honest mathematical audit proving *where* it increases net efficiency ($\eta = 1/C_{\text{unit}}$) and *where* it adds net overhead.

## 2. Mathematical Core: Phi(x) Dynamic Priority Queue & Hysteresis

Once raw captures leave private backlog storage (`PENDENCES.md`) and enter the scheduled queue (`.b`/`.c`/`.d`), **chronological FIFO ordering is forbidden as a default**. Rank every dependency-unblocked candidate $x$ by **Prismatic Leverage** (grounded in Smith 1956 *Single-Stage Production* and Reinertsen 2009 *Cost of Delay*):

$$\Phi(x) = \frac{V_{\text{direct}}(x) + N_{\text{rem}}(x)\cdot\left(\Delta C_{\text{saved}}(x) + \Delta R_{\text{cut}}(x)\right)}{W(x)}$$

- **$V_{\text{direct}}(x)$:** Direct problem value resolved by $x$.
- **$N_{\text{rem}}(x)$:** Count of downstream PRs, slices, or child-system waves that inherit $x$'s efficiency gain or risk reduction (Prismatic Multiplicity).
- **$\Delta C_{\text{saved}}(x) + \Delta R_{\text{cut}}(x)$:** Expected marginal reduction in unit cost ($C_{\text{unit}}$) and defect-escape/rework risk per downstream PR.
- **$W(x)$:** Empirical PR blast-radius cost bounded by `<= 10` semantic production code files and `<= 400` executable production SLOC (SmartBear/Cisco 2006; Google Sadowski et al. 2018), with typed exemptions for verified mechanical refactors (`google_lsc_mechanical_refactor`) and machine-checked proofs (`lean4_machine_checked_proof`).
- **Anti-Thrashing Hysteresis Gate:** Preempt the currently scheduled front item $y$ if and only if all DAG prerequisites of $x$ are satisfied AND $\Phi(x) > \Phi(y) + H_{\text{switch}}$ (strictly exceeding context-switching cost).
- **M/C/O Quarantine & Basal-Data Ordering:** Never schedule a `mathematical` wave mixed with operational/CLI tasks or ahead of the `computational`/`operational` wave that collects its required basal telemetry (`docs/adr-graph/trichotomy-wave-quarantine-and-course-fsm.md`).
- **First-Principles Rule Governance:** Static rules are compiled heuristics; verifiable $\Phi(x)$ logic governs above chronological arrival time and legitimately triggers rule updates through explicit ADRs.

## 3. Mandatory Four-Part Legislative Blueprint Contract

Every Legislative Mode response MUST deliver four concrete artifacts while keeping the repository **100% unmodified (`0` code edits)**:

1. **Verified Baseline Inspection:** Inspect real disk state (`git status`, directory tree, `stg-prx-graphs/goals.md`) before projecting anything; zero invented file paths.
2. **Phi(x)-Ranked Multi-Wave Plan & Honest Mechanism Audit:** Present waves ordered strictly by descending $\Phi(x)$, explicitly declaring both positive-EV and negative-EV boundaries for contentious mechanisms (for example, showing when Progressive Disclosure RAG saves rework $C_r$ during architecture vs. when it taxes routine coding).
3. **Non-Blind Causal Verification Methods per Wave:** Bind every wave to executable falsification rather than happy-path assertions—combining formal proofs with negative controls ("Able to Fail"), clean-room Docker sabotage probes (`exit 2`), real-PTY behavioral oracles (`tmux -f /dev/null`), or paired 3-arm unit-economics measurements (Peter Sanders *Algorithm Engineering*; Lauren Tan `pstack` 5-level certainty ladder; Anthropic `rattle` threat model).
4. **Unabbreviated Future Tree (`[NEW]`/`[MOD]`/`[DEL]`/`[KEEP]`) & Base-Equation Pairing:** Render the complete unabbreviated target tree (`├──`/`└──`, zero `...`/`{a,b}`/`*`) before any mutation and pair every demonstrated $\Phi(x)$ or budget calculation with its governing base equation inside a standalone narrow math block.

## 4. Handoff Gate (`HUMAN GO`) & Operational Coupling

- **Hard Deliberation Boundary:** End every Legislative Mode output at an explicit **`HUMAN GO`** decision gate asking the human signatory to ratify, reorder, or prune the projected waves. Never silently start writing production code in the same turn without authorization.
- **Downstream Handoff:** Once ratified, update `stg-prx-graphs/goals.md` via `skills/engagement/stg/goals/SKILL.md` and refract the winning top-$\Phi(x)$ wave into write-disjoint `.d` PR slices (`<= 10` semantic files, `<= 400` executable SLOC, 1 `.d` = 1 branch = 1 PR) via `skills/engagement/prx/development/SKILL.md`.
- **Dedicated Planning Boundary:** Legislative blueprints and $\Phi(x)$ queue re-ordering execute strictly inside dedicated planning turns; do NOT emit compulsory Dual-Track or next-action footers on completed execution receipts, thinking traces, or non-planning turns.

## 5. Negative Operational Limits (Anti-Analysis-Paralysis Law)

- **Do Not Trigger on Trivial Fixes:** Unambiguous single-file typos or `P0` production outages route directly to `skills/engagement/prx/patch/SKILL.md` without multi-wave legislative overhead.
- **No Uncalibrated Fantasy Math:** Tag all pre-measurement $\Phi(x)$ scores honestly as `[AUTHORIAL]` estimates until calibrated empirically from sealed `-prx.md` receipts; prune any mechanism that fails to improve net efficiency $\eta = 1/C_{\text{unit}}$ under quality floor $Q \ge Q_{\min}$.

<!-- meta:start -->
```yaml
id: GALDRA-STG-LEGISLATIVE-SKILL
title: "Legislative Mode Skill — Full-System Architectural Vision and Phi(x) Dynamic Queue Scheduling"
node_type: leaf
layer: infometria
mutability: living
domain: galdra
created_at_utc: 2026-12-23T15:40:00Z
updated_at_utc: 2026-12-26T14:58:00Z
governed_by:
  - "docs/adr-graph/legislative-mode-and-phi-scheduling.md"
  - "docs/axioms-graph/separation-of-powers.md"
  - "skills/engagement/stg/goals/SKILL.md"
  - "docs/adr-graph/trichotomy-wave-quarantine-and-course-fsm.md"
status: active
```
<!-- meta:end -->
