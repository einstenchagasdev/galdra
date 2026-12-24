# Unabbreviated Blast-Radius Trees, .c vs. .d Operation Purity, and Grandchild Subbranch DAG

> Upward: `ARCHITECTURE.md` · Scope: normative Git hook, review integrity, and 3-generation branching contract enforcing zero tree abbreviation (`.githooks/tree-no-abbrev.sh`, `err_tree_abbreviated`), strict `.c` (modification) vs. `.d` (addition) commit separation (`err_operation_purity_violation`), and Grandparent (`main`) -> Parent (PR branch) -> Grandchild (`sub/<parent>/<c|d>/<coord>-<slug>`) subbranch lineage.

- **Status:** Accepted
- **Date:** 2026-12-24
- **Decision Class:** Class 2 (Reversible Governance & Git Hook Enforcement Contract)
- **Named Decision Maker:** Staff Systems Architect (`einstenchagasdev`)
- **Authority:** Human Sovereign Signatory (`docs/axioms-graph/separation-of-powers.md`)

## Y-Statement Executive Summary

In the context of human-sovereign Pull Request review and multi-commit PR accumulation across Galdra and child repositories, facing abbreviated Blast-Radius Trees (`{a,b}`, `(10 files)`, `...`) that hide individual modified files and mixed commits that blur modification (`.c`) versus addition (`.d`) intent on flat branches, we decided for **a Mechanical Zero-Abbreviation Tree Hook (`.githooks/tree-no-abbrev.sh`), Strict `.c` Modification vs. `.d` Addition Operation Purity, and a 3-Generation Grandchild Subbranch DAG (`sub/<parent>/<c|d>/<coord>-<slug>`)** and neglected both prose-only tree completeness reminders ($H_0$) and flat single-branch commit histories without operation typing, to guarantee 100% file-level audit visibility and crystal-clear Git DAG lineage, accepting slightly longer unabbreviated trees and explicit subbranch creation per `.c`/`.d` slice.

## Context & Drivers

- `[OBSERVED]` Abbreviating ASCII Blast-Radius Trees with brace globs (`docs/{a,b}.md`), wildcards (`skills/*`), ellipsis (`├── ...`), or aggregated counts (`(10 arquivos)`) conceals exact changed paths from the human reviewer prior to `alakazam` approval.
- `[OBSERVED]` Mixing net-new production Go modules (`[A]`) with surgical defect modifications (`[M]`) inside the same untyped commit obscures whether a change expands system surface (`.d` addition) or contracts a defect on existing behavior (`.c` modification).
- `[OBSERVED]` Git stores branch refs hierarchically under `.git/refs/heads/`, meaning a grandchild branch cannot reuse an existing branch path prefix (`release/1.2/d/...` collides with file `release/1.2`); encoding the parent in `sub/<parent-slug>/<c|d>/<coord>-<slug>` preserves POSIX Git portability while explicitly modeling Grandparent (`main`) -> Parent (`release/1.2`) -> Grandchild (`sub/release-1.2/{c,d}/...`).
- **Ranked Drivers:** (1) Zero hidden files in any Blast-Radius Tree or commit inventory; (2) Mechanical separation between `.c` modification operations and `.d` addition operations; (3) Explicit 3-generation Git DAG lineage without Git ref-path collisions.

## Considered Options & Null Hypothesis Defeat

- **H0 (Status Quo — Prose Tree Completeness Guidance + Flat PR Branches):** Good: zero hook maintenance. Bad: agents repeatedly collapse large trees into `{a,b}` or `(10 files)` summaries and mix additions with modifications on flat branches. Defeated by auditability and operation-purity requirements.
- **Option 1 (PR-Branch Prefix Naming `release/1.2/d/...`):** Good: visually mimics nested folders. Bad: fails natively in Git's files ref backend because `refs/heads/release/1.2` cannot simultaneously be a file and a directory.
- **Option 2 (Chosen — Installed `.githooks/tree-no-abbrev.sh` + Hardened `.githooks/commit-msg` + Go `ValidateUnabbreviatedTree` / `ValidateSubbranchTopology` / `ValidateCommitOperationPurity` + `sub/<parent>/<c|d>/<coord>-<slug>`):** Good: distributed atomically by `scripts/install.sh --install-hooks`, fails closed (`exit 2`) on any tree abbreviation, missing `.c`/`.d` coordinate/operation, or new production `.go` file on a `.c` modification subbranch, and renders a clean `--no-ff` diamond DAG under `release/*`. Bad: requires explicit subbranch creation and unabbreviated file lists even on multi-file doc repairs.

