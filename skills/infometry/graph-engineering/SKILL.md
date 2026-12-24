---
name: infometry-graph-engineering
description: "Synthesizes Dual-Graph topology (timeless infometry versus chronological execution odometer), epistemic immutability, isomorphic (a, b, c, d) naming, blocking health hard gates, inductive intent-to-class mapping, and the Gate A -> Gate B -> Gate C empirical synthesis pipeline. Activate when scaffolding engineering knowledge graphs, auditing topology and link integrity, or running normative synthesis."
---

# Graph Engineering Skill — Dual-Graph Architecture & Normative Synthesis

> Scope: Unified graph-engineering skill synthesizing Dual-Graph topology, epistemic immutability, isomorphic `(a, b, c, d)` odometer naming, blocking health hard gates, inductive intent-to-class mapping, and the three-gate empirical synthesis pipeline (`Gate A -> Gate B -> Gate C`).

## Skill Binding

```yaml
trigger: "Scaffolding engineering knowledge graphs, auditing topology and link integrity, mapping raw intent to canonical artifact classes, or running Gate A -> B -> C normative synthesis"
galdra_primitives:
  - "galdra help --json"
  - "galdra version --json"
cognitive_scope: "Graph Systems Architect — enforce Dual-Graph separation (timeless infometria vs. chronological execution-graph odometer), zero knowledge duplication, Anti-Entropy Law, pragmatic formalism, 10%/90% blueprint completeness, inductive intent routing, and Gate A -> B -> C blocking anti-pattern audits"
exit_gate: "Zero layer leakage, valid 0..4 odometer house coherence (0 -crt.md files), intact Backmatter and Zero-Table compliance, Gate A/B/C provenance satisfied, and 0 blocking anti-patterns"
```

## 1. Dual-Graph Architecture & Odometer House Mapping

Every system governed by Galdra separates timeless architecture (`infometria`: `ARCHITECTURE.md`, `spec/`, `docs/adr/`, `constitution/`) from expanding execution history (`estratografia` + `praxiology`: `docs/execution-graph/` or `engagement/execution-graph/`):

```text
execution-graph/
├── goals.md                    # 0 numeric segments -> Plane 1 live radar (mutability: living)
├── v<a>/
│   ├── a-stg.md                # 1 numeric segment  -> Major a constitution (mutability: frozen)
│   └── a.b/
│       ├── a.b-stg.md          # 2 numeric segments -> Minor a.b contract (b >= 1, frozen)
│       ├── a.b.c-stg.md        # 3 numeric segments -> Patch c >= 1 contract (embeds step if k=1)
│       ├── a.b.c.d-stg.md      # 4 numeric segments -> Atomic .d step (omitted under k=1 fast-path)
│       └── a.b.c.d-prx.md      # 4 numeric segments -> Sealed receipt (+ ## Critic Verdict Log; 0 -crt.md)
```

- **Directory-Prefix Coherence & $k = 1$ Fast-Path:** Every `a-stg.md` resides in `v<a>/`, and every `2`-, `3`-, or `4`-segment odometer file resides directly in `v<a>/a.b/` matching its exact `(a, b)` prefix. Under the Single-Atom Patch fast-path ($k = 1$), `a.b.c-stg.md` embeds the atomic step contract directly (`a.b.c.1-stg.md` omitted) and pairs with `a.b.c.1-prx.md`.
- **Zero `-crt.md` Proliferation & Legacy Grandfathering:** Independent Critic verdicts append verbatim into `## Critic Verdict Log` inside `a.b.c.d-prx.md`. Already-sealed legacy archive directories remain immutable cold storage and are never rewritten retroactively.
- **Cross-Boundary Reference Hygiene:** References across separate repositories or vaults MUST use explicit canonical relative paths (placed inside fenced `text` blocks when long) rather than broken cross-vault wikilinks.

## 2. Blocking Hard Gates & Anti-Entropy Law

Total document count never pollutes agent context when each worker reads only its pinned `read_scope` and active `-stg.md`. Artificial vault file-count caps are replaced by deterministic blocking Hard Gates:

- **Hard Gate — Zero Layer Leakage:** Zero `-stg`, `-prx`, or `-crt` artifacts inside `infometria` trees (`spec/`, `constitution/`, `docs/adr/`), and zero loose unindexed drafts cluttering container roots.
- **Hard Gate — Odometer & Link Integrity:** Strict `0..4` segment-count house alignment, directory-prefix coherence, zero `-crt.md` files, and zero broken links or orphan documents.
- **Hard Gate — Substrate & Immutability Compliance:** Line-1 `# H1`, strict `kebab-case`, valid `19`-key flat-YAML footer Backmatter with closed enums and UTC timestamps, Zero-Table Markdown, 100% English-only text, and `sha256sum`-verified immutability on `frozen` and `sealed` nodes.
- **Hard Gate — Public SemVer Boundary:** Zero 4-part (`a.b.c.d`) version strings in public manifests (`CHANGELOG.md`, release tags, `version --json`, `plugin.json`).
- **Context Budget Guidelines (Non-Blocking Planning Heuristics):** Keep atomic `.d` slices bounded (`<= 8` code/test files ideal; `> 12` triggers split advisory) and keep individual notes concise (`40–160` lines target; never paste raw source files or verbose logs).
- **Anti-Entropy Law:** Zero permanent exceptions for duplicate `(N).md` browser artifacts, unreferenced orphan directories, or misrouted drafts — absorb or delete cleanly.

## 3. Pragmatic Formalism, `10% / 90%` Law & Inductive Intent Routing

- **Pragmatic Lightweight Mathematics:** Use functional or set-theoretic notation exclusively when it compresses prose ambiguity into a directly testable invariant — never as decorative complexity.
- **Macro Overview (`~10%`) vs. Orthogonal Blueprints (`~90%`):** PRDs and causal ADRs establish thesis and macro trade-offs (`~5–10%`). Production completeness (`~90–95%`) lives in timeless orthogonal specifications (`srs`, `spec/cli-and-errors.md`, `spec/distribution-and-ci.md`, FSMs, SOPs, and invariant ledgers).
- **Inductive Intent-to-Class Routing ($f: \mathcal{I} \times \mathcal{G} \to \mathcal{C} \times \mathcal{D}$):**
  - Strictly separate **directional operational communication** (handoffs and SOPs requiring `Sender -> Recipient` dyads) from **canonical system records** (`prd`, `adr`, `srs`, `spec`).
  - **Zero ADR Monoculture:** Never default ambiguous technical intents onto ADRs. Route active architecture maps to `ARCHITECTURE.md`, behavioral contracts to SRS/`spec/`, release hypotheses to `execution-graph/`, and single high-cost trade-offs to `docs/adr/`.
  - **Clarification Over Hallucination:** When operator intent lacks sufficient scope or authority signals to resolve class $c$ uniquely, halt with `clarification_required` instead of guessing.

## 4. Three-Gate Empirical Synthesis Pipeline (`Gate A -> Gate B -> Gate C`)

1. **Gate A — Stratified Primary Provenance ($O \times A \times F$):** Before synthesizing a novel standard or artifact class, collect `>= 5` Level 1 primary technical sources across `>= 5` distinct canonical organizations (post-alias deduplication) with verifiable digests.
2. **Gate B — Living Contract Synthesis:** Bind each artifact class to explicit required sections, blocking anti-patterns, density ceilings, and freshness TTLs.
3. **Gate C — Deterministic *Blocking-Only* Anti-Pattern Audit:** Reject (`FAIL_SPEC` / `FAIL_IMPL`) any document exhibiting:
   - **`Anatomy Drift` / `Timeless Ghost`:** Missing Line-1 `# H1`, malformed Backmatter, Markdown table rows outside fences, or broken links.
   - **`Stub / Placeholder Evasion`:** Any `TBD`, `TODO`, `FIXME`, empty section, or unresolved `<...>` placeholder in operational prose.
   - **`Unchallenged Monoculture` / `Passive Voice`:** Decisions lacking concrete defeated alternatives ($H_0$/ACH) or active-voice ownership.
   - **`Sunny-Day Fallacy`:** Trade-offs omitting negative operational limits, failure modes, or rollback paths.
   - **`Vague Blast Radius`:** Unbounded scope claims lacking concrete file, interface, or metric boundaries.

<!-- meta:start -->
```yaml
id: GALDRA-INF-GRAPH-ENGINEERING-SKILL
title: "Graph Engineering Skill — Dual-Graph Architecture & Normative Synthesis"
node_type: leaf
layer: infometria
mutability: living
domain: galdra
created_at_utc: 2026-12-19T03:05:00Z
updated_at_utc: 2026-12-19T03:05:00Z
governed_by:
  - "docs/axioms-graph/system-topologies.md"
  - "docs/axioms-graph/epistemic-layers.md"
  - "docs/axioms-graph/document-substrate.md"
status: active
```
<!-- meta:end -->
