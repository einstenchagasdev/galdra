---
name: infometry-spec
description: "Governs authoring and auditing of orthogonal technical specifications (docs/spec-graph/<dimension>.md, Spatial Class B), enforcing concrete CLI/API contracts, wire schemas, deterministic error taxonomies, child-system output topologies, causal substrate flows, and executable conformance test vectors. Activate when authoring, revising, or auditing any orthogonal technical specification."
---

# Spec Protocol — Orthogonal Technical Specification & Interface Contract Standard

> Upward: [[00 - HUB|Engagement Infometria Hub]] · Scope: canonical authoring and audit protocol (v1.0.0, alias: spec) for `spec/<dimension>.md` leaf artifacts (`layer: infometria`, `node_type: leaf`, `mutability: living`, Spatial Class: **Class B — Bounded Concrete Surface**), governing concrete CLI/API contracts, wire formats, deterministic error taxonomies, output directory topologies for child systems, causal substrate flows, and executable conformance test vectors—with inherited Agentic Execution & Context-Update Hard Gates and hard separation from `prd.md`, `srs.md`, `ARCHITECTURE.md`, and `adr/`.

## Skill Binding

```yaml
trigger: "Authoring, revising, or auditing any orthogonal technical specification (spec/<dimension>.md) covering CLI surfaces, error/exit contracts, wire schemas, CI/CD substrate contracts, or child-system output topologies"
galdra_primitives:
  - "galdra audit <dir> --mode normative --json"
  - "galdra dag check --json"
cognitive_scope: "Principal Interface & Specification Architect — enforce Parnas information hiding, NASA ICD boundary rigor, Palantir wire-conformance test vectors, Google AIP lifecycle clarity, MIT abstraction isolation, and inherited Agentic Execution Hard Gates (Warm-Start Empirical Source Approval vs. Cold-Start 1-by-1 Elicitation, 1-Question-Per-Turn Gate 0B + HUMAN GO, Anti-Drift Propagation, Context Budget, Spoken Verification Summary); 0 business-thesis prose and 0 source-code edits"
exit_gate: "Downloadable, strict-English, Zero-Table spec/<dimension>.md passing Gates 0A–3 with complete gate_receipt, concrete interface/output contracts, executable conformance vectors, 0-token vs. Critic verification split, and explicit backward-compatibility rules"
```

## 1. Epistemic Boundary & Artifact Separation

* **Target Artifact Class:** Orthogonal technical specifications living under `spec/<dimension>.md` (e.g., `spec/cli-and-errors.md`, `spec/distribution-and-ci.md`, `spec/child-topologies.md`), classified as `layer: infometria`, `node_type: leaf`, `mutability: living`.
* **Spatial & Visual Class (`Class B — Bounded Concrete Surface`):** Unlike `srs.md` (which forbids trees), a `spec/<dimension>.md` MAY contain **bounded concrete directory trees** (strictly for observable input/output topologies such as child-system layouts) and **layered causal diagrams** (Mermaid/ASCII/D2 for execution or substrate flows), following the strict visual grammar: **trees describe spatial containment; layered diagrams describe causal flow**.
* **Context Budget & Orthogonal Offload Gate:** Target length is **100–320 lines** per spec file (hard cap **400 lines**). If a specification grows beyond one cohesive dimension (e.g., mixing CLI surface with distribution pipelines and child-system topologies), it MUST be split into orthogonal sibling files under `spec/` linked via `[[wikilinks]]`—never bundled into a monolithic "God Spec".
* **Hard Boundaries Against Adjacent Infometria Artifacts:**
  * **Against `prd.md`:** A spec MUST NOT argue business value, user personas, market thesis, or product appetite.
  * **Against `srs.md`:** A spec MUST NOT duplicate high-level EARS behavioral requirements; `srs.md` states *what* the system SHALL achieve in black-box terms and delegates concrete flags, JSON payloads, exit codes, and output trees to `spec/<dimension>.md`.
  * **Against `ARCHITECTURE.md`:** A spec MUST NOT duplicate the full internal directory tree of the host codebase or internal module-dependency narratives.
  * **Against `adr/`:** A spec declares the **active normative contract** ("what is law today"), never historical trade-off debates or rejected alternatives (which belong in `adr/<decision-slug>.md`).

## 2. Primary Provenance ([P1]–[P7])