## Decision Outcome & Optional Topological Delta

We will adopt **Zero-Abbreviation Blast-Radius Trees, `.c` vs. `.d` Operation Purity, and the Grandchild Subbranch DAG** across `.githooks/`, `scripts/install.sh`, `internal/pr`, `internal/guard`, and delivery/branching skills. Every Galdra-governed repository installing hooks via `scripts/install.sh --install-hooks` receives `.githooks/tree-no-abbrev.sh` invoked by `.githooks/commit-msg`. Every non-merge commit MUST declare its `.c` (`a.b.c`) or `.d` (`a.b.c.d`) coordinate and `Operation: modification (.c)` or `Operation: addition (.d)`, develop on a grandchild subbranch `sub/<parent-slug>/<c|d>/<coord>-<slug>` descending from its PR parent branch, and list 100% of changed files unabbreviated.

```text
galdra/
├── .githooks/
│   ├── tree-no-abbrev.sh          # [A] Zero-dep POSIX hook blocking tree abbreviations (exit 2)
│   └── commit-msg                 # [M] Enforces .c/.d coordinate, Operation:, and tree-no-abbrev.sh
├── scripts/install.sh             # [M] --install-hooks distributes commit-msg + tree-no-abbrev.sh
├── internal/pr/tree.go            # [M] ValidateUnabbreviatedTree + CountOperations ([A] vs [M/D/R])
└── internal/guard/fsm.go          # [M] ValidateSubbranchTopology + ValidateCommitOperationPurity
```

## Consequences, Negative Limits & Security Surface Delta

- **Positive:** Eliminates silent file hiding via tree collapse; gives every commit an unambiguous modification (`.c`) or addition (`.d`) contract; produces an auditable 3-generation Git DAG (`main` -> PR Parent -> `.c`/`.d` Grandchild).
- **Negative Limits:** Large doc-hygiene commits produce longer unabbreviated trees; `.c` subbranches that legitimately need a new helper file must be reclassified as `.d` addition subbranches.
- **Security Surface Delta:** `Positive Hardening (Anti-Obfuscation Hook + Operation Purity Guard)`. Closes tree-obfuscation vectors at commit and PR review time with zero external dependencies and zero local host-harness mutation.

## Confirmation, Reversal Path & Review Trigger

- **Confirmation:** Verified by `TestValidateUnabbreviatedTreeAndOperationCounts`, `TestSubbranchTopologyAndOperationPurity`, and clean-room Docker Probes 12a/12b/12c (`21/21` probes PASS in `scripts/test-adversarial-docker.sh`).
- **Reversal Path:** Supersede this ADR via signed PR and relax the hook predicates in `.githooks/` and `internal/guard/fsm.go`.
- **Review Trigger:** Re-evaluate if Galdra adopts a native `galdra hooks install` CLI verb superseding `scripts/install.sh --install-hooks` or if false positives exceed `1%` across valid commit messages.

## Causal Graph Links

- **Upward Architecture:** `ARCHITECTURE.md`, `docs/axioms-graph/separation-of-powers.md`
- **Governed Specs & Skills:** `docs/spec-graph/cli-and-errors.md`, `skills/delivery/pr-and-dag/SKILL.md`, `skills/engagement/prx/branching-and-release-gates/SKILL.md`, `AGENTS.md`
- **Sibling ADRs (zero silent contradiction verified):** Complements `docs/adr-graph/semantic-leaf-diff-and-pr-review-contract.md` and `docs/adr-graph/branch-only-engineering-and-personal-features-isolation.md`.

<!-- meta:start -->
```yaml
id: GALDRA-ADR-UNABBREVIATED-TREE-AND-SUBBRANCH-DAG
title: "Unabbreviated Blast-Radius Trees, .c vs. .d Operation Purity, and Grandchild Subbranch DAG"
node_type: adr
layer: infometria
mutability: living
domain: galdra
created_at_utc: 2026-12-24T13:30:00Z
updated_at_utc: 2026-12-24T13:30:00Z
governed_by:
  - "ARCHITECTURE.md"
  - "docs/axioms-graph/separation-of-powers.md"
  - "docs/adr-graph/semantic-leaf-diff-and-pr-review-contract.md"
status: active
```
<!-- meta:end -->
