# Intermediate-Branch CI, FlowFSM Causal Ordering, Bimodal Leaf Diffs, and Isolated Harness Test Profiles

> Upward: `ARCHITECTURE.md` · Scope: normative delivery, verification-pipeline, review-ergonomics, and E2E test-isolation contract formalizing (a) intermediate-branch accumulation with `--no-ff` first-parent bisection monotonicity, (b) the `Q0..Q7` `FlowFSM` with `stg -> dev -> critic -> sec` causal ordering and `O(1)` sovereign `alakazam` promotion, (c) the Adaptive Bimodal Semantic Leaf Diff (`<= 5L` literal hunk vs. `> 5L` synthesis paragraph, `<= 52`-col narrow tree, `NO_COLOR`-compliant ANSI palette), and (d) dedicated secondary harness test profiles (`primary != test-probe`).

- **Status:** Accepted
- **Date:** 2026-12-24
- **Decision Class:** Class 2 (Reversible Delivery Pipeline, Review Ergonomics & E2E Isolation Architecture)
- **Named Decision Maker:** Staff Systems Architect (Galdra Core Maintainer)
- **Authority:** Human Sovereign Signatory (`docs/axioms-graph/separation-of-powers.md`)

## Y-Statement Executive Summary

In the context of multi-slice feature accumulation, continuous CI verification, human-sovereign Pull Request review, and live harness E2E probing across Galdra and child repositories, facing brittle direct-to-`main` integration, opaque flat commit histories that break first-parent bisection, high-cognitive-load raw diffs on narrow terminals, and automated E2E probes exhausting the operator's primary 5-hour interactive token quota window, we decided for **Intermediate-Branch Accumulation (`main <=_git B`) with `--no-ff` First-Parent Bisection Monotonicity, the `Q0..Q7` `FlowFSM` (`stg -> dev -> critic -> sec`) with Continuous Intermediate CI and `O(1)` `alakazam` Promotion, Adaptive Bimodal Semantic Leaf Diffs (`<= 5L` literal vs. `> 5L` synthesis, `<= 52`-col tree, `NO_COLOR`-safe ANSI), and Dedicated Secondary Harness Test Profiles (`primary != test-probe`)** and neglected both direct linear `main` integration ($H_0$) and uniform raw-diff / single-profile E2E execution, to achieve deterministic bisection, zero-wait sovereign promotion, low-friction review comprehension, and zero primary-quota starvation, accepting explicit intermediate branch orchestration and secondary profile provisioning.

## Context & Drivers

- `[EMPIRICAL]` Git's Merkle DAG guarantees that applying a sequence of slices $S_1, \dots, S_k$ onto an intermediate PR branch $B$ descending from `main` ($main \le_{\text{git}} B$) produces the exact same root tree hash $T(B)$ whether merged linearly or via `--no-ff` grandchild merges; however, Git's official bisection contract (`git-scm.com`, `git-bisect(1)`) demonstrates that `git bisect --first-parent` can jump cleanly across atomic slice boundaries only when `--no-ff` merge commits preserve first-parent Tier-1 monotonicity ($\forall c \in \text{FirstParents}(B),\ \text{Tier1}(c) = \text{PASS}$) and causal completeness via second-parent lineage.
- `[EMPIRICAL]` Martin Fowler's Continuous Integration model and GitHub Merge Queue documentation establish that running heavy, slow verification suites continuously on an integration branch prior to final mainline merge eliminates merge-time verification bottlenecks and prevents broken commits from ever landing on protected `main`.
- `[EMPIRICAL]` Sadowski et al. (*Tricorder: Building a Program Analysis Ecosystem*, ICSE 2015) and Baum & Bacchelli (ICSE/FSE code-review cognitive-load studies) establish that review comprehension improves when diffs minimize noise, present small hunks directly in context, and compress larger structural changes into ordered semantic summaries rather than forcing reviewers to parse sprawling line-by-line patches.
- `[OBSERVED]` `no-color.org` and `clig.dev` establish that terminal tools must degrade ANSI styling cleanly whenever `NO_COLOR` is set or stdout is non-TTY, while narrow terminal and mobile SSH viewports (`<= 52` columns) suffer severe tree-wrapping corruption unless path trees remain narrow and leaf details render as zero-indent cards.
- `[OBSERVED]` Running live `agy` / `tmux` E2E verification probes against the human operator's primary harness profile drains the primary rolling 5-hour interactive token quota window and risks contaminating primary interactive session state.
- **Ranked Drivers:** (1) Mathematically sound, `git bisect --first-parent`-safe intermediate accumulation with `O(1)` sovereign promotion to `main`; (2) Strict causal separation of `stg -> dev -> critic -> sec` under a two-tier sovereignty boundary; (3) Rapid, narrow-viewport-safe semantic PR comprehension; (4) Complete quota and state isolation for automated E2E harness probes.

