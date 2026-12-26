---
name: engagement-stg-causal-wave-algorithmics
description: "Causal Wave Algorithmics Skill — Cold-Start Logical Modeling & Empirical Gap Discovery. Activate when: Facing an uncertain multi-track roadmap, designing a new algorithmic mechanism from first principles before writing code, checking whether a meta-layer hits causal stopping k* or negative redundancy R-, or needing context-independent wave planning with an empirical tool-gap probe"
---

# Causal Wave Algorithmics Skill — Cold-Start Logical Modeling and Empirical Gap Discovery

> Scope: Plane 1/2 pre-code epistemic skill (`skills/engagement/stg/causal-wave-algorithmics/SKILL.md`) transforming uncertain engineering problems into causal waves, formal above-the-code models, empirical gap maps, and zero-amnesia Git handoffs independent of chat history. Owner: Principal Systems Architect. Date: 2026-12-25 | Status: active

## Skill Binding

```yaml
owner: "Principal Systems Architect"
trigger: "Facing an uncertain multi-track roadmap, designing a new algorithmic mechanism from first principles before writing code, checking whether a meta-layer hits causal stopping k* or negative redundancy R-, or needing context-independent wave planning with an empirical tool-gap probe"
galdra_primitives:
  - "galdra audit . --json"
  - "galdra help --json"
cognitive_scope: "Pre-Code Epistemic Architect — enforce causal waves over structural troubleshooting, k* stopping and R-/R+ filtering, above-the-code state/invariant modeling, 1-probe empirical gap discovery, and zero-amnesia disk handoff; 0 production code edits"
exit_gate: "All 5 gates satisfied, >=2 adversarial counterexamples tested, empirical gap map persisted to a Git-tracked Zero-Amnesia wave artifact, and 0 production source mutations"
```

## Activation Triggers

- **Positive Triggers:**
  1. Multi-track or frontier roadmap proposals where underlying tools, formal tactics, or domain mechanics are not yet empirically proven (preventing premature structural troubleshooting).
  2. Designing a non-trivial algorithmic or state-machine mechanism from Day 0 before committing to a `.b` Minor contract or writing implementation code.
  3. Auditing whether a proposed meta-layer, script, or workflow step adds genuine new capability vs. negative redundancy ($R^-$).
  4. Starting a cold session that must reproduce first-principles planning idempotently without relying on prior chat context.
- **Negative Non-Triggers (Sibling Routing — Zero Overlap):**
  1. Comparing `>= 2` already-understood, tool-ready candidate waves by $\Phi(x)$ priority -> route to `skills/engagement/stg/legislative/SKILL.md`.
  2. Freezing a single well-understood capability contract (`a.b-stg.md`) -> route to `skills/engagement/stg/minor/SKILL.md`.
  3. Remediating an isolated defect in sealed behavior -> route to `skills/engagement/prx/patch/SKILL.md`.
  4. Executing a frozen `.d` slice -> route to `skills/engagement/prx/development/SKILL.md`.

## Deterministic Procedure

Execute all five gates strictly in order with zero production code mutations during Gates 1 through 4:

1. **Gate 1 — M/C/O Wave Trichotomy, Mathematical Quarantine & Basal-Data Gate (`S0`):**
   - Ground against live repository state (`git status`, `stg-prx-graphs/goals.md`, relevant files) rather than chat memory.
   - Classify the wave exclusively as `wave_class: mathematical | computational | operational` (`docs/adr-graph/trichotomy-wave-quarantine-and-course-fsm.md`). Strictly quarantine Mathematical Waves (`0` CLI/hook/UX mixing) and **refuse to open a Mathematical Wave when empirical basal data is absent (`basal_data_refs == 0`)**; route first to calm basal data acquisition.
   - Partition the enigma into **Proven Foundations** vs. **Unverified Unknowns** and structure sequential **Causal Waves** where Wave $N$ unlocks Wave $N+1$.

2. **Gate 2 — Causal Stopping ($k^*$) and Redundancy Filter ($R^-$ vs. $R^+$):**
   - **Type-Closure Stopping ($k^*$):** Justify lifting from level $k$ to $k+1$ strictly when $\Delta\text{Type} \neq 0$ (e.g., artifact $k=0 \to$ skill $k=1 \to$ `skill-builder` $k=2$). Stop permanently at $k^*$ where the builder belongs to its own codomain ($B \in \text{Codomain}(B)$ and $B \circ B = B$). Reject $k > k^*$ automatically.
   - **Negative Redundancy ($R^-$) Rejection:** Compute deterministic step duplication $R^- = (N - U) / N$ where $N$ is total steps and $U$ is unique `(state, input, op)` transitions. Prune any step, layer, or file with $\Delta\text{Type} = 0$ and $\Delta P(\text{fail}) = 0$.
   - **Positive Redundancy ($R^+$) Preservation:** Permit redundancy ONLY when it spans an isolated failure mode (fallback / Probabilistic Contingency Chain per `research/02-probabilistic-contingency-chains.md`) proving $P(\text{fail}_{\text{joint}}) < \min(p_A, p_B)$ under bounded cost.

