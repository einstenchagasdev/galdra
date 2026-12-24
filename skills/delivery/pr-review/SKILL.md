---
name: delivery-pr-review
description: >-
  Presents and audits Pull Requests, branch diffs, and pre-merge previews using
  galdra pr review with a Three-Layer Epistemic Identity Card, unabbreviated
  <=52-column anchor trees, zero-indent Adaptive Bimodal Leaf Diff cards, and
  micro-style ANSI or Sonda A/B chat formatting. Use when the user asks to
  review, preview, inspect, or present an existing or latest PR (English or
  Portuguese: pr review, preview pr, ultimo pr, pr aberto, apresentar pr). Do
  not activate when authoring commit messages or configuring Git hooks
  (delegate those to delivery-pr-and-dag).
---

# Delivery PR Review Skill — Three-Layer Epistemic Cards & Adaptive Leaf Diffs

> Scope: Canonical presentation and inspection skill for Pull Request reviews, revision-to-revision range diffs, and pre-`alakazam` human approval handoffs across Galdra and Output A repositories.

## Skill Binding

```yaml
trigger: "Reviewing, previewing, inspecting, or presenting a Pull Request or branch diff (pr review, preview pr, ultimo pr, pr aberto, apresentar pr, galdra pr review)"
galdra_primitives:
  - "galdra pr review"
  - "galdra pr preview"
  - "galdra audit"
  - "galdra ci"
cognitive_scope: "Staff Code Reviewer — maximize human reviewer comprehension per screen column with zero-noise AST/section leaf diffs, explicit epistemic separation, and mobile-safe Termux typography"
exit_gate: "Output passes scripts/galdra-pr-review-hook.py Stop invariants (zero tree abbreviation, <=56-col hard tree cap / <=52-col target, zero Markdown tables, <=5L literal diff hunks, zero unreplaced [SYNTHESIS REQUIRED] placeholders)"