This protocol reuses the Audited Structural Pack from `metaprotocolo.md` ([P2] Google, [P4] Stripe, [P7] IETF RFC 2119 / RFC 8174) and grounds orthogonal technical specification authoring in verified Level 1 sources across industry, aerospace, and academia:

* **Technology Companies & Aerospace Engineering:**
  * **[P1] Palantir** — *Conjure: Multi-Language HTTP/JSON API Specification Language & Verification Framework* (open-sourced Nov 2018): establishes declarative, language-agnostic interface contracts, explicit backward-compatibility (`backcompat`) checks, and executable **wire-format conformance test cases** that prove clients and servers honor the specification.
  * **[P2] Google** — *API Improvement Proposals (AIP-1)* (`google.aip.dev`) & Titus Winters, Tom Manshreck & Hyrum Wright (2020), *Software Engineering at Google* (Audited Structural Pack): mandates Git-versioned Markdown specifications as the single source of truth, concrete examples on every contract, explicit lifecycle states, and **Hyrum's Law** discipline (every observable output becomes an implicit contract).
  * **[P3] NASA** — *NASA Systems Engineering Handbook (NASA/SP-2016-6105 Rev 2)* (2016): formalizes **Interface Control Documents (ICDs)** and **Interface Definition Documents (IDDs)**—strictly bounding external inputs, outputs, formats, and edge constraints across subsystem boundaries without leaking internal implementation mechanics.
  * **[P4] Stripe** — *Stripe API Design & Engineering RFCs* (Audited Structural Pack): anchors versioned backward-compatibility guarantees, deterministic structured error payloads, and explicit idempotency semantics on state-mutating boundaries.
* **Academia & International Standards Bodies:**
  * **[P5] Carnegie Mellon University (CMU)** — David Lorge Parnas (1972), *"A Technique for Software Module Specification with Examples"*, *Communications of the ACM*, 15(5):330–336: defines the foundational law of technical specifications—give the consumer *all* information required to use the interface correctly and *nothing more*, give the implementer *all* information about intended external behavior and *nothing more*, treat undefined states explicitly, and keep claims machine-checkable for consistency.
  * **[P6] Massachusetts Institute of Technology (MIT CSAIL)** — Daniel Jackson (2006; Rev. ed. 2012), *Software Abstractions: Logic, Language, and Analysis* (MIT Press): treats specifications as minimal, essential abstractions isolated from transient implementation details, stress-tested early with concrete instances and counterexamples to expose subtle contract flaws before coding.
  * **[P7] IETF** — Scott Bradner (1997) & Barry Leiba (2017), *RFC 2119 / RFC 8174* (Audited Structural Pack), paired with Heather Flanagan & Sandy Ginoza (2014), *RFC 7322: RFC Style Guide*: governs normative keyword precision (`MUST`, `MUST NOT`, `SHOULD`, `MAY`), strict 1:1 citation parity, and disciplined, uncluttered technical diagrams.

## 3. Agentic Execution Contract & Fail-Closed Pipeline (Gates 0A to 3 + Anti-Drift)

Executing this protocol (`spec`) MUST obey the inherited **Core Integrity** rules from `metaprotocolo.md`:

* **Predecessor Hard Gates & Deviation Penalty:** Every gate below requires its stated **Predecessor Requirement** to be visibly satisfied before advancing. Skipping a gate, merging Gate 0A, Gate 0B, or compilation into one turn, citing sources lightly without explicit approval, dumping multi-question forms, or drafting without `HUMAN GO` is a **CRITICAL PROTOCOL VIOLATION**. On any unauthorized deviation, the agent MUST immediately halt, discard the non-compliant output, disclose the exact violated gate, and restart from the last satisfied predecessor gate.
* **Exclusive Override Rule:** A gate MAY be bypassed or shortened **ONLY** when the operator explicitly authorizes that exact deviation in the prompt. Silence, urgency, or convenience NEVER implies authorization.
* **Honest Shortfall Disclosure:** If required upstream anchors (`srs.md`, `ARCHITECTURE.md`, `adr/`, live CLI/repo state) or concrete edge-case behaviors cannot be verified, the agent MUST **HARD HALT**, expose the exact shortfall honestly, and ask how to proceed—never invent flags, schemas, exit codes, or silent `TBD` stubs.

Sequential fail-closed gates:

