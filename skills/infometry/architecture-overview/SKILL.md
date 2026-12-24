---
name: infometry-architecture-overview
description: "Governs authoring and auditing of living present-tense system maps (ARCHITECTURE.md), enforcing Spatial Class A anchoring, Topology-versus-Prose separation, subsystem boundaries, architectural invariants, and anti-drift propagation triggers. Activate when authoring, refreshing, or auditing a system's foundational Architecture Overview hub."
---

# Architecture Overview Protocol Skill

> Scope: Canonical authoring and audit skill for living present-tense system maps (`ARCHITECTURE.md`, `layer: infometria`, `node_type: hub`, `mutability: living`, Spatial Class: **Class A — Mandatory Spatial Anchor**), governing dual-regime lifecycle, isolated visual-only Spatial Floorplan staging (Gate 0A.5), Topology-vs-Prose separation, subsystem boundaries, architectural invariants, and anti-drift propagation.

## Skill Binding

```yaml
trigger: "Authoring, refreshing, or auditing a system's foundational living Architecture Overview hub (ARCHITECTURE.md)"
galdra_primitives:
  - "galdra help --json"
  - "galdra version --json"
cognitive_scope: "Staff / Principal Systems Architect — execute as a fail-closed turn-by-turn state machine enforcing Predecessor Hard Gates, Bifurcated Gate 0A (Warm-Start Source Manifest approval vs. Cold-Start 1-Question-Per-Turn elicitation), Isolated Visual-Only Gate 0A.5 floorplan, 1-Question-Per-Turn Gate 0B + HUMAN GO, Topology-vs-Prose separation, Anti-Drift Propagation Triggers, and Spoken Verification Summary; 0 source-code edits"
exit_gate: "ARCHITECTURE.md passes 0-token mechanical checks (Line-1 # H1, Zero-Table, strict English, valid Backmatter node_type: hub, <= 200 lines target) and Gate C semantic Critic audit (strict present tense, 0 dead archaeology, clean tree + 1:1 codemap parity, explicit forbidden boundaries, automated fitness sensors, and 0 unpropagated structural drift)"
```

## 1. Epistemic Boundary, Spatial Class & Dual-Regime Lifecycle

An Architecture Overview (`ARCHITECTURE.md`) is the **single living, present-tense mental map** of a system (`[P1, P2, P6]`). It answers *"where does capability X live?"*, *"what does this boundary guarantee?"*, and *"which invariants must never break?"* without forcing readers to parse every source file or reconstruct history from scattered ADRs (`[P1]`).

- **Spatial Anchoring Class (`Class A — Mandatory Spatial Anchor`):** Projects a clean working directory tree **before** opening Gate 0B structural decisions and anchors the compiled artifact around one clean unified tree.
- **Topology-vs-Prose Separation & Audio/TTS Ergonomics:** A directory tree performs strictly **spatial work** (hierarchy, placement, boundaries, and symmetry at 2–3 coarse levels) and MUST stay visually clean without crammed inline prose paragraphs. Semantic rationale lives outside the tree in prose. During interactive authoring, emit the working tree in its own **isolated visual-only turn (Gate 0A.5)** so operators using audio/TTS can inspect visually and skip playback on the tree turn.
- **Dual-Regime Lifecycle (`genesis_blueprint` vs. `live_operational_map`):**
  - **Pre-Birth (`genesis_blueprint`):** Operates as a prescriptive structural floorplan grounded in approved PRD/ADRs; unbuilt paths carry `[AUTHORIAL]` status.
  - **Post-Birth (`live_operational_map`):** Physical disk reality (`[OBSERVED]`) overrides prose; unbuilt future slots MUST remain explicitly tagged `[AUTHORIAL]` and never masquerade as existing code.
- **Strict Present-Tense Law (Zero Dead Archaeology):** Describe ONLY the active or target architecture today — never retired prototypes, obsolete paths, or dated changelogs (which belong in sealed superseded ADRs, sealed `-prx.md` receipts, and Git history).
- **Context Budget & Orthogonal Offload Gate (`<= 200` Lines Target):** Keep `ARCHITECTURE.md` at *"country map, not state atlas"* altitude (`[P1, P3]`) and offload heavy detail to sibling destinations: product thesis to PRD, architectural trade-offs to `docs/adr-graph/`, behavioral requirements to SRS, wire/CLI/CI schemas to `docs/spec-graph/`, and temporal release waves to `stg-prx-graphs/goals.md`.

