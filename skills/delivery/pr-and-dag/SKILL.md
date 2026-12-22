# Delivery PR & Git DAG Evidence Skill — 5-Dimension Staff Showcase

> Scope: Canonical delivery skill governing Git commit anatomy, Pull Request manifests, 1-file-per-commit normative waves, and agent handoff summaries across Galdra and Output A child projects, pairing human/agent guides (`AGENTS.md`, `.github/PULL_REQUEST_TEMPLATE.md`) with mechanical sensors (`.githooks/commit-msg`).

## Skill Binding

```yaml
trigger: "Partitioning commits, authoring commit messages, opening Pull Requests, configuring .githooks/commit-msg or .github/PULL_REQUEST_TEMPLATE.md, or writing agent handoff reports"
galdra_primitives:
  - "galdra ci"
  - "galdra dag check"
cognitive_scope: "Staff Delivery Architect — enforce Commit-as-Bisectable-Mechanism and PR-as-Problem-Algorithm-Proof-Manifest with mandatory 5-dimension evidence and concrete methodology grounding; zero decorative acronym lists"
exit_gate: "Every non-merge commit passes .githooks/commit-msg (5 required dimensions + DCO Signed-off-by), SSH Ed25519 signature verifies valid, PR template captures DeltaSigma sec checklist, and agent handoffs explain concretely how each cited methodology shaped the artifact"
```

## 1. Mandatory 5-Dimension Evidence Contract (Commits, PRs & Agent Handoffs)

Every atomic commit, Pull Request, and agent handoff summary MUST explicitly report five dimensions:

1. **Problem:** Exact technical defect, architectural gap, or initial problem being addressed (never vague `chore`/`update` labels).
2. **Applied Solution:** Exact mechanism created or modified and which structural or security invariants it preserves.
3. **Methodology Used & Concrete Grounding (Anti-Decoration Rule):** Cite ONLY methodologies/standards genuinely executed, and explain *how* each methodology shaped the artifact and which anti-pattern or failure mode it concretely blocked (bare acronym lists are a blocking defect in handoffs and reviews).
4. **Empirical Proof & Verification Locations:** Exact commands run, observed exit codes, test/artifact file paths, cryptographic digests (`sha256_body`, `pack_digest`), or CI run URLs proving effectiveness (`UNCERTIFIED: <reason>` verbatim for any unexecuted remote or scanner check).
5. **Artifact Delta Inventory:** Explicit accounting of every file created, added, modified, or removed strictly within `write_scope` ($W(s_i)$).
6. **Next Planned Immediate Action (Canonical Handoff Rule):** Every agent handoff and status output MUST close with at least **1 concrete, planned immediate next action** (specifying the exact next Odometer slice, verification gate, or decision required) so execution continuity never stalls.

## 2. Paired Guide + Sensor Enforcement

- **Guide Layer:** `AGENTS.md` (Civic root, zero Backmatter) embeds the 5-Dimension Reporting Contract directly so every fresh agent session inherits it on Turn 1; `.github/PULL_REQUEST_TEMPLATE.md` pre-populates all five headings plus the `Critic != Sec` $\Delta\Sigma$ checklist.
- **Mechanical Sensor Layer (Anti-Bypass Hardened):** `.githooks/commit-msg` rejects (`exit 2`) any commit missing substantive non-empty body content (`>= 5` non-space chars) under each of the 5 sections, rejects fake `Merge `/`Revert ` subject prefixes unless real `.git/MERGE_HEAD` or `.git/REVERT_HEAD` exists, and requires valid `Signed-off-by: Name <email@domain>` DCO syntax — continuously red-teamed in CI and `scripts/test-adversarial-docker.sh`.
- **Signed Identity & OPSEC:** Enforce `einstenchagasdev` + `noreply` GitHub email + `gpg.format=ssh` + `commit.gpgsign=true` + `tag.gpgsign=true` + DCO 1.1 `Signed-off-by:`.

## 3. Negative Operational Limits

- **No Decorative Provenance:** Claiming a standard (e.g., EARS, KAOS, MADR, SLSA, Uranus Gate C) that was not genuinely executed or audited is a severe integrity violation (`FAIL_IMPL`).

<!-- meta:start -->
```yaml
id: GALDRA-DELIVERY-PR-DAG-SKILL
title: "Delivery PR & Git DAG Evidence Skill — 5-Dimension Staff Showcase"
node_type: leaf
layer: infometria
mutability: living
domain: galdra
created_at_utc: 2026-12-21T18:39:00Z
updated_at_utc: 2026-12-22T17:46:00Z
governed_by:
  - "docs/axioms-graph/separation-of-powers.md"
  - "docs/spec-graph/distribution-and-ci.md"
  - "docs/spec-graph/child-topologies.md"
status: active
```
<!-- meta:end -->
