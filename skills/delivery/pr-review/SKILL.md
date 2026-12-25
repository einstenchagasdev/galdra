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
```

## 1. One-Command Discovery & Execution Workflow

1. **Discover & Run Locally (Offline-Safe):** Execute the single canonical inspection command in the target repository:
   ```bash
   galdra pr review --layout=cards --leaf-literal-max=5
   ```
   - Add `--json` for machine inspection (used automatically by `scripts/galdra-pr-review-hook.py` on `PreInvocation`).
   - Add `--base <ref> --head <ref>` to inspect an explicit range, `--range-diff <prev-base>..<prev-head>` for Critic Attempt `#1 -> #2` revision deltas, or `--out <path>` to persist a review artifact.
2. **Pre-Commit Preview Fallback:** When reviewing staged local changes before a branch/PR exists, run `galdra pr preview --staged`, followed by `galdra audit` and `galdra ci` as needed.
3. **Objective Verification Gate:** Verify `galdra pr review` exited `0` (or record `UNCERTIFIED: <reason>` for any unreachable remote GitHub check without blocking local Git inspection).

## 2. Three-Layer Epistemic Presentation Contract

Never emit a bare PR `#N` or URL-only summary. Structure every PR review into three strictly separated epistemic layers:

- **Layer 1 — Change Identity `[EXTRACTED]`:** Source branch, target base, full 40-hex head commit SHA, three-dot merge-base (`base...head`), PR/commit title, and commit authors extracted directly from Git refs.
- **Layer 2 — Problem Resolved `[CONTRACT-DERIVED]`:** One concise sentence stating the technical problem sourced explicitly from the frozen `*-stg.md` Objective (or commit `Problem:` section, citing source path/SHA) and confronted against the actual diff and test suite.
- **Layer 3 — Validation Evidence & Remote Review State `[VERIFIED]` / `[REMOTE]`:** Local test and verifier commands with observed exit codes (framing `0/n` test matrices honestly as tested-sample observations, never universal production guarantees; stating `UNCERTIFIED: <reason>` for unexecuted scanners/remote checks), strictly separated from GitHub remote CI/review fields (`statusCheckRollup`, `reviewDecision`, `mergeStateStatus`).

## 3. Compact Tree (`<= 52` Cols) & Adaptive Bimodal Leaf Diff Cards

- **Unabbreviated Narrow Tree (`<= 52` cols target, `<= 56` cols hard cap):** Render the Blast-Radius Tree inside a fenced `text` block listing every changed file explicitly. Brace globs (`{a,b}`), wildcards (`*`), ellipses (`...`), and aggregated counts (`(N files)`) are strictly forbidden. Never inline prose inside `│` tree rails; tag each changed file or leaf with a short anchor (`[#1]`, `[#2]`) so Termux and narrow terminals never wrap connectors.
- **Zero-Indent Leaf Cards Below the Tree:** Render each `[#n]` leaf card below the tree at column 0 (`[#1] path/to/file.go — Symbol (+Nc/-Mc)`):
  - **Small Leaf (`<= 5L` changed `+`/`-` lines):** Emit the literal `diff` fenced hunk verbatim.
  - **Large Leaf (`> 5L` changed `+`/`-` lines):** Never dump raw multi-line diffs and never leave `[SYNTHESIS REQUIRED]` unreplaced. Write one tight narrative paragraph (2–3 sentences) explaining the structural change, preserved invariants, and blast radius.
- **Zero Markdown Tables:** Markdown (`| col |`) and HTML (`<table>`) tables are strictly prohibited; use prose, trees, and zero-indent `[#n]` cards.

## 4. `micro`-Style ANSI TTY Palette & Chat Sonda A/B Guidance

- **TTY / Terminal Mode (`micro`-style restrained ANSI):** When `galdra pr review --layout=cards` renders to an interactive TTY (and `NO_COLOR` is unset), use restrained semantic highlighting: muted green for `+` additions, muted red for `-` deletions, cyan for `[#n]` anchors and headings, and dim guides for `├──`/`└──` rails; degrade cleanly to plain text on pipes or `NO_COLOR=1`.
- **Chat Sonda A (Visual / Text Mode):** Present in order: (1) Layer 1–3 Identity Card, (2) Compact `<= 52`-col Tree with `[#n]` anchors, (3) Zero-indent Adaptive Leaf Cards, (4) Dual-Track Next Planned Action (`.d` scheduled / `.c` proactive).
- **Chat Sonda B (Voice / Brief Mode):** Lead with cohesive spoken-friendly prose covering Layers 1–3 and the highest-impact semantic leaves first; place the compact ASCII tree and leaf cards strictly after prose so voice/TTS output is never interrupted by box-drawing characters.

## 5. Activation Evals (Positive & Negative Controls)

- **Positive Evals (MUST activate):**
  - `"Run a pr review on this branch before I approve"` -> runs `galdra pr review --layout=cards --leaf-literal-max=5` and renders 3-layer card + `<= 52`-col tree + bimodal leaf cards.
  - `"Pode apresentar o ultimo pr aberto?"` -> activates on Portuguese anchor, replaces any `[SYNTHESIS REQUIRED]` with 1-paragraph prose, passes Stop hook.
- **Negative Evals (MUST NOT activate):**
  - `"Configure .githooks/commit-msg and write a 5-dimension commit message"` -> belongs to `skills/delivery/pr-and-dag/SKILL.md`.
  - `"Fix the nil pointer dereference in internal/diag/diag.go"` -> standard implementation task, not a PR review.

<!-- meta:start -->
```yaml
id: GALDRA-DELIVERY-PR-REVIEW-SKILL
title: "Delivery PR Review Skill — Three-Layer Epistemic Cards & Adaptive Leaf Diffs"
node_type: leaf
layer: infometria
mutability: living
domain: galdra
created_at_utc: 2026-12-24T17:45:00Z
updated_at_utc: 2026-12-24T17:45:00Z
governed_by:
  - "docs/axioms-graph/separation-of-powers.md"
  - "docs/axioms-graph/epistemic-layers.md"
  - "docs/spec-graph/cli-and-errors.md"
  - "docs/adr-graph/semantic-leaf-diff-and-pr-review-contract.md"
  - "docs/adr-graph/unabbreviated-trees-operation-purity-and-subbranch-dag.md"
status: active
```
<!-- meta:end -->
