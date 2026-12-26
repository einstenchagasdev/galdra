# Three-Domain Wave Trichotomy, Mathematical Quarantine, and Constructive Course FSM

> Upward: `ARCHITECTURE.md` · Scope: governance partitioning Galdra waves strictly into Mathematical (`M`), Computational (`C`), or Operational (`O`) classes, enforcing Mathematical Wave Quarantine, requiring empirical basal data prior to opening Mathematical Waves, and embedding the constructive progression (`S0..S7`) for cross-session idempotency.

Date: 2026-12-26 | Status: Accepted

## 1. Y-Statement Executive Summary

In the context of multi-wave planning and execution across Galdra and child systems (`Output A`), facing exponential error amplification and cognitive contamination whenever mathematical modeling is bundled with operational or CLI tasks—or planned without empirical basal data—we will adopt **an Exclusive Three-Domain Wave Trichotomy (`mathematical | computational | operational`), strict Mathematical Wave Quarantine with a Basal-Data Entry Gate, and the eight-stage constructive progression (`S0..S7`) separating `[CALCULATED]`, `[EXPERIMENTAL]`, and `[PROVEN]` truth classes** and neglect both mixed-domain waves ($H_0$) and uniform formal ceremony across operational tasks, to maximize surgical rigor on mathematical foundations while preserving fast delivery cadence on computational and operational slices, accepting sequential wave isolation and deliberate upfront data acquisition before opening any Mathematical Wave.

## 2. Context & Drivers

