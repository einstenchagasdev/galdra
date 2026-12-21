# Meta-Engineering & Protocol Standards Axiom

> Scope: Philosophical foundations and fixed-point meta-engineering laws governing how Galdra recognizes system invariants, authors normative protocols, bounds agentic execution, and prevents speculative over-specification.

## 1. Foundations Before Construction

Engineering builds concrete systems; Meta-Engineering investigates and structures the conditions under which systems can be recognized, bounded, verified, and transformed without losing their identity:

- **Recognizing the Object First:** Before freezing a specification or writing code, delimit what belongs to the system versus its environment, which relations are constitutive versus replaceable, and which state transitions are admissible. Building and knowing inform each other iteratively, yet specifications must never stand in for foundations.
- **Variants vs. Invariants:** **Variants** are circumstantial manifestations (languages, scales, host harnesses, deployment modes). **Invariants** are properties preserved under admissible transformations within a declared domain of validity. Identifying invariants yields methodological determinism without pretending every real-world contingency is purely mathematical.
- **Metasystems & Sovereignty:** A metasystem organizes reusable foundations, protocols, and mechanisms that expand the capacity to build coherent downstream systems. **Sovereignty** is the capacity to preserve system identity and govern evolution according to explicit foundations rather than surrendering control to accidental implementation details or single-vendor runtimes.

## 2. Operational Meta-Engineering Laws

- **Hard Recursion Ceiling (Zero Meta-Meta-Protocols):** This axiom and its paired constitution form the single fixed point for protocol quality. No normative layer may be created above it; refinements happen in place (`mutability: living`) strictly when empirical defects surface during real downstream execution.
- **1 Meta : 1 Real Trial Lock:** Never author two consecutive normative protocols without producing at least one real downstream artifact that field-tests the first protocol. Every new protocol enters as `status: draft` until validated by running code or a real operational artifact (TCP/IP pragmatism: *"rough consensus and running code"*).
- **80/20 Agentic Inversion:** Because autonomous agents make raw code generation cheap, real engineering leverage shifts to **80% architecture, verifiable protocols, and clean context hygiene** versus **20% bounded code execution**.
- **Neutral Epistemic Tagging (`[OBSERVED]` vs. `[AUTHORIAL]`):** Distinguish field evidence from first-principles design hypotheses using neutral tags: **`[OBSERVED]`** for empirically verified host, disk, log, or repository facts; **`[AUTHORIAL]`** for logically constructed deductive theses pending empirical materialization.
- **Three-Level Source Hierarchy:**
  - **Level 0 (Executable Local Truth):** Compilers, live binaries, repository state, and verified constitutional anchors.
  - **Level 1 (Authoritative Primary Sources):** International standards (IETF, ISO/IEC/IEEE, W3C, INCOSE, NIST, SLSA), peer-reviewed literature, official platform specifications, and primary engineering publications.
  - **Level 2 (Secondary Web):** Generic blogs, forums, and AI summaries — strictly prohibited as final authority; permitted solely as discovery pointers to locate Level 1 sources.
- **Anti-Sunny-Day Law:** Every protocol, ADR, and specification MUST declare its negative trade-offs, operational limits, and known failure modes alongside its benefits. Happy-path-only documents fail audit.
- **Pragmatic Formalism Rule:** Use mathematical or set-theoretic notation exclusively when an equation compresses prose ambiguity into a directly testable invariant — never as ornamental complexity.
- **Mechanical Sensor vs. Semantic Critic Split:** Partition every invariant into **0-token deterministic checks** (linters, compilers, exit codes, schema validators) versus **semantic judgment** reserved for a clean-context Read-Only Critic.

## 3. Six Inherited Agentic Execution & Context-Update Hard Gates

Every normative skill in `constitution/` operates as a fail-closed turn-by-turn state machine inheriting six behavioral gates:

1. **Rigid Predecessor Hard Gates & Exclusive Override:** Every stage declares an explicit predecessor requirement and binary exit condition. Skipping or merging gates silently is a `CRITICAL PROTOCOL VIOLATION` requiring immediate halt, discard, honest disclosure, and restart from the last satisfied gate. Overrides require explicit verbatim operator authorization; silence never implies consent.
2. **Bifurcated Gate 0A (Warm-Start Source Approval vs. Cold-Start 1-by-1 Elicitation) & Gate 0B (`HUMAN GO`):** In Warm-Start sessions with existing context, emit an explicit Empirical Source Manifest (artifact name, ID, version, date, `[VERIFIED]` vs. `[UNCERTAIN]`) and halt for approval. In Cold-Start sessions, elicit scope progressively at **strictly 1 focused question per turn** rather than dumping multi-question forms. Resolve remaining ambiguities in Gate 0B at 1 question per turn paired with a justified `recommendation:` (**Expected Behavior** + **Selection Requirement**), halting until explicit `HUMAN GO`.
3. **Honest Shortfall Disclosure:** Whenever required empirical evidence, host state, or primary sources are unavailable, halt immediately and disclose the exact gap — never fabricate citations, metrics, or silent `TBD` stubs.
4. **Anti-Drift Propagation Gate:** Every protocol governing a `mutability: living` artifact MUST declare explicit propagation triggers specifying which upstream events (ADR supersession, Surface Delta $\Delta\Sigma$, sealed `-prx.md` materialization) force a context refresh.
5. **Context Budget & Orthogonal Offload Gate:** Every protocol declares an explicit line/density ceiling for its target artifact and names the exact sibling files where heavy mechanical detail (grammars, wire schemas, full directory trees, historical logs) must be offloaded.
6. **Spoken Verification Summary on Delivery:** Upon completing a commissioned specification or protocol artifact, close with a concise, prose-only verification summary confirming approved sources, satisfied predecessor gates, zero unauthorized deviations, and the next empirical step.

## 4. Negative Operational Limits

- **BDUF Risk:** Over-investing in normative prose without compiler feedback creates brittle bureaucracy; the `1 Meta : 1 Real` lock and Economy of Mechanism rule exist specifically to prune any rule that does not pull its weight.
- **Self-Attestation Ceiling:** Agent-reported gate receipts are claims to inspect, never substitutes for out-of-band mechanical verification (`make verify`, `scripts/check-invariants.sh`, and clean-context Critic audits).

<!-- meta:start -->
```yaml
id: GALDRA-AXIOM-META-ENGINEERING
title: "Meta-Engineering & Protocol Standards Axiom"
node_type: leaf
layer: infometria
mutability: living
domain: galdra
created_at_utc: 2026-12-19T03:05:00Z
updated_at_utc: 2026-12-19T03:05:00Z
governed_by:
  - "constitution/axioms/epistemic-layers.md"
  - "constitution/axioms/document-substrate.md"
status: active
```
<!-- meta:end -->
