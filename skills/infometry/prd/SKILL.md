---
name: infometry-prd
description: "Governs authoring and auditing of Product Requirements Documents, enforcing problem-world isolation, [OBSERVED] versus [AUTHORIAL] epistemic tagging, KAOS assumptions and obstacles, paired guardrails, kill criteria, and strict separation from ADRs, SRS, and execution roadmaps. Activate when authoring, revising, or auditing a product's foundational PRD."
---

# PRD Protocol Skill — Problem Framing & Falsifiable Value

> Scope: Canonical authoring and audit skill for Product Requirements Documents (`layer: infometria`, `mutability: living`), governing the macro ~5% product thesis, problem-world isolation, `[OBSERVED]` vs. `[AUTHORIAL]` epistemic tagging, KAOS assumptions and obstacles, paired guardrails, and hard separation from ADRs, SRS, and execution roadmaps.

## Skill Binding

```yaml
trigger: "Authoring, revising, or auditing a product's foundational PRD before freezing architectural decisions (docs/adr-graph/) or verifiable system requirements (SRS)"
galdra_primitives:
  - "galdra help --json"
  - "galdra version --json"
cognitive_scope: "Product Strategist & Principal Requirements Architect — frame problem-world evidence ([OBSERVED] vs. [AUTHORIAL]), value thesis, appetite, four SVPG product risks, KAOS assumptions/obstacles, GQM metrics, paired guardrails, and kill criteria; 0 architecture design, 0 wire/CLI contracts, and 0 source-code edits"
exit_gate: "Living PRD (<= 180 lines) passes Zero-Table, strict English, anti-solutioning, [OBSERVED]/[AUTHORIAL] tagging, KAOS assumption separation, paired-guardrail, and Gate C blocking anti-pattern checks"
```

## 1. Epistemic Boundary & Artifact Separation

A PRD establishes **why** a system deserves to exist, **whose** real-world problem it solves, and **what** falsifiable outcome proves value — never **how** the software is architected or implemented (`[P9, P10, P13]`):

- **PRD:** Operator/business intent, problem world ($W$), value thesis, appetite, pre-patched rabbit holes, non-goals, dominant risks, unenforceable environmental assumptions, and kill criteria.
- **ADR (`docs/adr-graph/`):** High-reversal-cost architectural trade-offs and defeated design options.
- **SRS & Specs (`docs/spec-graph/`):** Verifiable black-box functional/non-functional contracts, wire schemas, exit codes, and security invariants.
- **Execution Radar (`stg-prx-graphs/goals.md`):** Temporal sequencing, active deadlines, and release-wave prioritization.

## 2. Primary Provenance (`[P1]`–`[P14]`)

- **Technology Companies & Product Organizations:**
  - **`[P1]` Amazon** — Colin Bryar & Bill Carr (2021), *Working Backwards* (PR/FAQ & 6-Pager): future-state Press Release and adversarial Internal FAQs surfacing top failure modes upfront.
  - **`[P2]` Intercom (lineage: Google, Meta)** — Paul Adams (*Intercom on Product Management*): 1-page brevity, context-anchored Job Stories (*When X, I want Y, so I can Z*), and strict anti-solutioning.
  - **`[P3]` Basecamp / 37signals** — Ryan Singer (2019), *Shape Up*: fixed **Appetite** (constraint, not wishful estimate), pre-patched **Rabbit Holes**, and explicit **No-Gos**.
  - **`[P4]` SVPG** — Marty Cagan (2017/2020), *Inspired* & *Empowered*: lightweight living discovery hypotheses and the **Four Product Risks** (Value, Usability, Feasibility, Business Viability).
  - **`[P5]` Product Talk** — Teresa Torres (2021), *Continuous Discovery Habits*: Opportunity Solution Trees and distinguishing empirical opportunities from deductive theses.
  - **`[P6]` Linear** — Karri Saarinen & Tuomas Artman (*The Linear Method*): short, plain-language living project specs over bureaucratic trackers.
  - **`[P7]` Stripe** — Stripe Engineering (*How Stripe Builds Software*): single Named Decider, explicit review windows, and rollback/reversibility paths.
  - **`[P8]` Intel** — Andrew S. Grove (1983/1995), *High Output Management*: **Paired Indicators** (counter-indicators) guarding against Goodhart's Law.
- **Academia, Labs & International Standards:**
  - **`[P9]` ISO / IEC / IEEE** — *ISO/IEC/IEEE 29148:2018*: separation of Business/Stakeholder Requirements from System/Software Requirements.
  - **`[P10]` INCOSE** — *INCOSE Guide to Writing Requirements (GtWR)* v4 (2023): singularity, non-ambiguity, and freedom from premature design constraints.
  - **`[P11]` AT&T Bell Labs / Open University** — Michael Jackson (2001), *Problem Frames*: entailment $S, W \vdash R$ separating Problem World ($W$) from Machine Specification ($S$), and **Normal Design** vs. **Radical Design**.
  - **`[P12]` UCLouvain** — Axel van Lamsweerde (2009), *Requirements Engineering* (KAOS): separation of software-enforced Requirements from unenforceable environmental **Assumptions**, plus **Obstacle Analysis**.
  - **`[P13]` Process Impact / Seilevel** — Karl Wiegers & Joy Beatty (3rd ed., 2013), *Software Requirements*: three-tier Business -> User -> System hierarchy.
  - **`[P14]` NASA SEL / UMD / Fraunhofer IESE** — Victor Basili, Gianluigi Caldiera & H. Dieter Rombach (1994), *Goal Question Metric (GQM)*: measurable goals anchored to baselines.

