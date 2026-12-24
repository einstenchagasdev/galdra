# Semantic Leaf Diff, Canonical PR Identity Card, and Offline-Safe PR Review Contract

> Upward: `ARCHITECTURE.md` · Scope: normative review and CLI ergonomics standard formalizing the Canonical PR Identity Card, AST/Section Semantic Leaf Diff (`+Nc/-Mc` per Go declaration or Markdown heading), `galdra pr review` with `git range-diff` and offline-safe `gh` metadata fallback, plus `diag.Error.Hint` and universal `-h`/`--help`.

- **Status:** Accepted
- **Date:** 2026-12-24
- **Decision Class:** Class 2 (Reversible Governance & Read-Only CLI Inspection Standard)
- **Named Decision Maker:** Staff Systems Architect (`einstenchagasdev`)
- **Authority:** Human Sovereign Signatory (`docs/axioms-graph/separation-of-powers.md`)

## Y-Statement Executive Summary

In the context of human-sovereign Pull Request review and CLI diagnostics across `internal/pr`, `internal/cli`, and `internal/diag`, facing bare PR number/URL handoffs and opaque line-level diffs that hide structural blast radius across rebased revisions, we decided for **a Canonical PR Identity Card paired with Go AST / Markdown Section Semantic Leaf Diffs (`+Nc/-Mc`), `galdra pr review` (`git range-diff` + offline-safe `gh`), `diag.Error.Hint`, and universal `-h`/`--help`** and neglected both bare PR URL/line-diff summaries ($H_0$) and external tree-sitter/GitHub-online-only review wrappers, to give reviewers immediate semantic clarity and actionable error recovery with zero third-party dependencies, accepting Go-stdlib AST + Markdown heading parser maintenance inside `internal/pr`.

## Context & Drivers

- `[OBSERVED]` Google's `eng-practices` (CL Author's Guide) establishes that a change description is a permanent public record of intent where vague labels or bare links fail future reviewers.
- `[OBSERVED]` Meta's Phabricator Differential and Sapling (`sl`) stacked-diff workflows, together with Git's native `git range-diff`, demonstrate that comparing revision-to-revision deltas prevents reviewers from re-auditing unchanged hunks after rebases or Critic bounce-backs.
- `[OBSERVED]` Structural diffing tools (Difftastic, SemanticDiff) and enterprise review studies (Google Critique, Microsoft CodeFlow) show that syntax-aware deltas cut cognitive load and rubber-stamping far better than raw line diffs polluted by formatting.
- `[OBSERVED]` Parnas (1972) and Google AIP-193 establish that structured error envelopes need immutable `reason` codes paired with optional actionable hints (`omitempty`) and zero-friction `-h`/`--help` self-discovery (`clig.dev`).
- **Ranked Drivers:** (1) Immediate semantic comprehension before human `alakazam` approval; (2) Zero third-party Go dependencies and full offline resilience; (3) Self-documenting CLI errors (`hint`) and universal `-h`/`--help` parity.

## Considered Options & Null Hypothesis Defeat

- **H0 (Status Quo — Bare PR Number/URL Summaries + Raw `git diff --stat` + Hintless Errors):** Good: zero additional code. Bad: hides which Go functions or Markdown sections actually changed, breaks inter-revision review after rebases, and emits hintless `exit 2` errors without `-h`/`--help`. Defeated by comprehension and usability criteria.
- **Option 1 (External Tree-Sitter / Difftastic + Mandatory Online `gh pr view` Wrapper):** Good: broad language grammar support. Bad: violates Galdra's zero-external-dependency invariant and breaks offline or without `gh` auth.
- **Option 2 (Chosen — Pure-Stdlib Go AST / Markdown Section Leaf Diff + `galdra pr review` with `git range-diff` & Offline-Safe `gh` + `diag.Error.Hint` & Universal `-h`/`--help`):** Good: uses Go stdlib `go/parser`, `go/ast`, and `go/format` (`0` false leaves on `gofmt`/blank-line edits) plus Markdown heading parsing (`+Nc/-Mc` per leaf), renders the Canonical PR Identity Card locally from Git refs with graceful offline fallback, and enforces `P-07` CLI-to-Docs/Skills sync automatically. Bad: native AST leaf extraction covers Go and Markdown while other languages show file-level char deltas.

## Decision Outcome & Optional Topological Delta

