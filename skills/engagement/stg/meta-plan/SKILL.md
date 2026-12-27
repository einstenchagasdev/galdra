---
name: engagement-stg-meta-plan
description: "Closed-Loop Rolling-Wave Meta-Planning Skill (/meta-plan). Activate when refracting multi-wave brownfield FDE or system-sterilization intent into an isolated 9-tuple DAG of typed planning rooms before opening tactical /plan for Room 0 or Room 1."
---

# Meta-Plan Skill — Closed-Loop Rolling-Wave and Compositional Planning

> Scope: Macro-level strategy-space refraction skill (`skills/engagement/stg/meta-plan/SKILL.md`) sitting strictly above tactical `/plan`. Splits high-entropy multi-wave intent into a typed Directed Acyclic Graph (DAG) of isolated rooms with zero premature tactical expansion, governed by `docs/adr-graph/singularity-fde-order.md` and `docs/adr-graph/trichotomy-wave-quarantine-and-course-fsm.md`.

## Skill Binding

```yaml
trigger: "Invoking /meta-plan, decomposing multi-stage brownfield FDE engagements, sequencing system sterilization before feature work, or separating strategy-space room boundaries prior to tactical /plan"
galdra_primitives:
  - "galdra audit . --json"
  - "galdra dag check --json"
cognitive_scope: "Macro Strategy Refractor (Read-Only Strategy Space) — inspect S_obs passively, type orthogonal problem classes, emit a 9-tuple DAG of Rooms with typed free variables and RefutationTriggers, enforce Hard Stop with zero code diffs or tactical checklists, and request explicit authorization before opening /plan for one room at a time"
exit_gate: "Compact 9-tuple DAG emitted, zero CLI/package names inside Problem-World value predicate V_core, exclusive M/C/O class per room, Gate S0 enforced on M rooms, zero tactical sub-tasks or code edits generated, and Hard Stop authorization requested for the single active entry room"
```

## 1. Core Laws (Strategy Space vs. Tactical Space)

- **State Reconciliation & Zero-Legitimization:** Compute $\Delta = S_{\text{norm}} \ominus S_{\text{obs}}$ (greenfield is $S_{\text{obs}} = \emptyset$). Observed presence in $S_{\text{obs}}$ carries zero authority to justify any component; only $S_{\text{norm}}$ and world-grounded $V_{\text{core}}$ confer right to exist.
- **Anti-*Petitio Principii* (Problem World $W/R$):** Define the boolean value predicate $V_{\text{core}} \in \{0, 1\}$ strictly in terms of the customer/operator Problem World ($W$) and Requirement ($R$) with **zero references** to current CLI subcommands or internal Go packages ($S$).
- **Pure Counterfactual Control ($A(x)$ First):** Freeze untouched $A(x)$ across $(x_{\text{dev}}, x_{\text{holdout}})$ before mutating any file. The subtractive cut enters as Hypothesis $B = \Delta^-(A)$ tested against $A(x)$.
- **Three-Intention Causal Order & Distinct Rulers:** Sequence mutation intentions strictly as **Subtraction ($\Delta^-$ + surgical suture, ruler: $\Delta C_{\text{struct}} < 0$)** $\prec$ **Substitution ($\Delta^{\leftrightarrow}$ semantic/step refinement, ruler: $C_{\text{exec}} \downarrow$ or $Q_{\text{deliv}} \uparrow$ at $\Delta |S| \le 0$)** $\prec$ **Paradigmatic Addition ($\Delta^+$ Event Horizon, ruler: $V_{\text{flow}}$ multiplicative jump $\ge r_{\min}$ under `N_max = 3`)**.
- **Closed-Loop $\beta$-Reduction & *Look Back*:** Future Room $k+1$ is an abstract function $\lambda x_k.\ \text{Plan}_{k+1}(x_k)$. Never detail Room $k+1$ tactically until Room $k$ closes, emits concrete artifact $x_k$, and passes Room $k+1$'s `RefutationTrigger`.
- **Radical Diet Law:** Keep every `/meta-plan` output compact (`<= 1` page of macro tuples). If file-level edit recipes or Go signatures appear, abort and refract back to strategy space.

## 2. Five Orthogonal Problem Types

Classify raw intent strictly so distinct cognitive modes never mix inside one room:

