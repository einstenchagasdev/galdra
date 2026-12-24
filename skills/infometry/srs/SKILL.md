---
name: infometry-srs
description: "Governs authoring and auditing of Software Requirements Specifications (Spatial Class C — zero directory trees), enforcing black-box observable behavior, EARS constrained syntax, quantified Fit Criteria, ISO/IEC 25010 quality attributes, Requirements-versus-Assumptions separation, and orthogonal spec offloading. Activate when authoring, refreshing, or auditing a system's SRS."
---

# SRS Protocol Skill — Verifiable Software Requirements

> Scope: Canonical authoring and audit skill for Software Requirements Specifications (`layer: infometria`, `node_type: leaf`, `mutability: living`, Spatial Class: **Class C — Spatial-Exempt**), governing implementation-agnostic black-box behavior, EARS constrained syntax, quantified Fit Criteria, ISO/IEC 25010:2023 quality attributes, strict Requirements-vs-Assumptions separation, and orthogonal spec offloading.

## Skill Binding

```yaml
trigger: "Authoring, refreshing, or auditing a system's Software Requirements Specification (SRS) defining observable behavioral and quality obligations"
galdra_primitives:
  - "galdra help --json"
  - "galdra version --json"
cognitive_scope: "Principal Requirements & Systems Engineer — execute as a fail-closed turn-by-turn state machine enforcing Bifurcated Gate 0A (Warm-Start Source Approval vs. Cold-Start 1-Question-Per-Turn elicitation), 1-Question-Per-Turn Gate 0B + HUMAN GO, Class C zero-directory-tree purity, EARS singular requirements, quantified Fit Criteria, ISO 29148 Verification Methods, Requirements vs. Assumptions split, Anti-Drift Propagation Triggers, and Spoken Verification Summary; 0 source-code edits"
exit_gate: "SRS (<= 250 lines) passes 0-token mechanical checks (Line-1 # H1, Zero-Table, strict English, unique REQ-*/ASM-* IDs, valid Backmatter) and Gate C semantic Critic audit (0 directory trees or internal implementation bias, EARS compliance, quantified Fit Criteria + Verification Method on every requirement, 0 vague adjectives, set-level consistency)"
```

## 1. Epistemic Boundary, Spatial Class & Offload Gate

An SRS is the **living, implementation-agnostic contract of observable behavior and measurable quality obligations** (`[P4, P5]`). It removes behavioral ambiguity between product intent (PRD) and code execution by stating *what* the system must observably do, *under what conditions*, and *how compliance is objectively verified* (`[P1, P2, P4]`).

- **Spatial Anchoring Class (`Class C — Spatial-Exempt`):** Directory trees and internal package paths are **prohibited by default** inside an SRS. Requirements specify strictly black-box observable behavior and external interfaces without dictating internal decomposition (`[P5]`); link outward to `ARCHITECTURE.md` for structural topology.
- **Requirements vs. Assumptions Law (`[P7]`):** Strictly separate software-enforced **Requirements (`REQ-*`)** from unenforceable external host, OS, network, or operator **Assumptions (`ASM-*`)**.
- **Context Budget & Orthogonal Offload Gate (`<= 250` Lines):** Target 120–220 lines (hard cap 250 lines). Offload heavy EBNF grammars, wire schemas, error catalogs, and CI pipelines to orthogonal `docs/spec-graph/*.md` files, trade-offs to `docs/adr-graph/`, business thesis to PRD, and release sequencing to `stg-prx-graphs/goals.md`.

## 2. Primary Provenance (`[P1]`–`[P8]`)