3. **Gate 3 — Constructive Simplicity (`S1..S4`) & Above-the-Code Modeling (Pólya/Tao + Lamport + Dijkstra):**
   - Start from the **simplest possible representation (`S1`)** before generalizing, run a small-instance numerical laboratory (`S2..S3`, `n = 1..5`) varying parameters to expose asymptotic `Theta` thresholds, and strictly separate `[CALCULATED]`, `[EXPERIMENTAL]`, and `[PROVEN]` claims (zero observed counterexamples NEVER upgrades `[EXPERIMENTAL]` to `[PROVEN]`, preventing Pólya/Skewes illusions).
   - Write `0` lines of production code until the five-part Formal Envelope closes:
     1. *Enigma & Formal Tuple (Pólya/Tao):* Define $B = \langle D, R, I, O \rangle$ (typed domain $D$, hard constraints $R$, inputs $I$, verifiable outputs $O$) separating hypothesis generation from formal verification friction.
     2. *State-Transition Specification (Lamport):* Define $\text{Spec} \triangleq \text{Init} \land \Box[\text{Next}]_{\text{vars}} \land \text{Liveness}$ with explicit states $S$, initial states $S_0$, legal transitions $T$, **Safety** predicates ("bad state never reached"), and **Liveness** guarantees ("progress/termination eventually holds").
     3. *Constructive Invariants & Termination (Dijkstra):* Derive inductive invariant $I(s)$ backward from postcondition $Q$ and state a well-founded variant $\Phi(s) \in \mathbb{N}_0$ with $\Delta\Phi < 0$ on every step.
     4. *Adversarial Counterexample Attack:* Construct at least `>= 2` concrete boundary or adversarial inputs explicitly designed to break the naive model before coding begins; refine or reject until every counterexample is resolved.
     5. *Pre-Committed Thesis-Kill Criterion:* Declare the exact measurable threshold that aborts or prunes the hypothesis (`docs/adr-graph/sota-base-fundamentals-history-root-and-thesis-kill.md`).

4. **Gate 4 — Minimal Real Probe ("Sonda Causal") & Empirical Gap Map:**
   - Apply the Gate 3 model to **1 small, concrete real repository enigma** (never a synthetic toy).
   - Emit an **Empirical Gap Map** classifying each friction point observed during the probe by exact root cause: formal proof tactic gap (Lean 4), language/runtime/OS semantics gap (Go/Linux/GitHub RAG target), or governance contract gap.
   - Wave $N+1$ is strictly restricted to building ONLY gaps empirically proved in this map.

5. **Gate 5 — Post-Proof Heuristic Compression & Zero-Amnesia Disk Handoff:**
   - Apply the **Dual-Axis Mature Proof Criterion** (`docs/adr-graph/heuristic-compression-and-mature-proof-criterion.md`): a verified brute-force derivation (`V=1, K~1`) is only a *Certified Process Trace*, not a Mature Proof. Distill the verified core to its minimal algebraic/causal representation (`V=1` and `K>>1`) before handing off to a Computational Wave (`M0 -> M1`).
   - Never leave wave conclusions solely in chat history. Persist Gates 1–5 into a self-contained Git-tracked Markdown artifact (`stg-prx-graphs/v<a>/a.b/<kebab-probe>.md` or ADR under `docs/adr-graph/`) tagged honestly (`[CALCULATED]`, `[EXPERIMENTAL]`, `[PROVEN]`) so any cold session resumes deterministically from Git alone.

## Verification and Evals

- **Mechanical Exit Checks:** Verify `0` production code diffs during modeling (`git diff --stat`), `>= 2` concrete counterexamples documented, explicit $k^*$ / $R^-$ / $R^+$ ruling, concrete Gap Map, and `galdra audit . --json` returning `0` violations.
- **Positive Activation Eval:** Given a tempting multi-track prompt ("build RAG indexes, Lean proof workspace, FSM CLI, and cross-harness locks simultaneously"), a cold agent MUST activate this skill, block simultaneous construction, pass Gates 1–4 on 1 bounded probe, and persist a Zero-Amnesia Gap Map.
- **Negative Non-Activation Eval:** Given a concrete bug report with a failing unit test in one Go file (or an already frozen `.d` slice), the agent MUST NOT activate this skill and MUST route directly to `patch` or `development`.
- **Cold-Start Idempotence Proof (`1 Meta : 1 Real`):** Before promoting from `draft` to `active`, execute a zero-history subagent receiving ONLY this `SKILL.md`, read-only repo access, and a raw enigma; pass iff all 5 gates converge without conversational context.

## Negative Operational Limits

- **Zero Premature Code:** Never write production Go, Lean, or shell implementation before Gate 3 counterexamples and Gate 4 gap classification close.
- **Zero Meta-Tower Beyond $k^*$:** Never create a builder for an idempotent builder ($B \circ B = B$, e.g., `skill-builder-builder`); treat any $k > k^*$ proposal as immediate $R^-$ violation.
- **Zero Chat-Dependent State:** Any planning result that cannot be reproduced by a cold session reading Git + this `SKILL.md` is uncertified and MUST be rewritten into a Zero-Amnesia artifact.
- **Zero Markdown Tables & Zero Self-Certification:** Strictly forbid pipe tables, HTML tables, and uncalibrated narrative claims; anchor every claim in basal repo or primary-source evidence.

<!-- meta:start -->
```yaml
id: GALDRA-STG-CAUSAL-WAVE-ALGORITHMICS-SKILL
title: "Causal Wave Algorithmics Skill — Cold-Start Logical Modeling and Empirical Gap Discovery"
node_type: leaf
layer: infometria
mutability: living
domain: galdra
created_at_utc: 2026-12-25T21:55:00Z
updated_at_utc: 2026-12-26T14:58:00Z
governed_by:
  - "skills/skill-builder/SKILL.md"
  - "docs/adr-graph/algorithmic-epistemology-uncertainty-to-verifiable-proof.md"
  - "docs/adr-graph/sota-base-fundamentals-history-root-and-thesis-kill.md"
  - "docs/axioms-graph/meta-engineering.md"
  - "docs/adr-graph/trichotomy-wave-quarantine-and-course-fsm.md"
  - "docs/adr-graph/heuristic-compression-and-mature-proof-criterion.md"
status: active
```
<!-- meta:end -->
