---
name: infometry-adr
description: "Governs authoring and auditing of atomic Architecture Decision Records under docs/adr-graph/, enforcing Type 1 versus Type 2 triage, Y-Statement compression, H0 and rival option defeat, negative operational limits, security surface deltas, confirmation fitness checks, and causal supersession graphs. Activate when authoring, refining, dissolving a Day-0 umbrella, superseding, or auditing an ADR."
---

# ADR Protocol Skill — Causal Architecture Decision Records

> Scope: Canonical authoring and audit skill for Architecture Decision Records (`docs/adr-graph/`, `layer: infometria`, `node_type: adr`), governing atomic architecturally significant decisions, Type 1 vs. Type 2 triage, Y-Statement compression, defeated alternatives ($H_0$ + rivals), negative operational limits, security surface hooks, confirmation fitness checks, and causal supersession graphs.

## Skill Binding

```yaml
trigger: "Authoring, refining, dissolving a Day-0 umbrella, superseding, or auditing an architectural decision record under docs/adr-graph/"
galdra_primitives:
  - "galdra help --json"
  - "galdra version --json"
cognitive_scope: "Staff / Principal Systems Architect — enforce atomic decision nodes, triage architectural significance, isolate present-tense active forces from dead archaeology, capture value-neutral context ([OBSERVED] vs. [AUTHORIAL]), compress trade-offs via Y-Statement, defeat H0 and >= 2 rival options, declare negative consequences, security surface delta, and confirmation fitness checks; 0 source-code edits"
exit_gate: "ADR passes 0-token mechanical checks (Line-1 # H1, Zero-Table, strict English, valid Backmatter node_type: adr, <= 25-line topological delta cap) and Gate C semantic Critic audit (value-neutral context, active-voice decision, >= 2 defeated alternatives, explicit negative limits, confirmation check, review trigger, 0 dead archaeology, 0 active-sibling contradictions)"
```

## 1. Epistemic Boundary, Decision Graph & Artifact Separation

An Architecture Decision Record captures **strictly one architecturally significant decision** — preserving *why* a structural choice was made, *which* alternatives were defeated, and *what* downsides were knowingly accepted (`[P1, P2, P7]`).

- **Atomic Causal Decision Nodes (Zero God-ADRs):** Each decision lives as one atomic node (`node_type: adr`) linked causally via `depends_on:`, `supersedes:`, and `superseded_by:` edges — never bundled into a multi-decision monolith. Within `docs/adr-graph/`, filenames use strict sequential kebab-case (`0001-unified-root-topology.md`) per `docs/axioms-graph/document-substrate.md`.
- **Day-0 Umbrella Dissolution Clause:** A greenfield system MAY start with a temporary synthesis umbrella ONLY during initial discovery; it MUST dissolve into atomic ADR nodes (sealing the umbrella as `mutability: sealed`, `status: superseded`) before the first frozen contract release.
- **Mutability & Cold-Storage Lifecycle:**
  - **Accepted Sealed / Active Decision:** Immutable foundational decisions seal at `mutability: sealed`, `status: active`; active decisions open to non-reversing clarification remain `mutability: living`, `status: active`.
  - **Architectural Reversal (Cold Storage):** Reversing a settled decision MUST seal the prior node (`mutability: sealed`, `status: superseded`, `superseded_by:`) and mint a new node declaring `supersedes:` (`[P2, P3]`). Superseded ADRs remain cold storage and are NEVER loaded by default into active agent contexts.
- **Zero Dead Archaeology Law:** Active ADRs state ONLY active forces and invariants that constrain the live system today — never obsolete prototype bugs or retired path narratives.
- **Hard Boundary vs. Adjacent Artifacts:** Full unified directory trees live strictly in `ARCHITECTURE.md` (ADRs allow at most a `<= 25`-line local delta snippet); business thesis lives in PRD; verifiable requirements and schemas live in SRS and `docs/spec-graph/`; temporal execution schedules live in `stg-prx-graphs/`.

## 2. Primary Provenance (`[P1]`–`[P9]`)

- **Technology Companies & Engineering Organizations:**
  - **`[P1]` Cognitect / Relevance** — Michael Nygard (2011), *Documenting Architecture Decisions*: lightweight ADR structure with value-neutral context, active-voice decisions, and explicit consequences.
  - **`[P2]` Amazon / AWS** — *AWS Prescriptive Guidance: Architectural Decision Records* (2022) & Type 1 vs. Type 2 decision triage: lifecycle transitions (`proposed` -> `active` -> `superseded`) and immutable supersession history.
  - **`[P3]` Thoughtworks** — Mark Richards & Neal Ford (2020), *Fundamentals of Software Architecture*, & Neal Ford et al. (2nd ed., 2023), *Building Evolutionary Architectures*: five significance axes (structure, NFRs, dependencies, interfaces, construction techniques) and automated Fitness Function confirmation.
  - **`[P4]` Google** — Malte Ubl (*Design Docs at Google*) & Titus Winters et al. (2020), *Software Engineering at Google*: explicit Alternatives Considered captured while reversal is still cheap.
  - **`[P5]` Stripe** — Stripe Engineering (*How Stripe Builds Software*): Named Decision Maker, explicit review windows, and mandatory Rollback / Reversal Path.