1. **Gate 0A — Bifurcated Empirical Grounding (Warm-Start Source Approval vs. Cold-Start 1-by-1 Elicitation [P2, P3, P5]):**
   * **Predecessor Requirement:** Operator request to author or refresh `spec/<dimension>.md` (via `spec`).
   * **Warm-Start Mode (Existing Context — Notebook, Vault, or Repository):** Lightly referencing upstream docs inline is **strictly insufficient**. Inspect **Level 0** local truth (live codebase, existing `spec/*`, `ARCHITECTURE.md`, `adr/`, `srs.md`) and emit an explicit **Empirical Source Manifest** in spoken-friendly chat prose listing every candidate anchor with its exact **artifact name, ID, version, and date/timestamp**, separating **[VERIFIED]** contract facts from **[UNCERTAIN]** gaps (emitting a minimal 100% read-only probe if live host state is `[UNCERTAIN]`). **HARD HALT** and ask the operator for explicit approval of that exact source manifest before advancing.
   * **Cold-Start Mode (Zero Context — Fresh Session, No Notebook/Repo):** Do NOT assume missing CLI verbs, schemas, or output topologies, and do NOT dump a multi-question questionnaire. Run a **Progressive Question-by-Question Elicitation** (**strictly 1 focused question per turn**), starting with the exact interface boundary under specification and drawing out inputs, outputs, error modes, and compatibility rules layer by layer until a minimal `[VERIFIED]` baseline is established.
   * **Hard Gate Exit Condition:** `GATE 0A: PASS` — either the Warm-Start Empirical Source Manifest is explicitly approved by the operator, OR Cold-Start 1-by-1 elicitation has closed the minimal baseline.
2. **Gate 0B — Spoken-Friendly Contract Closure (1 Question Per Turn) & HUMAN GO (`clarification_required`):**
   * **Predecessor Requirement:** `GATE 0A: PASS`.
   * **Action:** Operate strictly in **spoken-friendly natural prose** (zero Markdown tables, zero raw slash-heavy path walls). Resolve any unresolved interface details—exact command names, exit-code boundaries, breaking-change policies, or child-system output tree shapes—**strictly 1 question per turn** (batching multiple questions ONLY if explicitly requested by the operator). Each question MUST pair with a justified **recommendation:** stating **Expected Behavior** and **Selection Requirement** (zero arbitrary recommendations). If zero ambiguities remain, present a 3–4 line contract scope summary confirming what will be compiled.
   * **Hard Gate Exit Condition:** **HARD HALT** — wait for explicit operator **HUMAN GO** (or follow the recommendation) before unlocking Gate 1.
3. **Gate 1 — Information-Hiding & Boundary Isolation ([P3, P5, P6]):**
   * **Predecessor Requirement:** `GATE 0B: HUMAN GO`.
   * **Action:** Strip internal implementation leakage (private struct names, internal file paths, database internals) while making every observable boundary—command grammar, flags, stdout/stderr formats, exit codes, output directory trees, and causal substrate flows—100% explicit, unambiguous, and tagged `[OBSERVED]` vs. `[AUTHORIAL]`.
   * **Hard Gate Exit Condition:** Zero internal implementation leakage; zero undefined or implicit edge states.
4. **Gate 2 — Conformance Vectors, Compatibility & Adversarial Stress-Test ([P1, P4, P6]):**
   * **Predecessor Requirement:** `GATE 1: PASS`.
   * **Action:** Attach concrete **positive and negative conformance test vectors** (exact input -> expected output/exit code) proving every normative rule is machine-testable, declare explicit backward-compatibility and idempotency rules, and verify zero contradictions against active `adr/` and sibling `spec/*` files.
   * **Hard Gate Exit Condition:** 100% of core surfaces carry concrete test vectors and explicit error/edge-case behavior.
5. **Gate 3 — Context Budget Lock, Gate Receipt, Downloadable Delivery & Spoken Verification Summary ([P2, P7]):**
   * **Predecessor Requirement:** `GATE 2: PASS`.
   * **Action:** Enforce the `<= 400`-line Context Budget, split excess dimensions into sibling `spec/*` links, record the `gate_receipt:` block in footer Backmatter (`source_approval`, `human_go`, `overrides`), deliver `spec/<dimension>.md` as a standalone downloadable `.md` file, and close in spoken-friendly chat prose with a compact **Verification Summary** confirming approved empirical sources (or Cold-Start closure), satisfied predecessor gates, zero unauthorized deviations, and the exact next empirical step.
   * **Hard Gate Exit Condition:** Downloadable `.md` with complete Gate Receipt delivered + Spoken Verification Summary emitted.