- `[OBSERVED]` Leslie Lamport (*Thinking Above the Code*, TLA+) and Yuri Gurevich (*Abstract State Machines*, stepwise refinement `M0 -> M1 -> ... -> Mn`) establish that mathematical ground models, concrete machine refinements, and operational workflows occupy distinct abstraction layers with distinct verification laws.
- `[OBSERVED]` Error propagation differs radically across regimes: an axiom or formula flaw in a Mathematical Wave (`M`) amplifies exponentially (`O(b^d)`) across all dependent code and policies; a data-structure or concurrency bug in a Computational Wave (`C`) degrades scaling (`O(n)`/`O(n^2)`) or correctness; an Operational Wave (`O`) defect induces bounded local friction (`O(1)`).
- `[OBSERVED]` During 2026-12-26 roadmap review (`roadmap-2026-12-26`), bundling `#31` (empirical chronometer/telemetry), `#24` (probabilistic `Depth ∝ P_pos`, nested PCC, Fractional-Kelly math), and a `galdra audit --json` DX fix into a single wave exposed two structural hazards: mixing operational plumbing into mathematical design, and planning probabilistic math prior to collecting real empirical baseline telemetry.
- `[OBSERVED]` Galdra's constructive learning curriculum (*Galdra Course: Applied Computational Mathematics*) defines an eight-stage discipline (`Identify -> Represent -> Calculate -> Experiment -> Algorithmize -> Implement -> Prove -> Verify`) anchored on five laws: simplicity before complexity, prerequisite progression, historical grounding, numerical laboratory experimentation (`n = 1..5`), and strict separation of calculated, experimental, and mathematically proven claims.
- **Ranked Drivers:** (1) Isolate high-leverage mathematical modeling from operational noise so zero errors multiply across downstream waves; (2) Block speculative math planning until empirical basal data exists (`Gate S0`); (3) Keep operational and computational waves lean without imposing proof-assistant ceremony where behavioral or unit tests suffice.
- **Decision Class:** `type_1_irreversible` (defines Galdra's top-level wave classification law and refinement flow across Plane 1/2 planning and Plane 2/3 verification).
- **Named Decision Maker:** Principal Systems Architect (`einstenchagasdev`).

## 3. Considered Options & Null Hypothesis Defeat

- **H0 (Status Quo — Mixed-Domain Waves Ordered Solely by Feature Theme or `Phi(x)`):**
  - *Good, because* a single release branch can bundle mathematical models, CLI flags, and documentation tweaks in one pass.
  - *Bad, because* context-switching between operational UX and formal invariants causes subtle mathematical errors that propagate exponentially, and permits probabilistic models to be specified before empirical basal data is collected. Defeated by soundness and quarantine drivers.
- **Option 1 (Uniform Formal Ceremony — Require Lean 4 Proofs and Numerical Labs on Every Wave):**
  - *Good, because* every wave receives maximal formal scrutiny.
  - *Bad, because* applying mathematical ceremony to operational hooks, issue templates, or terminal formatting creates severe bureaucratic drag (`-EV`) and violates Galdra's minimalism principle.
- **Option 2 (Chosen — Exclusive `M / C / O` Trichotomy + Mathematical Quarantine + `S0..S7` Constructive Progression):**
  - *Good, because* every wave declares exactly one class (`wave_class: mathematical | computational | operational`), Mathematical Waves (`M`) are strictly quarantined (`Wave_M cap (Wave_C u Wave_O) = empty`) and blocked from opening unless concrete basal data exists (`basal_data_refs > 0`), modeling always starts from the simplest possible representation (`S1`) and small-instance lab experiments (`S2..S3`, locating asymptotic `Theta` thresholds) before formalizing (`S4..S7`), and refinement flows directionally `O (Basal Data) -> M (Ground Model M0) -> C (Go Refinement M1) -> O (Hooks/CLI/UX)`.
  - *Bad, because* capabilities spanning math, code, and UX (such as `#31` -> `#24`) must execute as sequential isolated waves rather than a single merged PR.

## 4. Decision Outcome & Optional Topological Delta

We will adopt **the Three-Domain Wave Trichotomy (`M / C / O`), Mathematical Wave Quarantine, Basal-Data Entry Gate, and Constructive `S0..S7` Progression** as Galdra's canonical wave-partitioning governance. The tie-breaking driver is preventing exponential error propagation from ungrounded or mixed-domain mathematical work.

```text
Directional Refinement Spine:
  [O] Field Friction / Basal Data  (calm acquisition, 0 rush)
   |
   v
  [M] Pure Mathematical Wave (M0)  (quarantined: 0 CLI/UX, basal_data > 0)
   |   S0 Identify+Data -> S1 Simplest Form -> S2 Calc(n=1..5)
   |   -> S3 Experiment(Theta) -> S4 Algorithmize -> S6 Prove -> Compress
   v
  [C] Computational Wave (M0->M1)  (Go stdlib, -race, bench, diff-test == M0)
   |
   v
  [O] Operational Wave (Flow/UX)   (skills, hooks, CLI, clean-room Docker)
```

## 5. Consequences, Negative Limits & Security Surface Delta

- **Positive:** Eliminates mixed-domain cognitive contamination; guarantees probabilistic and mathematical models wait for real empirical basal data (`#31` precedes `#24`); makes cross-session idempotency enforceable across Lean 4 (`M`), Go guards (`C`), and skills/Docker probes (`O`); keeps routine operational slices lightweight.
- **Negative Limits:** Increases sequential wave count for cross-cutting initiatives that genuinely touch math, engine code, and UX; mechanical Go/Lean enforcement of `wave_class` remains tracked in Issue `#39` (this ADR establishes the infometric foundation first, with zero premature code mutation).
- **Security Surface Delta:** `Positive Hardening (Epistemic & Change-Boundary Containment)`. Prevents unverified mathematical changes from smuggling into operational releases and isolates formal kernel modifications from routine CLI/hook churn.

## 6. Confirmation, Reversal Path & Review Trigger

- **Confirmation:** Enforced at the infometric layer by updated `skills/engagement/stg/causal-wave-algorithmics/SKILL.md`, `skills/engagement/stg/minor/SKILL.md`, `skills/engagement/stg/legislative/SKILL.md`, `ARCHITECTURE.md`, `AGENTS.md`, `docs/spec-graph/causal-flow-and-feature-map.md`, `galdra audit . --json` (`0` violations), and Uranus Gate C (`verdict: pass`); mechanical Go + Lean 4 differential enforcement tracked in GitHub Issue `#39`.
- **Reversal Path:** Supersede this ADR (`status: superseded`) via signed PR if empirical telemetry across `>= 5` waves demonstrates that sequential `M -> C -> O` isolation adds net latency without reducing mathematical defect escapes or rework rates.
- **Review Trigger:** Re-evaluate after completing the first full `M -> C -> O` cycle (including `#39` mechanical guards and `#31 -> #24` basal-data calibration).

## 7. Causal Graph Links

- **Upward Architecture:** `ARCHITECTURE.md`
- **Governed Specs & Skills:** `docs/spec-graph/causal-flow-and-feature-map.md`, `skills/engagement/stg/causal-wave-algorithmics/SKILL.md`, `skills/engagement/stg/minor/SKILL.md`, `skills/engagement/stg/legislative/SKILL.md`
- **Sibling ADRs:** Complements `docs/adr-graph/heuristic-compression-and-mature-proof-criterion.md`, `docs/adr-graph/algorithmic-epistemology-uncertainty-to-verifiable-proof.md`, and `docs/adr-graph/legislative-mode-and-phi-scheduling.md`.

<!-- meta:start -->
```yaml
id: GALDRA-ADR-TRICHOTOMY-WAVE-QUARANTINE
title: "Three-Domain Wave Trichotomy, Mathematical Quarantine, and Constructive Course FSM"
node_type: adr
layer: infometria
mutability: living
domain: galdra
created_at_utc: 2026-12-26T14:55:00Z
updated_at_utc: 2026-12-26T14:55:00Z
governed_by:
  - "ARCHITECTURE.md"
  - "docs/axioms-graph/epistemic-layers.md"
  - "docs/adr-graph/algorithmic-epistemology-uncertainty-to-verifiable-proof.md"
status: active
```
<!-- meta:end -->