- **Academia & International Standards:**
  - **`[P6]` University of Stuttgart / OST** — Oliver Kopp, Olaf Zimmermann et al. (Release `4.0.0`, 2024), *MADR*: Decision Drivers, Considered Options with Pros/Cons, and Confirmation clause.
  - **`[P7]` IBM / OST / University of Vienna** — Uwe Zdun, Rafael Capilla, Huy Tran & Olaf Zimmermann (2013), *Sustainable Architectural Design Decisions* (`IEEE Software`), & Olaf Zimmermann (2020), *Y-Statements*: one-sentence Y-Statement compression and Review Trigger.
  - **`[P8]` ISO / IEC / IEEE** — *ISO/IEC/IEEE 42010:2022*: Architecture Rationale linking stakeholder concerns to structural choices.
  - **`[P9]` IETF** — Scott Bradner (1997) & Barry Leiba (2017), *RFC 2119 / RFC 8174*: normative keyword precision.

## 3. Fail-Closed Authoring Pipeline (Gates 0 to 3)

1. **Gate 0 — Atomicity & Architectural Significance Triage (`[P2, P3]`):** Verify the record isolates **one** decision affecting at least one Richards & Ford significance axis AND carrying high reversal cost (Type 1 or heavy Type 2). Split multi-decision proposals into separate nodes before drafting.
2. **Gate 1 — Value-Neutral Context, Epistemic Tagging & Anti-Archaeology Filter (`[P1, P7]`):** State active constraints neutrally without telegraphing the winner; tag `[OBSERVED]` facts versus `[AUTHORIAL]` hypotheses; strip dead prototype history.
3. **Gate 2 — Competing Options, $H_0$ Defeat & Y-Statement Compression (`[P4, P6, P7]`):** Evaluate the null hypothesis $H_0$ ("keep status quo / do nothing") alongside at least two genuine options without strawmanning. Compress the winning trade-off into a single Y-Statement explicitly declaring accepted downsides (`accepting that ...`).
4. **Gate 3 — Confirmation, Security Hook, Reversal Path & Causal Linking (`[P2, P3, P5, P7]`):** Bind the decision to an automated Confirmation mechanism, a Security Surface Delta ($\Delta\Sigma$) declaration, a concrete Rollback / Reversal Path, a Named Decision Maker, an objective Review Trigger, and verify zero silent contradictions against active sibling ADRs.

## 4. Canonical Anatomy of an ADR (7 Mandatory Sections)

Target 45–120 lines (hard cap 160 lines), Zero-Table flat bold-labeled lists:

1. **Y-Statement Executive Summary (`[P7]`):** Single compressed sentence covering context, concern, chosen option, neglected options, primary benefit, and primary accepted downside.
2. **Context & Decision Drivers (`[P1, P6, P8]`):** Value-neutral active forces (`[OBSERVED]` / `[AUTHORIAL]`), 2–4 ranked drivers, Decision Class (`type_1_irreversible` or `type_2_high_cost`), and single Named Decision Maker.
3. **Considered Options & Null Hypothesis Defeat (`[P4, P6]`):** $H_0$ status quo baseline plus `>= 2` rival options, each with honest *Good, because...* and *Bad, because...* arguments.
4. **Decision Outcome & Optional Topological Delta (`[P1, P6]`):** Full-sentence active-voice decision ("We adopt...") naming the tie-breaking driver, plus an optional `<= 25`-line local delta tree snippet (never the full system tree).
5. **Consequences, Negative Limits & Security Surface Delta (`[P1, P6]`):** Positive gains, mandatory negative operational costs/limits (Anti-Sunny-Day Law), and explicit Security Surface Delta ($\Delta\Sigma$ or `N/A — No Trust Boundary Delta`).
6. **Confirmation, Reversal Path & Review Trigger (`[P3, P5, P7]`):** Automated fitness check/CI gate, concrete rollback steps, and objective re-evaluation trigger.
7. **Causal Graph Links (`[P2, P8]`):** `supersedes` / `superseded_by` references and links to governed `ARCHITECTURE.md` and `docs/spec-graph/` nodes.

## 5. Verification Split, Negative Limits & Blocking Anti-Patterns

- **0-Token Mechanical Checks:** Line-1 `# H1`, Zero-Table, strict English, zero `TBD`/`TODO` stubs, valid flat-YAML footer Backmatter (`node_type: adr`, `layer: infometria`), fenced tree blocks `<= 25` lines, and valid links.
- **Clean-Context Read-Only Critic Checks:** Single-decision atomicity, absence of dead archaeology, neutral context, non-strawman alternatives, honest negative limits, complete security surface delta, enforceable confirmation sensor, and zero silent contradictions against active sibling ADRs.
- **Negative Operational Limits:** Writing ADRs for trivial reversible Type 2 choices causes documentation fatigue, whereas failing to seal superseded decisions creates split-brain architecture guidance.
- **Blocking Anti-Patterns (`FAIL_SPEC`):** God-ADR monolith; full-tree contamination (`> 25` lines); dead archaeology pollution; loaded context or strawman options; sunny-day consequences omitting negative costs or security delta; silent contradiction between two active ADRs; missing confirmation sensor or review trigger.


- **External Epistemic Audit & Concrete Handoff Grounding:** When an external epistemic verifier (such as Uranus `Gate A -> Gate B -> Gate C` with `>= 5` distinct canonical organizations and cryptographic `sha256_body`/`pack_digest`) is active in the harness, pass Gate C (`verdict: pass`) before sealing and verify byte-identical SHA-256 on disk. In every handoff summary, explain concretely *how* each cited methodology shaped the artifact and which anti-pattern it blocked (never emit a bare acronym list).
- **Heading Hygiene for Automated Evaluators:** Use `Context & Drivers` (not `Context & Decision Drivers`) for Section 2 so automated `Decision` section extractors target Section 4 (`We will adopt...`) cleanly without passive-voice false negatives.

<!-- meta:start -->
```yaml
id: GALDRA-INF-ADR-SKILL
title: "ADR Protocol Skill — Causal Architecture Decision Records"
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
