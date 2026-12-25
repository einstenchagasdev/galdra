---
name: engagement-prx-patch
description: "Governs Plane 2 surgical defect contraction (.c), mandatory read-only pre-contract Diagnostic Probes, the Single-Atom Patch (k=1) fast-path, concurrency ancestry locks, and fail-before-fix regression proofs on sealed main baselines. Activate when triaging, probing, or remediating a production defect or transitive CVE on an already-sealed (a, b, c, 0) baseline."
---

# Patch Protocol Skill (`.c`) — Surgical Defect Contraction

> Scope: Plane 2 tactical defect-remediation skill governing pre-contract read-only *Diagnostic Probes*, surgical defect contraction (`v<a>/a.b/a.b.c-stg.md`, `c >= 1`), the *Single-Atom Patch* ($k = 1$) fast-path, single production frontier, concurrency ancestry locks, and mandatory fail-before-fix regression proofs.

## Skill Binding

```yaml
trigger: "Triaging, probing, or remediating a production defect or transitive CVE discovered on an already-sealed main baseline (a, b, c, 0)"
galdra_primitives:
  - "galdra help --json"
  - "galdra version --json"
cognitive_scope: "Surgical Defect Contraction (.c) — run 0-edit Diagnostic Probe first, prove Real(x) != Spec(x) with S(v') == S(v) and L(v') == L(v), route k=1 fast-path or k>=2 DAG, and enforce fail-before-fix proof"
exit_gate: "Diagnostic Probe anchored, a.b.c-stg.md frozen, fail-before-fix regression or SAST proof green, Critic PASS logged in a.b.c.d-prx.md, and main ancestry restored if WIP=2"
```

## 1. Pre-Contract *Diagnostic Probe* & *Single-Atom Patch* ($k = 1$)

House `.c` executes reactive, surgical remediation preserving already-promulgated strategic contracts ($S(v)$ and $L(v)$) on an **already-sealed** `main` baseline ($d = 0$):

- **Mandatory Pre-Contract *Diagnostic Probe* (`0` Write Tools):** Before authoring or freezing `v<a>/a.b/a.b.c-stg.md`, the Strategist MUST run a strictly read-only probe against $(a, b, c, 0)$ to reproduce $\text{Real}(x) \neq \text{Spec}(x)$ deterministically, bisect exact root-cause file/line coordinates, and bound the minimal write set $W$. Speculative patch contracts without empirical reproduction are forbidden.
- ***Single-Atom Patch* Fast-Path ($k = 1$) vs. Multi-Step Patch ($k \ge 2$):**
  - **Fast-Path ($k = 1$, default for surgical fixes `<= 4` files in one serial wave):** `v<a>/a.b/a.b.c-stg.md` embeds the atomic step contract directly (`read_scope`, `write_scope` $W(s_1)$, fail-before-fix Tier 1 command), **omitting a redundant `a.b.c.1-stg.md` file**. Execution seals evidence, `## Plan vs. Practice Delta`, `## Critic Verdict Log` (combined Micro/Macro Critic), Tier 2 closure, and `tag_anchor: v<a.b.c>` directly in `v<a>/a.b/a.b.c.1-prx.md` (`plan_ref: "a.b.c-stg.md"`).
  - **Multi-Step DAG ($k \ge 2$):** When remediation spans multiple causally ordered or write-disjoint waves, decompose `a.b.c-stg.md` into `a.b.c.1..k-{stg,prx}.md` under `constitution/engagement/prx/development/SKILL.md`.
- **Pre-Seal 2D Product Odometer (`.c` Modification Subbranches):** During construction on an active intermediate branch (`d >= 1`), surgical modification subbranches (`sub/<parent>/c/<a.b.c.d>-<slug>`) strictly increment the 3rd digit `(a, b, c+1, d)` with `c >= 1` while preserving `d`, enforced mechanically by `guard.odometer_2d_coupling` (`exit 2` if `c == 0`) and Lean 4 `odometer_step_c_preserves_abd`.

## 2. Mathematical Gate ($\tau(\Delta) = .c$)

A candidate change qualifies as a Patch if and only if it strictly contracts the defect set without modifying Surface or Global Laws:

$$S(v') = S(v) \;\land\; L(v') = L(v) \;\land\; D(v') \subsetneq D(v)$$

Where $D(v) = \{ x \in \text{Dom}(S(v)) \mid \text{Real}(x) \neq \text{Spec}(x) \}$.

- **Zero Feature Smuggling:** Adding a new flag, subcommand, JSON field, or capability violates $S(v') = S(v)$ and MUST route to `constitution/engagement/stg/minor/SKILL.md`.
- **Zero Contract Drift:** Changing a global invariant violates $L(v') = L(v)$ and MUST route to `.b` (if $a = 0$) or `a.` (`constitution/engagement/stg/major/SKILL.md`, if $a \ge 1$).
- **Transitive CVE & Toolchain Remediation Equivalence:** Security/toolchain remediations that eliminate a known CVE or runtime vulnerability without altering Surface or Global Laws qualify deterministically as `.c` under $D(v') \subsetneq D(v)$.

## 3. Single Production Frontier & Concurrency Laws

1. **Single Production Frontier (Zero LTS in `0.x`):** Only the active `main` tip $(a, b, c, 0)$ accepts `.c` patches (unless a post-`1.0` Major constitution declares an explicit Dual Window `N`/`N-1`).
2. **Serial Default ($\text{WIP}_{\max} = 1$):** Avoid running `.c` concurrently with an open `release/a.(b+1)` branch. Patch directly off `main` when idle, or finish an open Minor first for non-critical bugs.
3. **Emergency Dual-Track ($\text{WIP}_{\max} = 2$):** Authorized strictly for critical `P0` production defects while `release/a.(b+1)` is open. Seal `a.b.(c+1)` on `main` via a hotfix branch, then IMMEDIATELY block new `.d` slices on `release/a.(b+1)` until **Immediate Git Ancestry** is restored:

$$v'_{\text{prod}} \preceq_{\text{git}} v'_{\text{dev}}$$

## 4. Triage & Mandatory Fail-Before-Fix Discipline

- **Severity Classes:** `P0` (Critical: data loss, security/OpSec leak, broken core command -> authorizes `WIP=2`); `P1` (Functional defect -> serial `WIP=1`); `P2` (Minor calibration -> next idle window).
- **Fail-Before-Fix Proof:** Every patch MUST include an automated regression test that demonstrably **fails** on $(a, b, c, 0)$ and **passes** on $(a, b, c+1, 0)$. For CVE/toolchain remediations where a behavioral unit test does not apply, a deterministic `govulncheck` / SAST / advisory scanner check failing before and passing after satisfies equivalence. Patches without fail-before-fix proof CANNOT seal.
- **Minimal Blast Radius (`FAIL_SCOPE`):** Edit strictly the minimal files required to eliminate $D(v) \setminus D(v')$. Opportunistic refactoring outside $W$ triggers immediate `FAIL_SCOPE`.

## 5. Canonical Anatomy of `v<a>/a.b/a.b.c-stg.md` (5 Sections)

1. **Sealed Target, Severity & Decomposition Mode:** Exact `main` baseline $(a, b, c, 0)$, severity (`P0`/`P1`/`P2`), WIP mode (`WIP=1`/`WIP=2`), and mode (`Single-Atom k=1` vs. `Multi-Step k>=2`).
2. ***Diagnostic Probe* & Defect Proof:** Read-only reproducer output, bisected file/line coordinates, and expected contract behavior.
3. **Contract Preservation Proof:** Explicit confirmation that $S(v') = S(v)$ and $L(v') = L(v)$.
4. **Pinned Scope & Fail-Before-Fix Test Plan:** Exact minimal `read_scope` and `write_scope` (serving directly as the `k=1` step spec) plus the fail-before-fix assertion.
5. **Sync & Seal Gate:** Tier 1/2 verification gates, `a.b.c.1-prx.md` closure (`v<a.b.c>` on `main`), and (if `WIP=2`) proof of $v'_{\text{prod}} \preceq_{\text{git}} v'_{\text{dev}}$.

<!-- meta:start -->
```yaml
id: GALDRA-PRX-PATCH-SKILL
title: "Patch Protocol Skill (`.c`) — Surgical Defect Contraction"
node_type: leaf
layer: infometria
mutability: living
domain: galdra
created_at_utc: 2026-12-19T03:05:00Z
updated_at_utc: 2026-12-25T05:21:00Z
governed_by:
  - "skills/engagement/stg/goals/SKILL.md"
  - "skills/engagement/prx/branching-and-release-gates/SKILL.md"
  - "docs/axioms-graph/epistemic-layers.md"
status: active
```
<!-- meta:end -->