## 2. Primary Provenance (`[P1]`–`[P8]`)

- **Technology Companies & Open-Source Systems Pioneers:**
  - **`[P1]` Rust Analyzer / JetBrains / TigerBeetle** — Aleksey Kladov (`matklad`, 2021), *ARCHITECTURE.md*: concise low-churn overview, coarse codemap, explicit zero-measure boundaries, and architectural invariants.
  - **`[P2]` INNOQ / Atlantic Systems Guild** — Gernot Starke & Peter Hruschka (2005; Release `9.1.3`), *arc42 Template*: building-block decomposition, runtime context, and cross-cutting concepts.
  - **`[P3]` Structurizr / C4 Model** — Simon Brown (2006–2011), *The C4 Model*: hierarchical zoom levels (Context -> Containers -> Components).
  - **`[P7]` Google** — Titus Winters, Tom Manshreck & Hyrum Wright (2020), *Software Engineering at Google*: reader-first overview docs kept short enough to stay fresh.
- **Academia & International Standards:**
  - **`[P4]` CMU SEI** — Paul Clements, Felix Bachmann, Len Bass, David Garlan et al. (2nd ed., 2010), *Documenting Software Architectures: Views and Beyond*: Module, Component-and-Connector, and Allocation viewtypes.
  - **`[P5]` Thoughtworks** — Neal Ford, Rebecca Parsons, Patrick Kua & Pramod Sadalage (2nd ed., 2023), *Building Evolutionary Architectures*: automated Architecture Fitness Functions.
  - **`[P6]` ISO / IEC / IEEE** — *ISO/IEC/IEEE 42010:2022*: architectural viewpoints and traceability to architecture decisions.
  - **`[P8]` IETF** — Scott Bradner (1997) & Barry Leiba (2017), *RFC 2119 / RFC 8174*: normative keyword precision (`MUST`, `MUST NOT`, `SHOULD`, `MAY`).

## 3. Fail-Closed Execution Pipeline (Gates 0A to 3 + Anti-Drift)

Inherits all six Agentic Execution & Context-Update Hard Gates from `docs/axioms-graph/meta-engineering.md`:

1. **Gate 0A — Bifurcated Empirical Grounding (`[P1, P4]`):** Warm-Start emits an Empirical Source Manifest (artifact name, ID, version, date, `[VERIFIED]` vs. `[UNCERTAIN]`, proposed regime) and **HARD HALTS** for explicit approval. Cold-Start runs **1-question-per-turn** progressive elicitation until minimal baseline closes.
2. **Gate 0A.5 — Isolated Visual-Only Spatial Floorplan (Class A Anchor):** Predecessor: `GATE 0A: PASS`. Emit an isolated turn containing ONLY: single-line header with floorplan revision number, one clean working directory tree (2–3 coarse levels), and a single-line prompt to advance to Gate 0B. **HARD HALT** for visual sign-off.
3. **Gate 0B — Spoken-Friendly Clarification (1 Question Per Turn) & `HUMAN GO`:** Predecessor: `GATE 0A.5: PASS`. Resolve open boundary or release-horizon tensions in natural prose at 1 question per turn paired with a justified `recommendation:` (**Expected Behavior** + **Selection Requirement**). Any directory/boundary change triggers a **Topology Re-Anchor** back to Gate 0A.5 with an incremented revision number; `HUMAN GO` against a superseded floorplan is void.
4. **Gate 1 — Zoom-Level Compression & Boundary Isolation (`[P1, P3]`):** Map Context + Subsystems and explicitly name every forbidden dependency and trust boundary (`[P1]`).
5. **Gate 2 — Unified Tree, Prose Codemap & Invariant Ledger (`[P1, P4, P5]`):** Compile the clean unified tree, 1:1 coarse-grained codemap with 1–2 line macro rationales, and automated fitness enforcement sensor per invariant.
6. **Gate 3 — Context Budget Lock, Delivery & Spoken Verification Summary:** Enforce concise ceiling, offload deep mechanics to `docs/spec-graph/` and `docs/adr-graph/`, deliver `.md`, and emit a spoken-friendly Verification Summary.
7. **Anti-Drift Propagation Triggers (`mutability: living`):** Re-enter Gate 0A whenever: (a) genesis transitions to live code on disk, (b) an ADR activates or supersedes a boundary, (c) a frozen Minor/Major `-stg.md` introduces a Surface Delta ($\Delta\Sigma$), or (d) a sealed `-prx.md` materializes `[AUTHORIAL]` slots on disk.