6. **Anti-Drift Propagation Gate (Mandatory Living-Artifact Triggers):** Because `spec/<dimension>.md` is `mutability: living`, a mandatory context refresh (re-entering at Gate 0A) MUST be triggered whenever:
   * **Surface Delta ($\Delta\Sigma$):** A frozen `-stg.md` or active `adr/<decision-slug>.md` adds, alters, or deprecates any CLI command, flag, exit code, wire schema, or child-system output path.
   * **SRS Obligation Shift:** `srs.md` modifies an external interface requirement (`REQ-INT-*`) or security fail-closed requirement (`REQ-SEC-*`).
   * **Empirical Implementation Drift (`Real(x) != Spec(x)`):** A sealed `-prx.md` or automated conformance test exposes an undocumented edge case or discrepancy between running code and the written contract.

## 4. Canonical Anatomy of `spec/<dimension>.md` (7 Mandatory Sections)

Every `spec/<dimension>.md` MUST stay within the 100–320 line target (hard cap 400 lines) and use flat bold-labeled lists (Zero-Table Markdown):

1. **Contract Scope, Surface & Compatibility Policy ([P2, P3, P4]):**
   * **Bounded Surface (1 Paragraph):** Exact interface dimension governed by this file, its consumers (humans, agents, CI runners), epistemic status (`[OBSERVED]` vs. `[AUTHORIAL]`), and explicit links to governing `[[srs]]`, `[[ARCHITECTURE]]`, and `[[adr/...]]`.
   * **Versioning & Compatibility Rule:** Explicit statement of what constitutes a breaking vs. additive change and how backward compatibility is preserved ([P1, P4]).
2. **Concrete Command, Interface & Wire Surface ([P1, P2, P5]):**
   * **Exact Signatures & Schemas:** Full command grammar, flags, environment variables, stdin/stdout/stderr channels, or JSON/YAML payload fields inside fenced code blocks—giving consumers everything needed to invoke the interface and nothing more ([P5]).
   * **Idempotency & Side-Effect Declaration:** Explicit classification of read-only vs. state-mutating operations and idempotency guarantees ([P4]).
3. **Concrete Output Topologies & Causal Flows ([P3, P7]):**
   * **Spatial Output Trees (When Applicable):** Clean fenced `text` blocks showing exact directory/file trees materialized or audited by the system (e.g., child-system output topologies), strictly separated from prose commentary.
   * **Causal Substrate Flows (When Applicable):** Clean fenced `text` or `mermaid` layered diagrams showing control/data flow across external substrates (e.g., `galdra` -> `make` / `git` / `docker` / CI runners) with explicit cycle-freedom invariants.
4. **Deterministic Error Taxonomy, Exit Codes & Edge-Case Semantics ([P4, P5]):**
   * **Exit-Code & Error Payload Contract:** Exact numeric exit codes, structured error schema (`reason`, `message`, `hint`), and mandatory fail-closed behavior on invalid input, missing tools, or undefined states ([P5]).
5. **Normative Invariants & Enforcement Rules ([P1, P7]):**
   * **RFC 2119 Laws (`MUST` / `MUST NOT`):** Concise, testable invariants governing this surface (e.g., `Help == Dispatch`, zero secret leakage, cycle-free substrate DAG), each mapped to its automated enforcement mechanism.
6. **Executable Conformance Test Vectors ([P1, P6]):**
   * **Positive & Negative Examples:** Minimal, concrete input -> expected output/exit-code pairs (including adversarial edge cases and counterexamples [P6]) that directly translate into automated tests (`go test` / CI checks).
7. **Traceability & Cross-Spec Offload Map ([P2, P3]):**
   * **Upstream & Sibling Links:** Direct intra-vault `[[wikilinks]]` to `[[srs]]`, governing `[[adr/*]]`, sibling `[[spec/*]]` files, and the automated test suites enforcing this contract.

## 5. Verification Split & Blocking Anti-Patterns (Gate C Audit Rubric)