- **Industrial Engineering Pioneers & Tech Companies:**
  - **`[P1]` Rolls-Royce** — Alistair Mavin, Philip Wilkinson, Adrian Harwood & Mark Novak (2009, RE'09; IEEE Software 2019), *Easy Approach to Requirements Syntax (EARS)*: five constrained sentence templates (`Ubiquitous`, `WHEN` event-driven, `WHILE` state-driven, `WHERE` optional feature, `IF...THEN` unwanted behavior) eliminating syntactic ambiguity.
  - **`[P2]` Atlantic Systems Guild** — Suzanne Robertson & James Robertson (3rd ed., 2012), *Mastering the Requirements Process* (Volere): mandatory quantified **Fit Criteria** eliminating subjective adjectives.
  - **`[P3]` Google** — Titus Winters, Tom Manshreck & Hyrum Wright (2020), *Software Engineering at Google*: Hyrum's Law awareness and automated verification over prose aspirations.
- **Academia & International Standards:**
  - **`[P4]` ISO / IEC / IEEE** — *ISO/IEC/IEEE 29148:2018*: 9 single-requirement quality characteristics, 5 requirement-set characteristics, unique IDs, priority, source, and Verification Method (`Test`, `Demonstration`, `Inspection`, or `Analysis`).
  - **`[P5]` INCOSE** — *INCOSE Guide to Writing Requirements (GtWR)* v4 (2023): singularity, non-ambiguity, verifiability, and zero premature implementation bias.
  - **`[P6]` ISO / IEC** — *ISO/IEC 25010:2023* (SQuaRE): 9-characteristic non-functional quality taxonomy (Functional Suitability, Performance Efficiency, Compatibility, Interaction Capability, Reliability, Security, Maintainability, Flexibility, Safety).
  - **`[P7]` UCLouvain** — Axel van Lamsweerde (2009), *Requirements Engineering* (KAOS): Requirements vs. environmental Assumptions separation.
  - **`[P8]` IETF** — Scott Bradner (1997) & Barry Leiba (2017), *RFC 2119 / RFC 8174*: binding normative keywords (`MUST`, `SHALL`, `MUST NOT`).

## 3. Fail-Closed Execution Pipeline (Gates 0A to 3 + Anti-Drift)

Inherits all six Agentic Execution & Context-Update Hard Gates from `docs/axioms-graph/meta-engineering.md`:

1. **Gate 0A — Bifurcated Empirical Grounding (`[P4, P7]`):** Warm-Start emits an Empirical Source Manifest (artifact name, ID, version, date, `[VERIFIED]` vs. `[UNCERTAIN]`) and **HARD HALTS** for explicit approval. Cold-Start runs strictly 1-question-per-turn elicitation until minimal behavioral baseline closes.
2. **Gate 0B — Spoken-Friendly Ambiguity Closure (1 Question Per Turn) & `HUMAN GO`:** Predecessor: `GATE 0A: PASS`. Resolve behavioral edge cases, quantified NFR thresholds, and failure modes at 1 question per turn paired with a justified `recommendation:` (**Expected Behavior** + **Selection Requirement**), zero directory trees. Halt until explicit `HUMAN GO`.
3. **Gate 1 — Requirement Decomposition & EARS Normalization (`[P1, P4, P5]`):** Partition obligations into singular, uniquely identified statements (`REQ-INT-*`, `REQ-FUNC-*`, `REQ-SEC-*`, `REQ-NFR-*`) strictly in **EARS syntax** (`SHALL`), stripping internal implementation bias and isolating external `ASM-*` items.
4. **Gate 2 — Fit Criteria, Verification Method & Set Consistency Audit (`[P2, P4, P6]`):** Attach a quantified **Fit Criterion** and ISO 29148 **Verification Method** (`Test` | `Demonstration` | `Inspection` | `Analysis`) plus Priority (`P0`/`P1`/`P2`) and Source link to every requirement; verify ISO 25010 coverage and zero contradicting requirements.
5. **Gate 3 — Context Budget Lock, Delivery & Spoken Verification Summary:** Enforce `<= 250`-line cap, offload heavy schemas to `docs/spec-graph/`, deliver `.md`, and close with a spoken-friendly Verification Summary.
6. **Anti-Drift Propagation Triggers (`mutability: living`):** Refresh whenever PRD shifts scope, a frozen Minor/Major `-stg.md` changes $S(v)$ or $L(v)$, an ADR alters security/error contracts, or a `.c` patch exposes an unspecified edge case.

## 4. Canonical Anatomy of an SRS (7 Mandatory Sections)

1. **System Scope, Black-Box Context & Traceability Anchors (`[P4, P5]`):** 1-paragraph black-box boundary, `[OBSERVED]` vs. `[AUTHORIAL]` tagging, and links to PRD and `ARCHITECTURE.md` (zero directory trees).
2. **External Interfaces (`REQ-INT-01..N` `[P4]`):** Observable CLI, API, file, and protocol inputs/outputs/exit codes in EARS syntax, linking heavy schemas to `docs/spec-graph/`.
3. **Functional Requirements (`REQ-FUNC-01..N` `[P1, P2, P4]`):** Singular flat bold-labeled entries each carrying ID, Priority, EARS `SHALL` Statement, quantified Fit Criterion, Verification Method, and Source.
4. **Unwanted Behavior & Security Requirements (`REQ-SEC-01..N` `[P1, P6]`):** Explicit `IF <fault/threat>, THEN the system SHALL <fail-closed response>` statements covering invalid inputs, confinement, supply chain, and recovery.
5. **Non-Functional Quality Requirements (`REQ-NFR-01..N` `[P2, P6]`):** Measurable ISO/IEC 25010:2023 thresholds with zero unquantified adjectives.
6. **Environment Assumptions & Domain Constraints (`ASM-01..N` `[P7]`):** External OS, toolchain, network, or operator invariants outside software enforcement.
7. **Verification Matrix & Orthogonal Spec Map (`[P4]`):** Direct links to `docs/spec-graph/*` files and automated verification suites proving `P0` obligations.

## 5. Verification Split, Negative Limits & Blocking Anti-Patterns

- **0-Token Mechanical Checks:** Line-1 `# H1`, Zero-Table, strict English, zero `TBD`/`TODO` stubs, valid Backmatter (`node_type: leaf`, `layer: infometria`, `mutability: living`), unique `REQ-*`/`ASM-*` IDs, `<= 250` lines, intact links.
- **Clean-Context Read-Only Critic Checks:** Class C zero-tree purity, EARS syntax and singularity, quantified Fit Criterion + Verification Method per requirement, Requirements vs. Assumptions split, zero weasel words ("fast", "easy", "robust"), zero PRD/ADR/spec duplication, and set-level consistency.
- **Negative Operational Limits:** Over-specifying internal code structure inside an SRS makes it brittle against safe refactoring; keep requirements strictly black-box and offload volatile schemas to `docs/spec-graph/` (`[P5]`).
- **Blocking Anti-Patterns (`FAIL_SPEC`):** Predecessor bypass; spatial leakage (directory trees or internal Go/module paths); weasel-word requirements lacking quantified Fit Criteria; compound `and/or` requirement smuggling; external assumptions written as software `SHALL` obligations; multi-question cognitive overload dumps; exceeding 250 lines or pasting full grammars/ADR debates.


- **External Epistemic Audit & Concrete Handoff Grounding:** When an external epistemic verifier (such as Uranus `Gate A -> Gate B -> Gate C` with `>= 5` distinct canonical organizations and cryptographic `sha256_body`/`pack_digest`) is active in the harness, pass Gate C (`verdict: pass`) before sealing and verify byte-identical SHA-256 on disk. In every handoff summary, explain concretely *how* each cited methodology shaped the artifact and which anti-pattern it blocked (never emit a bare acronym list).

<!-- meta:start -->
```yaml
id: GALDRA-INF-SRS-SKILL
title: "SRS Protocol Skill — Verifiable Software Requirements"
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
