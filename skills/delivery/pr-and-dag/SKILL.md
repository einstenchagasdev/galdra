---
name: delivery-pr-and-dag
description: >-
  Governs Git commit anatomy, 5-dimension commit messages, .githooks/commit-msg
  enforcement, .c/.d subbranch DAG purity, Pull Request creation templates, DCO
  and SSH signing, and agent handoff provenance. Use when partitioning commits,
  authoring commit messages, opening Pull Requests, or configuring commit hooks
  and PR templates. For presenting, previewing, or reviewing an existing PR,
  delegate to delivery-pr-review.
---

# Delivery PR & Git DAG Evidence Skill — 5-Dimension Staff Showcase

> Scope: Canonical delivery skill governing Git commit anatomy, Pull Request manifests, 1-file-per-commit normative waves, and agent handoff summaries across Galdra and Output A child projects, pairing human/agent guides (`AGENTS.md`, `.github/PULL_REQUEST_TEMPLATE.md`) with mechanical sensors (`.githooks/commit-msg`). For presenting or reviewing an existing PR (Three-Layer Identity Card, `<= 52`-col tree with `[#n]` anchors, and Adaptive Bimodal Leaf Diff cards), delegate to `skills/delivery/pr-review/SKILL.md` (`delivery-pr-review`).

## Skill Binding

```yaml
trigger: "Partitioning commits, authoring commit messages, opening Pull Requests, configuring .githooks/commit-msg or .github/PULL_REQUEST_TEMPLATE.md, or writing agent handoff reports"
galdra_primitives:
  - "galdra ci"
  - "galdra dag check"
  - "galdra pr preview"
  - "galdra pr review"
cognitive_scope: "Staff Delivery Architect — enforce Commit-as-Bisectable-Mechanism and PR-as-Problem-Algorithm-Proof-Manifest with mandatory 5-dimension evidence and concrete methodology grounding; zero decorative acronym lists"
exit_gate: "Every non-merge commit passes .githooks/commit-msg (5 required dimensions + DCO Signed-off-by), SSH Ed25519 signature verifies valid, PR template captures DeltaSigma sec checklist, and agent handoffs explain concretely how each cited methodology shaped the artifact"