## Considered Options & Null Hypothesis Defeat

- **H0 (Status Quo — Linear Commits Directly Toward `main`, Ad-Hoc CI-at-Merge, Uniform Raw Diffs, Single Primary Harness Profile):** Good: zero extra branch or profile management. Bad: breaks `git bisect --first-parent` across multi-commit slices, stalls human `alakazam` promotion behind slow CI runs, overwhelms narrow-viewport reviewers with unwrapped raw diffs, and starves the operator's primary 5-hour token quota during automated E2E runs. Defeated on bisection soundness, promotion latency, comprehension, and quota isolation.
- **Option 1 (Squash-Only PR Merges + Post-Merge CI + Always-Summarized LLM Diffs + Shared Profile with Rate-Limit Sleeps):** Good: visually short `main` log. Bad: destroys grandchild `.c`/`.d` causal lineage, introduces post-merge mainline breakage windows, hides exact edits on tiny `<= 5L` hunks behind lossy prose, and still burns the primary operator quota window.
- **Option 2 (Chosen — Intermediate-Branch `--no-ff` Accumulation + `Q0..Q7` `FlowFSM` + Continuous Intermediate CI / `O(1)` `alakazam` Promotion + Adaptive Bimodal Leaf Diff + Dedicated Secondary Test Profile `primary != test-probe`):** Good: preserves identical final tree snapshot $T(B)$ while strictly dominating linear history on `git bisect --first-parent`; executes heavy CI asynchronously on `release/*` or `pr/*` so `alakazam` promotion to `main` is `O(1)`; renders literal hunks for `<= 5L` leaves and concise synthesis paragraphs for `> 5L` leaves inside a `<= 52`-col tree + zero-indent card layout honoring `NO_COLOR`; isolates live `agy`/`tmux` E2E probes onto `~/.agy-profiles/<secondary-slot>` with zero primary quota burn. Bad: requires maintaining a secondary harness profile and `--no-ff` merge discipline.

## Decision Outcome & Optional Topological Delta

We adopt four tightly coupled invariants across Galdra's delivery pipeline, review CLI, and E2E verification harness:

1. **Intermediate-Branch Accumulation & First-Parent Bisection Monotonicity:** All multi-slice work accumulates on an intermediate PR branch $B \in \{\text{release/*}, \text{pr/*}\}$ satisfying $main \le_{\text{git}} B$. Each `.c` or `.d` grandchild slice merges into $B$ via `--no-ff` only after passing local Tier-1 (`galdra ci`), guaranteeing identical tree snapshot equivalence ($T_{\text{no-ff}}(B) = T_{\text{linear}}(B)$) while strictly dominating linear history under `git bisect --first-parent` (every first-parent node on $B$ is green and causally complete).
2. **End-to-End `FlowFSM` (`Q0..Q7`), Causal Order `stg -> dev -> critic -> sec`, & Two-Tier Sovereignty Boundary:**
   - `Q0Captured` -> `Q1Classified`: Capture raw backlog item (`PENDENCES.md`) and partition via $\tau(\Delta)$ into `Major (a.)`, `Minor (.b)`, `Patch (.c modification)`, or `Dev (.d addition)`.
   - `Q1Classified` -> `Q2Refracted`: Compile the problem into frozen `*-stg.md` contracts (`<= 10` semantic files, `<= 400` SLOC) ordered topologically by DAG and Smith-Reinertsen $\Phi(x)$.
   - `Q2Refracted` -> `Q3ExecutingGrandchild`: Execute each typed `.c`/`.d` grandchild slice enforcing strict causal order `stg -> dev -> critic -> sec`, operation purity (`.c` adds `0` net-new production `.go` files), local Tier-1, Read-Only Critic `PASS` (`*-prx.md` sealed to `stg_sha256`), and independent `sec` ($\Delta\Sigma$) audit.
   - `Q3ExecutingGrandchild` -> `Q4IntermediateConverged`: Integrate sealed grandchildren via `--no-ff -S` onto the intermediate PR branch $B$ (`release/*` or `pr/*`, preserving $main \le_{\text{git}} B$).
   - `Q4IntermediateConverged` -> `Q5CIGreenIntermediate`: Run continuous heavy CI/CD on $B$ (`Verify`, `Security Gate`, simulated `GITHUB_HEAD_REF` local parity, Docker probes, Lean 4 proofs) binding green status to `ciSha == headSha` (any new commit invalidates `Q6 -> Q4`).
   - `Q5CIGreenIntermediate` -> `Q6ReadyForAlakazam`: Verify `delivery-pr-review` presentation (3-Layer Epistemic Identity Card + unabbreviated `<= 52`-col tree + bimodal leaf cards) with green remote CI bound to `HEAD`.
   - `Q6ReadyForAlakazam` -> `Q7CanonicalMain`: Execute instant `O(1)` atomic promotion (`0` extra remediation hops) upon explicit Human Sovereign `alakazam`.
   - **Two-Tier Sovereignty Boundary:** Tier-A (bounded autonomous iteration across `Q1..Q5` on intermediate branches `release/*`, `pr/*`, `sub/*`) is strictly separated from Tier-B (human-sovereign `Q6 -> Q7` authorization required for `git push` of public PR promotion, `gh pr create`/`merge`, and signed `v<a.b.c>` releases on `main`).
3. **Adaptive Bimodal Semantic Leaf Diff & Narrow-Viewport ANSI Ergonomics:** `galdra pr preview` and `galdra pr review` MUST keep the primary Blast-Radius Tree within `<= 52` columns and render leaf details as zero-indent cards below the tree. Leaves with `<= 5L` changed lines emit their literal compact hunk verbatim; leaves with `> 5L` changed lines emit a 1–2 sentence semantic synthesis paragraph plus `+Nc/-Mc` symbol/section delta. Terminal output uses a `micro`-style ANSI semantic type palette (`[A]` green, `[M]` yellow/amber, `[D]` red, `[R]` cyan, symbol headers bold) and strictly disables ANSI escape codes when `NO_COLOR` is set or stdout is non-TTY (`no-color.org`, `clig.dev`).
4. **Dedicated Secondary Harness Test Profiles (`primary != test-probe`):** All automated live `agy` / `tmux` E2E verification suites MUST execute against a dedicated secondary harness profile slot (e.g., `~/.agy-profiles/<secondary-slot>`) isolated from the human operator's primary interactive profile (`primary != test-probe`). Probes MUST fail closed if invoked against the primary profile slot, preserving 100% of the operator's primary 5-hour interactive token quota window and session state.

```text
galdra/
├── docs/adr-graph/
│   └── intermediate-branch-ci-flow-fsm-and-isolated-test-profiles.md # [A] This ADR
├── internal/
│   ├── diag/diag.go            # [M] ReasonZoneViolation (err_zone_violation)
│   ├── guard/backmatter.go     # [M] Fail-closed skill.missing_frontmatter guard
│   ├── pr/color.go             # [A] clig.dev + no-color.org ANSI semantic type palette
│   ├── pr/leafdiff.go          # [M] <=5L literal vs >5L synthesis bimodal leaf diff
│   └── pr/tree.go              # [M] <=52-col compact indexed tree + zero-indent cards
└── scripts/                    # [M] Secondary-slot profile guard for live E2E probes
```

## Consequences, Negative Limits & Security Surface Delta

- **Positive:** Guarantees `git bisect --first-parent` lands exclusively on Tier-1-certified slice boundaries; decouples slow heavy CI from human `alakazam` merge latency (`O(1)` mainline promotion); eliminates destructive tree wrapping on narrow terminals while giving instant literal fidelity on `<= 5L` edits; completely shields the human operator's primary 5-hour token quota from automated E2E runs.
- **Negative Limits:** Maintaining `--no-ff` merge commits increases total commit count on intermediate branches; `> 5L` synthesis paragraphs still require expanding the raw diff when auditing subtle control-flow edge cases; operators running live E2E tests must provision a secondary harness profile slot.
- **Security Surface Delta:** `Positive Hardening (Two-Tier Sovereignty Boundary + Isolated E2E Test Profile + Fail-Closed Skill Frontmatter)`. Prevents unreviewed mainline promotion, eliminates cross-profile session/token contamination during live E2E tests, and enforces fail-closed Progressive Disclosure metadata across all governed skills.

## Confirmation, Reversal Path & Review Trigger

- **Confirmation:** Verified by `go test -race ./internal/guard ./internal/pr ./internal/diag`, `go run ./cmd/galdra audit . --json` (`0` violations), clean-room Docker adversarial probes (`scripts/test-adversarial-docker.sh`), and live secondary-profile `tmux` E2E smoke runs confirming zero token draw on the primary profile.
- **Reversal Path:** Supersede this ADR via signed PR; relax `--no-ff` or bimodal leaf-diff thresholds in `internal/pr/` and `internal/guard/`, or restore single-profile E2E execution if harness quota isolation becomes native at the runtime layer.
- **Review Trigger:** Re-evaluate if GitHub native Merge Queue replaces intermediate `release/*` accumulation for Galdra, if reviewer feedback shows the `5L` bimodal threshold causes excessive hunk expansion (`> 20%` of reviews), or if harness runtimes provide per-invocation ephemeral quota pools.

## Causal Graph Links

- **Upward Architecture:** `ARCHITECTURE.md`, `docs/axioms-graph/separation-of-powers.md`
- **Governed Specs & Skills:** `docs/spec-graph/cli-and-errors.md`, `docs/spec-graph/distribution-and-ci.md`, `skills/delivery/ci/SKILL.md`, `skills/delivery/pr-and-dag/SKILL.md`, `skills/engagement/prx/branching-and-release-gates/SKILL.md`, `AGENTS.md`
- **Sibling ADRs (zero silent contradiction verified):** Extends `docs/adr-graph/semantic-leaf-diff-and-pr-review-contract.md`, `docs/adr-graph/unabbreviated-trees-operation-purity-and-subbranch-dag.md`, and `docs/adr-graph/branch-only-engineering-and-personal-features-isolation.md`.

<!-- meta:start -->
```yaml
id: GALDRA-ADR-INTERMEDIATE-BRANCH-CI-FLOW-FSM-ISOLATED-PROFILES
title: "Intermediate-Branch CI, FlowFSM Causal Ordering, Bimodal Leaf Diffs, and Isolated Harness Test Profiles"
node_type: adr
layer: infometria
mutability: living
domain: galdra
created_at_utc: 2026-12-24T17:45:00Z
updated_at_utc: 2026-12-24T17:45:00Z
governed_by:
  - "ARCHITECTURE.md"
  - "docs/axioms-graph/separation-of-powers.md"
  - "docs/adr-graph/semantic-leaf-diff-and-pr-review-contract.md"
  - "docs/adr-graph/unabbreviated-trees-operation-purity-and-subbranch-dag.md"
  - "docs/adr-graph/branch-only-engineering-and-personal-features-isolation.md"
status: active
```
<!-- meta:end -->
