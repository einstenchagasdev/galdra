---
name: engagement-stg-goals
description: "Goals Protocol Skill — Plane 1 Radar & Odometer Compiler. Activate when: Starting a strategic planning session, validating Odometer Compiler rules, auditing active WIP locks, or sequencing (a, b, c, d) priorities in stg-prx-graphs/goals.md"
---

# Goals Protocol Skill — Plane 1 Radar & Odometer Compiler

> Scope: Plane 1 organizational state radar (`stg-prx-graphs/goals.md`) and Odometer Compiler specification ($v = (a, b, c, d) \in \mathbb{N}_0^4$, 2-bit syntax, mathematical $\tau(\Delta)$ delimiters, concurrency laws, Dual-Layer SemVer, and delegation across `stg`, `prx`, and `critic` skills).

## Skill Binding

```yaml
trigger: "Starting a strategic planning session, validating Odometer Compiler rules, auditing active WIP locks, or sequencing (a, b, c, d) priorities in stg-prx-graphs/goals.md"
galdra_primitives:
  - "galdra help --json"
  - "galdra version --json"
cognitive_scope: "Strategist / Plane 1 State Projection — read and update living goals.md pointers, Rumelt diagnosis, GQM KPIs, guardrails, and WIP blockers only; delegate thesis proofs and execution to house skills without duplicating specs; 0 source-code edits"
exit_gate: "goals.md reflects verified main baseline (a, b, c, 0), active WIP lock, .b/.d state pointers, Line-1 # H1, Zero-Table formatting, and valid flat-YAML footer Backmatter"
```

## 1. Two-Plane Architecture & Golden Coupling Rule

This skill separates **live state projection** from **generative planning, empirical execution, and independent critique**:

- **Plane 1 — Organizational State Radar (`goals.md`):** Projects the live state of $(a, b, c, d)$ anchored on planned `.b` Minors so any human or agent understands *where the system stands, what is blocked, what is in flight, and what comes next* in under 60 seconds.
- **Space vs. Time Boundary (`Major` vs. `Goals`):** `v<a>/a-stg.md` (**Space**) is the stable constitution of epoch `a` (contracts, global laws, compatibility promises). `goals.md` (**Time**) dynamically sequences priorities across multiple Minors and across Major transitions.
- **Plane 2 — Delegated Quartet Skills:**
  - `skills/engagement/stg/legislative/SKILL.md` (`legislative`) — Read-only full-system blueprints, activation triggers, and $\Phi(x)$ dynamic queue re-ordering prior to `HUMAN GO`.
  - `skills/engagement/stg/causal-wave-algorithmics/SKILL.md` (`causal-wave-algorithmics`) — Cold-start causal wave decomposition, $k^*$ / $R^-$ vs. $R^+$ filtering, above-the-code formal modeling, and empirical gap discovery before committing to a Minor or code.
  - `skills/engagement/stg/major/SKILL.md` (`a.`) — Epoch constitutions, `0.x -> 1.0.0` graduation, breaking transitions, and EOL regimes.
  - `skills/engagement/stg/minor/SKILL.md` (`.b`) — Empirical pain anchor, $H_0$/ACH falsification, economic score/appetite, disposable Spikes, and frozen `a.b-stg.md`.
  - `skills/engagement/prx/patch/SKILL.md` (`.c`) — Pre-contract Diagnostic Probe, surgical defect contraction $D(v') \subsetneq D(v)$, and fail-before-fix proofs.
  - `skills/engagement/prx/development/SKILL.md` (`.d`) — Atomic DAG decomposition, write-disjoint dispatch, mechanical locks, and `-prx.md` sealing.
  - `skills/engagement/critic/read-only-audit/SKILL.md` (`critic`) — Clean-context `0`-write-tool evaluation appended under `## Critic Verdict Log` (`0` `-crt.md` files).
- **Golden Coupling Rule:** `goals.md` stores **pointers, KPIs, guardrails, and state verdicts**; house skills hold **full theses and empirical proofs**. Never duplicate internal architecture, wire schemas, or `.d` implementation specs inside `goals.md`.

## 2. Odometer Compiler Specification ($v = (a, b, c, d) \in \mathbb{N}_0^4$)

Every finite release-driven system state is a lexicographically ordered quadruple $v = (a, b, c, d) \in \mathbb{N}_0^4$ governed by a **Hierarchical Odometer with Phase Lock**:

- **Construction Phase ($d \ge 1$, on `release/a.b` or hotfix branch):** The triple $(a, b, c)$ is strictly locked; only the fourth digit advances:

$$(a, b, c, d) \longrightarrow (a, b, c, d+1)$$

  - Parallel waves ($k \le 4$ write-disjoint workers) reserve $\{d+1, \dots, d+k\}$ under the same $(a, b, c)$.
  - **2D Product Odometer Coupling (`.c` vs. `.d`):** On an active intermediate branch (`release/a.b`), `.d` addition subbranches strictly advance `(a, b, c, d) -> (a, b, c, d+1)` while `.c` modification subbranches strictly advance `(a, b, c, d) -> (a, b, c+1, d)` (`c >= 1`, `L1` norm `c + d` increases by `+1` per slice; enforced by `internal/guard/fsm.go` `guard.odometer_2d_coupling` and Lean 4 `odometer_step_c_preserves_abd`).
- **Seal / Promotion ($d_{\max} \to 0$, into `main`):**

$$(a, b, c, d_{\max}) \xrightarrow{\text{seal}} (a, b, c, 0)$$

- **Production Phase ($d = 0$, on `main`):** Only sealed states $(a, b, c, 0)$ open new work, always resetting $d = 1$:
  - **Open Patch (`.c`):** $(a, b, c, 0) \to (a, b, c+1, 1)$
  - **Open Minor (`.b`):** $(a, b, c, 0) \to (a, b+1, 0, 1)$
  - **Open Major (`a.`):** $(a, b, c, 0) \to (a+1, 0, 0, 1)$

### 2-Bit Orthogonal Syntax (`a` and `d`)

```text
a = 0, d >= 1  ->  Stealth construction        (e.g., 0.1.0.2, 0.2.1.1)
a = 0, d = 0   ->  Stealth sealed on main      (e.g., 0.0.0, 0.1.0)
a >= 1, d >= 1 ->  Private work for production (e.g., 1.0.0.1, 1.1.0.2)
a >= 1, d = 0  ->  Live public production      (e.g., 1.0.0, 1.0.1, 1.1.0)
```

## 3. Mathematical Classification Delimiters ($\tau(\Delta)$) & Concurrency Laws

For any sealed baseline $v$, define Surface $S(v)$, Global Laws $L(v)$, and Defects $D(v) = \{ x \in \text{Dom}(S(v)) \mid \text{Real}(x) \neq \text{Spec}(x) \}$:

- **$\tau(\Delta) = .a$ (Major, $a \ge 1$):** Backward-incompatible break in $S(v)$ or $L(v)$, or formal $0.x \to 1.0.0$ contract freeze.
- **$\tau(\Delta) = .b$ (Minor):**

$$(S(v') \neq S(v) \;\lor\; L(v') \neq L(v)) \;\land\; \text{Closed}(\Delta) \;\land\; \text{Irreducible}(\Delta) \;\land\; \text{Open}(\Delta) = \varnothing$$

- **$\tau(\Delta) = .c$ (Patch):**

$$S(v') = S(v) \;\land\; L(v') = L(v) \;\land\; D(v') \subsetneq D(v)$$

- **Concurrency & Dual-Layer SemVer Laws:**
  - **Single Production Frontier (Zero LTS in `0.x`):** Only the active `main` baseline $(a, b, c, 0)$ accepts `.c` patches (unless a post-`1.0` Major constitution declares a Dual Window `N`/`N-1`).
  - **Serial Default ($\text{WIP}_{\max} = 1$) vs. Emergency Hotfix ($\text{WIP}_{\max} = 2$):** Run `.c` and `release/a.(b+1)` serially by default. Under a critical `P0` emergency ($\text{WIP}_{\max} = 2$), `goals.md` MUST flag a hard sync blocker halting new `.d` slices on `release/a.(b+1)` until immediate Git ancestry is restored: $v'_{\text{prod}} \preceq_{\text{git}} v'_{\text{dev}}$.
  - **Strict 3-Part Public SemVer (`^\d+\.\d+\.\d+(-rc\.\d+)?$`):** Public manifests, tags, and `CHANGELOG.md` MUST NEVER contain 4-part (`a.b.c.d`) version strings; `.d` lives strictly inside `stg-prx-graphs/` and private `stage/<a.b.c.d>` tags.

## 4. Backlog-to-Odometer Compilation Protocol (OPSEC Air-Gap)

When starting from an unstructured or private problem backlog (e.g., local untracked `PENDENCES.md`), compile it deterministically before writing code:

1. **Mathematical State Partition ($\tau(\Delta)$):** Classify every raw problem strictly into `.c` (sealed defect contraction $D(v') \subsetneq D(v)$), `.b` (retrocompatible closed/irreducible capability), `.a` (breaking contract or license epoch transition), or `Out-of-Repo` (child projects, external CRMs, legal/personal ledgers).
2. **OPSEC Air-Gap:** Never copy raw private backlog items, internal secrets, or unapproved roadmaps verbatim into public `stg-prx-graphs/goals.md`; promote only approved objective summaries (`G-01..N`).
3. **Dynamic Priority Queue (`Phi(x)` over FIFO) & Active Selection:** Once items exit raw `P-xx` capture into scheduled `.b`/`.c`/`.d` candidates, NEVER order strictly by chronological arrival time. Rank dependency-unblocked candidates by Smith–Reinertsen Prismatic Leverage (`Phi(x)` via `skills/engagement/stg/legislative/SKILL.md`), preempting only when `Phi(x) > Phi(y) + H_switch`, and hand off the ratified active Minor (`WIP_max = 1`) to `skills/engagement/stg/minor/SKILL.md` for pre-code Strategic Refraction.

## 5. Canonical Anatomy of `goals.md`

Every `goals.md` (`mutability: living`, `layer: estratografia`) opens on Line 1 with `# <Title>` and contains five compact sections:

1. **Epoch Baseline & Concurrency State:** Sealed `main` baseline $(a, b, c, 0)$, epoch regime (`0.x` Stealth vs. `1.x` Public), WIP lock ($\text{WIP}_{\max} \in \{1, 2\}$), and $v'_{\text{prod}} \preceq_{\text{git}} v'_{\text{dev}}$ sync state.
2. **Strategic Diagnosis (Rumelt Kernel):** The Crux, Guiding Policy, and Coherent Sequence.
3. **Active Objectives (`G-01..N`):** Fenced `text` block listing each candidate/active objective with `house`, `gqm_question`, dated `baseline`, `kpi`, `guardrail`, `appetite`, `state` (`candidate | spike-needed | ready | in-progress | sealed`), `open`, `d_pulse`, and `path`.
4. **Promotion Blockers & House Handoff:** Explicit blockers and the exact house skill required to advance each objective.
5. **Explicit Non-Goals & Reconsideration Triggers:** Deliberately rejected items paired with objective triggers that would justify revisiting them.

## 6. Negative Operational Limits

- **Zero Speculated Deadlines or Thresholds:** Never invent arbitrary calendar dates or baseline metrics inside `goals.md`; anchor every baseline in `[OBSERVED]` state and mark open targets honestly.
- **No Duplication of Plane 2 Proofs:** Pasting full ACH tables, EBNF specs, or `.d` diffs into `goals.md` breaks its 60-second orientation budget and violates the Golden Coupling Rule.

<!-- meta:start -->
```yaml
id: GALDRA-STG-GOALS-SKILL
title: "Goals Protocol Skill — Plane 1 Radar & Odometer Compiler"
node_type: leaf
layer: infometria
mutability: living
domain: galdra
created_at_utc: 2026-12-19T03:05:00Z
updated_at_utc: 2026-12-25T05:21:00Z
governed_by:
  - "docs/axioms-graph/epistemic-layers.md"
  - "docs/axioms-graph/document-substrate.md"
status: active
```
<!-- meta:end -->