## 3. Fail-Closed Authoring Pipeline (Gates 0 to 3)

Inherits the Agentic Execution Hard Gates from `docs/axioms-graph/meta-engineering.md` (Warm-Start source approval or Cold-Start 1-question-per-turn elicitation + `HUMAN GO`):

1. **Gate 0 — Problem-World Isolation & Epistemic Tagging (`[P2, P5, P11]`):** Document real-world friction ($W$), current workaround, and measurable cost. Tag every claim `[OBSERVED]` (empirical field signal) or `[AUTHORIAL]` (deductive first-principles hypothesis). Naming the proposed tool, language, or architecture is strictly forbidden in Gate 0.
2. **Gate 1 — Design Regime & Dominant Risk Lock (`[P4, P11]`):** Classify as `normal_design` or `radical_design` (capping v1 scope to minimal core value proof if radical). Identify the single dominant unanswered SVPG risk (`value`, `usability`, `feasibility`, or `business_viability`) and the real-world evidence required to retire it.
3. **Gate 2 — Adversarial Friction & Obstacle Stress-Test (`[P1, P7, P12]`):** Surface unenforceable environmental KAOS Assumptions, enumerate top 3 failure modes, assign a single Named Decider, and lock objective Kill / Pivot Criteria.
4. **Gate 3 — Concise Compilation & Bridging (`[P2, P6, P9, P10]`):** Compile into a concise living artifact (target 60–140 lines; hard cap 180 lines), offloading mechanics and schedules to `docs/adr-graph/`, SRS, `docs/spec-graph/`, and `stg-prx-graphs/goals.md`.

## 4. Canonical Anatomy of a PRD (7 Mandatory Sections)

1. **Problem World & Epistemic Ledger (`[P2, P5, P11]`):** Specific affected role, current workaround and cost, separated `[OBSERVED]` vs. `[AUTHORIAL]` ledger, and zero solution smuggling.
2. **Value Thesis, Operator Job Stories & Press Release (`[P1, P2, P13]`):** 1-paragraph future-state Press Release, 2–4 context-anchored Job Stories, and candid long-term strategic intent.
3. **Macro Scope, Appetite, Rabbit Holes & Non-Goals (`[P3, P6, P11]`):** Design regime, fixed Appetite constraint, high-level capabilities (zero CLI flags or schemas), pre-patched Rabbit Holes, and explicit Non-Goals each paired with a Reconsideration Trigger.
4. **Four Risks, KAOS Assumptions & Obstacle Matrix (`[P4, P5, P12]`):** Dominant unanswered SVPG risk + discovery proof, residual risk statuses, unenforceable KAOS environmental assumptions, and critical negative-scenario obstacles with mitigations.
5. **Falsifiable Success Criteria, Guardrails & Reversibility (`[P7, P8, P14]`):** GQM primary success metrics with dated baselines, paired guardrail counter-indicators, Named Decider, explicit review window, and rollback/pivot threshold.
6. **Adversarial Internal FAQs & Kill Criteria (`[P1, P12]`):** 3–5 candid answers to skeptical engineering objections, Top 3 Reasons This Product Fails, and measurable Kill Criteria.
7. **Infometria Bridge (`[P9, P10]`):** Direct links to `docs/adr-graph/`, SRS/`docs/spec-graph/`, and `stg-prx-graphs/goals.md`.

## 5. Blocking Anti-Patterns & Negative Operational Limits

- **Negative Operational Limits:** Over-specifying internal architecture inside a PRD creates stale waterfall prose; conversely, omitting candid Kill Criteria turns discovery hypotheses into sunk-cost dogma.
- **Blocking Anti-Patterns (`FAIL_SPEC`):** Solution smuggling inside Section 1; unmarked blending of `[OBSERVED]` facts and `[AUTHORIAL]` hypotheses; SRS/ADR creep (flags, schemas, exit codes, low-level trade-offs); treating human adoption as an enforced requirement rather than a KAOS Assumption; unbounded appetite without Rabbit Holes or Non-Goals; unfalsifiable vague adjectives ("clean", "robust") lacking GQM baselines and Kill Criteria; exceeding 180 lines or embedding Markdown tables or `TBD` stubs.


- **External Epistemic Audit & Concrete Handoff Grounding:** When an external epistemic verifier (such as Uranus `Gate A -> Gate B -> Gate C` with `>= 5` distinct canonical organizations and cryptographic `sha256_body`/`pack_digest`) is active in the harness, pass Gate C (`verdict: pass`) before sealing and verify byte-identical SHA-256 on disk. In every handoff summary, explain concretely *how* each cited methodology shaped the artifact and which anti-pattern it blocked (never emit a bare acronym list).

<!-- meta:start -->
```yaml
id: GALDRA-INF-PRD-SKILL
title: "PRD Protocol Skill — Problem Framing & Falsifiable Value"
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