## 4. Canonical Anatomy of `ARCHITECTURE.md` (7 Mandatory Sections)

1. **System Overview, Regime & Epistemic Status (`[P1, P2, P3]`):** Explicit `genesis_blueprint` vs. `live_operational_map` tag, `[OBSERVED]` vs. `[AUTHORIAL]` split, and 1-paragraph present-tense purpose.
2. **Full Unified Directory Tree (Allocation View `[P1, P4]`):** Clean fenced `text` tree at 2–3 coarse levels containing stable structural directories.
3. **Coarse-Grained Codemap & Macro Rationales (Module View `[P1, P2, P4]`):** Flat bold-labeled entries giving responsibility, 1–2 lines of architectural rationale, and links to governing ADRs/specs.
4. **Hard Subsystem Boundaries & Runtime Dataflow (C&C View `[P1, P3, P4]`):** Explicit forbidden-dependency laws and 1–3 concise runtime flows.
5. **Architectural Invariants & Fitness Enforcement (`[P1, P5]`):** 3–7 non-negotiable structural laws each paired with its automated enforcement sensor.
6. **Cross-Cutting Concerns & Contingencies (`[P1, P2]`):** Pointers to error handling, security/supply chain, packaging, and fallback contingencies (zero spec duplication).
7. **Navigation Map (`[P6]`):** Direct links to `docs/spec-graph/`, `constitution/`, `docs/adr-graph/`, and `stg-prx-graphs/goals.md`.

## 5. Verification Split, Negative Limits & Blocking Anti-Patterns

- **0-Token Mechanical Checks:** Line-1 `# H1`, Zero-Table, strict English, zero `TBD`/`TODO` stubs, valid flat-YAML footer Backmatter (`node_type: hub`, `layer: infometria`, `mutability: living`), and intact links.
- **Clean-Context Read-Only Critic Checks:** Clean Topology-vs-Prose separation, strict present tense (zero dead archaeology), accurate `[OBSERVED]` vs. `[AUTHORIAL]` tags, explicit forbidden boundaries, 1–2 line rationales without ADR/SRS duplication, and zero unpropagated structural drift.
- **Negative Operational Limits:** Living overviews rot silently if overloaded with fine-grained helper files or left unrefreshed after boundary-changing ADRs; refresh strictly on Propagation Triggers rather than every minor commit (`[P1, P7]`).
- **Blocking Anti-Patterns (`FAIL_SPEC`):** Predecessor bypass or unapproved empirical baseline; mixed tree-and-prose turn violating Gate 0A.5; cognitive overload multi-question dump; atlas bloat exceeding budget; dead archaeology or changelog drift; ADR/SRS prose duplication; invisible boundaries or unenforced invariants; aspirational masquerade presenting unbuilt `[AUTHORIAL]` slots as `[OBSERVED]`.

<!-- meta:start -->
```yaml
id: GALDRA-INF-ARCHITECTURE-OVERVIEW-SKILL
title: "Architecture Overview Protocol Skill"
node_type: leaf
layer: infometria
mutability: living
domain: galdra
created_at_utc: 2026-12-19T03:05:00Z
updated_at_utc: 2026-12-21T18:40:00Z
governed_by:
  - "docs/axioms-graph/meta-engineering.md"
  - "docs/axioms-graph/document-substrate.md"
status: active
```
<!-- meta:end -->
