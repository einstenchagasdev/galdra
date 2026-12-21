# Epistemic Layers & Immutability Axiom

> Scope: Canonical three-layer epistemic taxonomy (`infometria`, `estratografia`, `praxiology`), three-state immutability lifecycle (`living`, `frozen`, `sealed`), Dual-Graph separation, and Coordinator sealing sequence.

## 1. Three-Layer Epistemic Taxonomy

Every engineering artifact governed by Galdra belongs to exactly one epistemic layer declared in its footer Backmatter (`layer: infometria | estratografia | praxiology`). `Praxiology` denotes strictly the empirical execution-receipt layer and is never used as a directory name:

- **Infometria (`layer: infometria`):**
  - **Role:** Timeless, present-tense system truth — architectural overviews (`ARCHITECTURE.md`), orthogonal technical specifications (`spec/*.md`), causal architectural decision records (`docs/adr/*.md`), product and requirements records (`prd`, `srs`), and universal normative skills (`constitution/**`).
  - **Lifecycle:** Active architectural blueprints remain `mutability: living` and are updated in place upon propagation triggers. Accepted immutable decisions or superseded architectural records transition to `mutability: sealed` (`status: active` for sealed genesis decisions, or `status: superseded` with `superseded_by:` on architectural reversal) and act as cold storage excluded from default agent context loads.
  - **Layer Purity:** Zero `-stg.md`, `-prx.md`, or chronological execution logs may ever reside inside `infometria` directories (`spec/`, `constitution/`, `docs/adr/`).
- **Estratografia (`layer: estratografia`):**
  - **Role:** Pre-execution strategic intent and falsifiable contracts — the living Plane 1 strategic radar (`docs/execution-graph/goals.md`) and Plane 2 odometer contracts: Major epoch constitutions (`v<a>/a-stg.md`), Minor SOTA hypotheses (`v<a>/a.b/a.b-stg.md`), Patch surgical contracts (`v<a>/a.b/a.b.c-stg.md`), and atomic Development step specs (`v<a>/a.b/a.b.c.d-stg.md`).
  - **Lifecycle:** `goals.md` remains `mutability: living` (with Git preserving historical snapshots). Generative `-stg.md` contracts are authored as `living` by the Strategist and flip permanently to **`mutability: frozen`** (locked by `sha256sum`) at explicit `GO` before execution starts.
- **Praxiology (`layer: praxiology`):**
  - **Role:** Empirical execution receipts (`v<a>/a.b/a.b.c.d-prx.md`, `node_type: prx`) recording `sha256sum` plan verification, `write_scope` containment, Out-of-Band Verification Evidence across Tiers 1–3, `## Plan vs. Practice Delta`, and the append-only `## Critic Verdict Log`.
  - **Lifecycle:** Born `mutability: living` (`status: pending-audit`) during active execution and review; transitioned permanently to **`mutability: sealed`** (`status: active`) exclusively by the Coordinator after Out-of-Band verification passes and clean-context Read-Only Critic emits `PASS`.

## 2. Dual-Graph Separation & Zero `-crt.md` Proliferation

- **Timeless Architecture vs. Chronological Odometer:** Static present-tense architecture (`ARCHITECTURE.md`, `spec/`, `docs/adr/`) stays strictly separated from expanding `(a, b, c, d)` execution history (`docs/execution-graph/`). This ensures agents reading current architecture never suffer context poisoning from retired sprints or obsolete prototypes.
- **Two-File Execution Dyad (`0` `-crt.md` Files):** Every execution step produces at most two files (`a.b.c.d-stg.md` and `a.b.c.d-prx.md`, or `a.b.c-stg.md` + `a.b.c.1-prx.md` under the $k = 1$ Single-Atom Patch fast-path). Independent Critic verdicts NEVER spawn separate `-crt.md` files; the Coordinator appends every attempt verbatim into `## Critic Verdict Log` inside `a.b.c.d-prx.md`.

## 3. Immutability Enforcement & Coordinator Sealing Sequence

1. **No Silent Post-`GO` Plan Rewrites:** Once a `-stg.md` contract transitions to `mutability: frozen`, its `sha256sum` is recorded prior to worker dispatch and re-verified before sealing. If execution reality or a `FAIL_SPEC` Critic ruling exposes a contract contradiction, execution halts immediately so the Strategist issues a formal superseding contract (`supersedes:`) or a pre-seal integration fix step (`fixes: a.b.c.d` keeping `(a, b, c)` locked).
2. **Two-Step Praxiology Sealing (`living` -> `sealed`):**
   - **Pre-Audit Draft (`mutability: living`, `status: pending-audit`):** Captures `plan_ref:`, `sha256sum` parity, touched file paths, Out-of-Band Tier 1 output, `## Plan vs. Practice Delta`, and chronological entries in `## Critic Verdict Log`.
   - **Post-Audit Seal (`mutability: sealed`, `status: active`):** Locked exclusively by the Coordinator after `write_scope` check passes, Out-of-Band verification exits `0`, and the terminal Critic verdict is `PASS` (including `critic_level: macro`, Tier 2 clean-room closure, and `tag_anchor: v<a.b.c>` on the terminal step of a Minor or Patch release).
3. **State Honesty (`UNCERTIFIED` Rule):** Any check not empirically executed — including remote CI workflows, OIDC/SLSA attestations, or unavailable host scanners — MUST be recorded verbatim as `UNCERTIFIED: <reason>`. Claiming an unexecuted remote check as `PASS` is a blocking integrity defect (`FAIL_IMPL`).
4. **DAG Forest Ranger Guard:** Local pre-commit hooks and CI invariant scripts reject unauthorized modifications to files carrying `mutability: frozen` or `mutability: sealed` unless accompanied by an explicit supersession transition.

<!-- meta:start -->
```yaml
id: GALDRA-AXIOM-EPISTEMIC-LAYERS
title: "Epistemic Layers & Immutability Axiom"
node_type: leaf
layer: infometria
mutability: living
domain: galdra
created_at_utc: 2026-12-19T03:05:00Z
updated_at_utc: 2026-12-19T03:05:00Z
governed_by:
  - "constitution/axioms/document-substrate.md"
status: active
```
<!-- meta:end -->