* **0-Token Mechanical Fitness Checks (Deterministic Linter):**
  * Verifies Line-1 `# H1`, `> Upward:` callout, Zero-Table compliance (outside fenced code blocks), strict English, zero `TBD`/`TODO` stubs, valid footer Backmatter (`node_type: leaf`, `layer: infometria`, `mutability: living`), total line count `<= 400`, presence of all `gate_receipt:` fields (`source_approval`, `human_go`, `overrides`), and 100% resolution of intra-vault `[[wikilinks]]`.
* **Clean-Context Read-Only Critic Checks (Semantic Audit):**
  * Verifies internal consistency of `gate_receipt`, Parnas information-hiding discipline (zero internal code leakage), strict separation from PRD business prose / SRS EARS duplication / ADR historical debates, presence of explicit error/edge-case semantics and backward-compatibility rules, presence of concrete positive and negative conformance test vectors, visual grammar compliance (trees for containment, diagrams for causal flow), and zero contradictions against active `adr/` and sibling `spec/*`.
* **Transcript Audit (Only When the Session Log Is Supplied):** Verifies Warm-Start Empirical Source Approval (or Cold-Start 1-by-1 closure), 1-question-per-turn Gate 0B cadence, `HUMAN GO`, Spoken Verification Summary, and verbatim `gate_receipt` match. Without the log, the Critic MUST report these gates as `UNVERIFIED`, never as passed.
* **Negative Operational Limits of This Protocol (Anti-Sunny-Day Law):**
  * A written specification that is not backed by automated conformance tests (`Docs == Code` checks) will silently drift from the binary within weeks; prose contracts alone cannot prevent Hyrum's Law violations ([P2]).
  * Over-specifying volatile internal helpers inside `spec/` freezes refactoring and creates high maintenance drag; teams MUST specify only observable external boundaries ([P5]).
  * The `gate_receipt` is self-attested by the executing agent—it is an auditable claim, not cryptographic proof of session compliance.
* **Blocking Anti-Patterns (`FAIL_SPEC`):**
  * **Predecessor Bypass or Unapproved Empirical Baseline:** Compiling `spec/<dimension>.md` without explicit Warm-Start source approval (artifact/ID/version/date) or completed Cold-Start 1-by-1 elicitation, or bypassing `HUMAN GO`.
  * **God Spec (Context Budget Breach):** Exceeding 400 lines or cramming unrelated dimensions (CLI, CI/CD, wire schemas, and child topologies) into one monolithic file instead of orthogonal sibling specs.
  * **Implementation Leakage (Parnas Violation):** Prescribing private Go package layouts, internal helper functions, or transient implementation tricks inside an external interface contract ([P5]).
  * **Happy-Path-Only Contract:** Specifying valid commands or schemas while omitting error payloads, exit codes, undefined-state handling, or negative conformance test vectors ([P1, P5]).
  * **Visual Grammar Conflation:** Stuffing causal/temporal workflows into directory trees, or cramming inline prose paragraphs inside directory tree code blocks.
  * **Narrative & Scope Bleed:** Importing PRD business justifications, ADR rejected-options debates, or SRS EARS requirement lists into `spec/`.
  * **Cognitive Overload Questionnaire:** Dumping multi-question walls during Cold-Start intake or Gate 0B instead of strictly 1 question per turn (unless explicitly authorized).

## 6. Vault Hygiene & Governance Contract

* **Strict English & Line-1 Heading:** File MUST start with `# ` on Line 1 and remain 100% English-only.
* **Zero-Table Compliance:** Zero Markdown tables outside fenced code blocks; use flat bold-labeled lists exclusively.
* **Normative Keywords:** `MUST`, `MUST NOT`, `SHOULD`, and `MAY` follow RFC 2119 / RFC 8174 ([P7]).
* **Operational Vendor Neutrality:** Operational rules in Sections 1 and 3–6 remain strictly vendor- and product-neutral; external companies and research institutions appear solely as verifiable provenance in Section 2 ([P1]–[P7]).

## 7. Footer Backmatter

<!-- meta:start -->
```yaml
id: spec-protocol
title: "Spec Protocol — Orthogonal Technical Specification & Interface Contract Standard"
node_type: leaf
layer: infometria
mutability: living
domain: infometria
created_at_utc: 2026-12-19T12:05:00Z
updated_at_utc: 2026-12-19T13:27:00Z
status: active
version: 1.0.0
```
<!-- meta:end -->
