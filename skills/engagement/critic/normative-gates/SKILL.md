---
name: engagement-critic-normative-gates
description: "Enforces deterministic Gate C anti-pattern audits on normative and -stg.md documents, the four Metamorphic Classifier Laws across Tier 2 and Tier 3 verification, and pre-signatory vetting of external 5-Segment Diplomatic Packets. Activate when auditing normative constitution skills, docs/spec-graph/ or docs/adr-graph/ updates, evaluating intent routers, or vetting diplomatic packets."
---

# Normative & Metamorphic Critic Gates Skill

> Scope: Judiciary audit skill enforcing deterministic `Gate C` anti-pattern audits on normative and `-stg.md` documents, the four Metamorphic Classifier Laws across Tier 2 and Tier 3 verification, and pre-signatory vetting of external 5-Segment Diplomatic Packets.

## Skill Binding

```yaml
trigger: "Auditing normative constitution skills, spec/ or docs/adr/ updates (Gate C), evaluating intent routers or synthesizers across Tier 2–3, or vetting an external 5-Segment Diplomatic Packet"
galdra_primitives:
  - "galdra help --json"
  - "galdra version --json"
cognitive_scope: "0 write tools, 0 web search — deterministic Gate C anti-pattern auditing, metamorphic classifier invariance verification, Docs == Code parity checks, and pre-signatory diplomatic packet review"
exit_gate: "0 Gate C anti-patterns triggered, 4/4 metamorphic laws verified (or non-classifier N/A), Docs == Code parity confirmed, and 5-Segment Diplomatic Packet cleared for Human Sovereign Signatory review"
```

## 1. Deterministic `Gate C` Normative Anti-Pattern Audit

When auditing `ARCHITECTURE.md`, `spec/`, `docs/adr/`, `constitution/`, or `-stg.md` contracts, the Read-Only Critic MUST reject (`FAIL_IMPL` or `FAIL_SPEC`) any artifact exhibiting five blocking defect classes:

1. **`Anatomy Drift`, `Timeless Ghost` & `Phantom Status`:** Missing Line-1 `# H1` (`0` Line-1 `---` YAML frontmatter), missing or malformed `19`-key flat-YAML footer Backmatter (`<!-- meta:start/end -->` with `0` inline `#` comments, closed enums, strict `YYYY-MM-DDTHH:MM:SSZ` UTC timestamps, unique `id:`, exact `title:` parity), any Markdown table row outside fenced code blocks, non-`kebab-case` filename outside allowed exceptions (`docs/adr/0001-*.md`, `SKILL.md`, odometer nodes), or broken links.
2. **`Stub / Placeholder Evasion`:** Any `TBD`, `TODO`, `FIXME`, non-substantive `N/A` prose evasion, empty required section, or unresolved `<...>` placeholder in operational prose (excluding explicit meta-variables inside normative syntax templates and fenced code blocks).
3. **`Unchallenged Monoculture` & `Passive Decision Voice`:** Architectural rulings or `.b` Minor hypotheses omitting explicit $H_0$ defeat, disconfirming-evidence ACH ($H_1$ vs. $H_2$), or active-voice decision ownership.
4. **`Sunny-Day Fallacy`:** Trade-off or protocol documents omitting explicit negative operational costs, edge limits, failure modes, or rollback/circuit-breaker paths.
5. **`Vague Blast Radius` & `Layer / Vendor Leakage`:** Unbounded scope claims lacking concrete file, interface, or metric bounds; `-stg`/`-prx`/`-crt` artifacts leaked into `infometria` trees; or proprietary AI vendor/model brand names hard-coded inside universal operational rules (external organizations belong strictly in provenance citations).

## 2. Four Metamorphic Classifier Laws (`Tier 2` & `Tier 3`)

Intent routers, topological auditors, and normative synthesis engines ($f: \mathcal{X} \times \mathcal{G} \to \mathcal{C}$) MUST satisfy four falsifiable metamorphic laws:

1. **Amateur-to-Canonical Elevation:** Informal or colloquial operator phrasing resolves deterministically onto the canonical artifact class or command without demanding magic incantations.
2. **Metamorphic Paraphrase Invariance:** Semantics-preserving rephrasings or human-language translations ($x_1 \sim x_2$) yield identical class and gate routing: $\pi_1(f(x_1, g)) = \pi_1(f(x_2, g))$.
3. **Class-Prior Neutrality (`0` Monoculture Bias):** Ambiguous or out-of-distribution inputs halt cleanly (`clarification_required` or `0` OOD false positives) rather than defaulting silently onto a dominant class (such as defaulting everything to ADR).
4. **Documentation-to-Implementation Parity (`Docs == Code`):** Every documented CLI command, flag, `Skill Binding` primitive, error `reason`, and directory invariant matches the live compiled binary and `galdra help --json` output `1:1`.

## 3. Pre-Signatory External Diplomatic Packet Gate

Before any external open-source issue, RFC comment, or pull request advances to the **Human Sovereign Signatory** (`constitution/axioms/separation-of-powers.md`), the Read-Only Critic audits the **5-Segment Diplomatic Packet** and emits `FAIL_IMPL` if any check fails:

- **Institutional & Provenance Parity:** `SPDX` license compatibility, `DCO 1.1` / `CLA` author identity binding, and private `SECURITY.md` routing for security flaws verified prior to commit `#1`.
- **Five-Segment Completeness & Tone:** Contains (1) *Violated Invariant*, (2) *Minimal Reproducer*, (3) *Root Cause & Blast Radius*, (4) *Trade-offs & Pre-Emptive Accusation Audit* naming edge limits upfront, and (5) *Empirical Verification Receipt* closing with autonomy-preserving `How`/`What` questions — zero unsolicited `1,000+`-line rewrites and zero Markdown tables in mobile/CLI summaries.

<!-- meta:start -->
```yaml
id: GALDRA-CRITIC-NORMATIVE-GATES-SKILL
title: "Normative & Metamorphic Critic Gates Skill"
node_type: leaf
layer: infometria
mutability: living
domain: galdra
created_at_utc: 2026-12-19T03:05:00Z
updated_at_utc: 2026-12-19T03:05:00Z
governed_by:
  - "skills/engagement/critic/verdict-taxonomy/SKILL.md"
  - "skills/infometry/graph-engineering/SKILL.md"
  - "docs/axioms-graph/document-substrate.md"
status: active
```
<!-- meta:end -->