We will adopt the **Canonical PR Identity Card, Semantic Leaf Diff, and Self-Documenting CLI Contract** across `internal/pr`, `internal/cli`, and `internal/diag`. Every PR handoff, preview, or review MUST emit a **Three-Layer Epistemic PR Identity Card** (banning bare `#N` or URL-only summaries) strictly distinguishing extracted verifiable facts from contract claims and remote review state: **Layer 1 (Change Identity `[EXTRACTED]`):** source branch, target base, full 40-hex commit SHA, three-dot merge-base SHA (`base...head`), title, and commit authors; **Layer 2 (Problem Resolved `[CONTRACT-DERIVED]`):** one-sentence problem statement extracted from the frozen `*-stg.md` Objective (or explicit commit `Problem:` header, tagged with its source path/SHA) and confronted against the diff and tests rather than invented by agent prose; **Layer 3 (Validation Evidence & Remote Review State `[VERIFIED]`/`[REMOTE]`):** local test/oracle evidence (explicitly distinguishing tested sample counts `0/n` from guaranteed production error rates), Semantic Leaf Diffs (`+Nc/-Mc` with `-M -C` rename/copy detection) strictly as scope detail, and separated GitHub CI/review state (`statusCheckRollup`, `reviewDecision`, `mergeStateStatus`). `galdra pr review` MUST support local Git range inspection, `git range-diff`, `--out <path>`, and offline-safe `gh` metadata fallback. Every `internal/cli` verb MUST honor `-h`/`--help` (`exit 0`), and `diag.Error` MUST expose optional `Hint` (`json:"hint,omitempty"`).

```text
internal/
├── diag/diag.go        # [M] Optional Hint (`json:"hint,omitempty"`) + WithHint
├── cli/cli.go          # [M] Universal -h/--help + register `pr review` + hints
└── pr/
    ├── leafdiff.go     # [A] Go stdlib go/ast + Markdown heading (+Nc/-Mc) leaf diff
    ├── review.go       # [A] Canonical PR Identity Card + git range-diff + offline-safe gh
    └── {preview,tree}.go # [M] Identity Card + semantic leaf rendering in ASCII tree
```

## Consequences, Negative Limits & Security Surface Delta

- **Positive:** Eliminates bare-link PR summaries; exposes exact changed symbols and sections before `alakazam`; accelerates Critic Attempt `#1 -> #2` audits via `git range-diff`; makes every `exit 2` CLI contract error self-guiding.
- **Negative Limits:** Native AST leaf extraction covers `.go` and `.md` files; shell scripts, YAML, and Lean 4 files degrade to file-level char deltas.
- **Security Surface Delta:** `N/A — Read-Only Inspection Surface`. All operations use argv-array `exec.CommandContext` with zero shell interpolation and zero repository mutations.

## Confirmation, Reversal Path & Review Trigger

- **Confirmation:** Verified by `internal/pr/leafdiff_test.go` (including `gofmt`/whitespace zero-noise negative control), `internal/pr/review_test.go`, `internal/cli/cli_test.go` (`TestUniversalHelpFlagsExitZero`, `TestPRReviewFlagsAndContractHints`, `TestCommandToDocsAndSkillsSync`), and `internal/diag/diag_test.go`.
- **Reversal Path:** Supersede this ADR, deregister `pr review`, and revert `internal/pr` to file-level trees (`Hint` uses `omitempty` so removal stays backward-compatible).
- **Review Trigger:** Re-evaluate if `>= 25%` of PR diffs touch non-Go/non-Markdown languages needing custom AST parsers or if `galdra pr review` exceeds `500ms` locally.

## Causal Graph Links

- **Upward Architecture:** `ARCHITECTURE.md`
- **Governed Specs & Skills:** `docs/spec-graph/cli-and-errors.md`, `AGENTS.md`, `skills/delivery/pr-and-dag/SKILL.md`
- **Sibling ADRs (zero silent contradiction verified):** Complements `docs/adr-graph/empirical-pr-bounds-and-mechanical-exceptions.md` and `docs/adr-graph/0002-pr-minimal-dependency-closure-and-blast-radius.md`.

<!-- meta:start -->
```yaml
id: GALDRA-ADR-SEMANTIC-LEAF-DIFF-PR-REVIEW
title: "Semantic Leaf Diff, Canonical PR Identity Card, and Offline-Safe PR Review Contract"
node_type: adr
layer: infometria
mutability: living
domain: galdra
created_at_utc: 2026-12-24T13:05:00Z
updated_at_utc: 2026-12-24T13:05:00Z
governed_by:
  - "ARCHITECTURE.md"
  - "docs/adr-graph/empirical-pr-bounds-and-mechanical-exceptions.md"
  - "docs/spec-graph/cli-and-errors.md"
status: active
```
<!-- meta:end -->