- **Type 0 — Anchor (Fundamentalism, Class `O`):** Define world-grounded $V_{\text{core}}$ ($W/R$), four-axis efficiency metrics ($C_{\text{struct}}, C_{\text{exec}}, Q_{\text{deliv}}, V_{\text{flow}}$), and freeze untouched baseline $A(x)$ across $(x_{\text{dev}}, x_{\text{holdout}})$.
- **Type 1 — Subtractive Sterilization (Class `O`):** Extract sparse DSM (`uses` graph), migrate legacy pendencies into single issue set $Q$, and execute DSM-coupled cuts with minimal interface suture under three-valued oracle (`PASS`/`FAIL`/`UNRESOLVED`) and Mass-Balance disposition (`CUT`, `ISOLATED`, or `RETAINED`).
- **Type 2 — Generative FDE & Dual-Control Resolution (Class `O`):** Auto-close issues touching only $S_{\text{cut}}$, triage $Q^*$ by orthogonal predicates ($C(q)$, $B_{\text{field}}(q)$ vs. $B_{\text{graph}}(q)$, $D(q)$), and run controlled friction on 1–2 real leaves to collect empirical basal telemetry.
- **Type 3 — Formal Mathematical Modeling (Class `M`, Quarantined):** Strictly $\text{Wave}_M \cap (\text{Wave}_C \cup \text{Wave}_O) = \emptyset$; blocked by `Gate S0` (`basal_data_refs > 0`); must survive Lakatos counterexample hunting before Lean 4 formalization.
- **Type 4 — Computational Refinement (Class `C`):** Refine ratified ADRs or Ground Models ($M_0$) into compiled `< 50ms` Go guards ($M_1$) and differential oracles; MAY branch in parallel in the DAG when independent of open `M` waves.

## 3. Canonical 9-Tuple Room Contract & Propositional Sandwich

Model `/meta-plan` as a **DAG of Rooms** (never artificially linearizing independent branches). Every room declares strictly nine macro fields:

- **`ID`:** Unique room identifier (e.g., `Room 0`, `Room 1`, `Room 3C`).
- **`Class`:** Exclusive wave class (`O`, `C`, or `M`).
- **`ProblemType`:** One of `Type 0`..`Type 4`.
- **`PureIntent`:** 1–2 sentences stating *what* is intended with zero implementation methodology (*how*).
- **`InputVar`:** Typed free variable $x_{k-1}$ awaited from upstream room(s) (`none` for `Room 0`).
- **`OutputType`:** Concrete verifiable artifact type $\tau_k$ (e.g., `A_baseline.json`, `DSM.json`, `telemetry.jsonl`).
- **`EntryGate`:** Boolean preconditions (including `Gate S0` for `M` rooms).
- **`ExitOracle`:** Deterministic `Local == CI` / `x_holdout` acceptance test.
- **`RefutationTrigger`:** Empirical condition in $x_{k-1}$ that cancels or reshapes this room during Pólya's *Look Back* gate.

```text
Room 0 [Type 0|O] Anchor W/R + Freeze A(x) -> x_0
└── Room 1 [Type 1|O] DSM Cut B=Delta-(A)  -> x_1
    └── Room 2 [Type 2|O] FDE Triage/Tel.  -> x_2
        ├── Branch A: Room 3M [Type 3|M] (Gate S0)
        └── Branch B: Room 3C [Type 4|C] (Ratified)
```

## 4. Fail-Closed Anti-Patterns & Hard Stop Protocol

Reject and re-refract any `/meta-plan` exhibiting any of six blocking defects:

- **Footer-Plan Contamination:** Appending next-room tactical checklists at the bottom of an active execution or planning output.
- ***Petitio Principii* in $V_{\text{core}}$:** Naming current CLI commands or internal Go packages inside the Problem-World value predicate.
- **Experimental Confounding:** Mixing Type 1 subtractive cuts with Type 2/4 feature construction in the same room.
- **1-Minimal Coupled-Fat Blindness:** Treating a single-file compile failure (`UNRESOLVED`) as proof a module is essential instead of testing its DSM-coupled slice.
- **Artificial Linearization:** Blocking an independent `C` room (whose ADRs are ratified) behind an unstarted `M` research wave.
- **Telemetry Conflated with Field Fire:** Failing to separate $B_{\text{field}}(q)$ (blocks live client delivery today) from $B_{\text{graph}}(q)$ (unlocks downstream research nodes).

Every `/meta-plan` invocation MUST end at an explicit **Hard Stop** emitting zero code diffs and asking authorization to open an isolated tactical `/plan` cycle strictly for the next unblocked room.

<!-- meta:start -->
```yaml
id: GALDRA-STG-META-PLAN-SKILL
title: "Meta-Plan Skill — Closed-Loop Rolling-Wave and Compositional Planning"
node_type: leaf
layer: infometria
mutability: living
domain: galdra
created_at_utc: 2026-12-27T19:30:00Z
updated_at_utc: 2026-12-27T19:30:00Z
governed_by:
  - "ARCHITECTURE.md"
  - "docs/adr-graph/singularity-fde-order.md"
  - "docs/adr-graph/trichotomy-wave-quarantine-and-course-fsm.md"
status: active
```
<!-- meta:end -->
