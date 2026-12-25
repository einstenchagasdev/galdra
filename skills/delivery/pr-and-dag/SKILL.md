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
  - "galdra dag prune"
  - "galdra pr preview"
  - "galdra pr review"
cognitive_scope: "Staff Delivery Architect — enforce Commit-as-Bisectable-Mechanism and PR-as-Problem-Algorithm-Proof-Manifest with mandatory 5-dimension evidence and concrete methodology grounding; zero decorative acronym lists"
exit_gate: "Every non-merge commit passes .githooks/commit-msg (5 required dimensions + DCO Signed-off-by), SSH Ed25519 signature verifies valid, PR template captures DeltaSigma sec checklist, and agent handoffs explain concretely how each cited methodology shaped the artifact"
```

## 1. Mandatory 5-Dimension Evidence Contract (Commits, PRs & Agent Handoffs)

Every atomic commit, Pull Request, and agent handoff summary MUST explicitly report five dimensions:

1. **Problem:** Exact technical defect, architectural gap, or initial problem being addressed (never vague `chore`/`update` labels).
2. **Applied Solution:** Exact mechanism created or modified and which structural or security invariants it preserves.
3. **Methodology Used & Concrete Grounding (Anti-Decoration Rule):** Cite ONLY methodologies/standards genuinely executed, and explain *how* each methodology shaped the artifact and which anti-pattern or failure mode it concretely blocked (bare acronym lists are a blocking defect in handoffs and reviews).
4. **Empirical Proof & Verification Locations:** Exact commands run, observed exit codes, test/artifact file paths, cryptographic digests (`sha256_body`, `pack_digest`), or CI run URLs proving effectiveness (`UNCERTIFIED: <reason>` verbatim for any unexecuted remote or scanner check).
5. **Three-Layer PR Identity Card & Review Presentation Delegation:** Never emit a bare PR number or URL summary. Delegate PR presentation, `<= 52`-col unabbreviated anchor trees, Adaptive Bimodal Leaf Diff cards (`<= 5L` literal vs `> 5L` 1-paragraph prose), and `galdra pr review` / `git range-diff` workflows to `skills/delivery/pr-review/SKILL.md` (`delivery-pr-review`).
6. **Dedicated Planning Separation (Zero Compulsory Next-Action Footers):** Do NOT append compulsory "next planned action" or Dual-Track footers to thinking/reasoning traces, intermediate mid-turn updates, Q&A replies, or completed delivery receipts. Close completed delivery turns cleanly on verified facts and receipts; perform forward planning strictly inside a dedicated planning step (`skills/engagement/stg/causal-wave-algorithmics/SKILL.md` or `skills/engagement/stg/legislative/SKILL.md`). Positive example: a sealed promotion receipt terminates immediately after the verified commit graph and tag signature. Negative example: appending an unverified speculative next-release plan at the bottom of a merge receipt or thinking trace is prohibited.

## 1.1 Ontological PR & Commit Law (Closed Dichotomy & Stale-Base CAS)

- **Ontological Law (`Commit = 1 problem`, `PR = 1 sovereign approval to main`):** Every atomic commit resolves one isolated problem in its scoped algorithmic radius on a `.c`/`.d` grandchild subbranch (`Operation: modification (.c)` vs `Operation: addition (.d)`); a Pull Request accumulates verified commits on the single locked intermediate branch (`release/<a.b>`) for one sovereign `alakazam` promotion to `main` (`docs/adr-graph/semantic-conservation-pr-as-approval-and-stale-base.md`).
- **Closed Dichotomy When a PR Is Already Open:** Never open competing parallel PRs for the same wave. Either append verified commits directly onto the active intermediate branch (re-running CI so `sha_ci == sha_head`) or explicitly close and supersede the open PR before starting another.
- **Stale-Base Forbidden (Compare-And-Swap):** Promotion onto `main` requires `merge_base(HEAD, origin/main) == sha(origin/main)` (`err_stale_base`, `exit 2` on drift).
- **Robotic `alakazam` Receipt & REST Merge/Update:** Upon explicit human `alakazam`, execute fast `< 10s` CAS push/merge (`gh api -X PUT`/`PATCH` REST) and emit the pragmatic robotic receipt (`pr_number`, `merge_sha`, `head_sha`, `base_sha`, `ci_run_id`, `commits`).

## 2. Paired Guide + Sensor Enforcement

- **Guide Layer:** `AGENTS.md` (Civic root, zero Backmatter) embeds the 5-Dimension Reporting Contract directly so every fresh agent session inherits it on Turn 1; `.github/PULL_REQUEST_TEMPLATE.md` pre-populates all five headings plus the `Critic != Sec` $\Delta\Sigma$ checklist.
- **Zero-Abbreviation Tree & `.c`/`.d` Operation Purity Sensor:** `.githooks/tree-no-abbrev.sh` (installed via `scripts/install.sh --install-hooks` and invoked by `.githooks/commit-msg`) fails closed (`exit 2`, `err_tree_abbreviated`) on any brace-glob (`{a,b}`), wildcard (`*`), ellipsis (`...`), or aggregated count (`(10 files)`) in trees or inventories. Every commit MUST declare its `.c`/`.d` odometer coordinate and `Operation: modification (.c)` or `Operation: addition (.d)` on grandchild subbranch `sub/<parent>/<c|d>/<coord>-<slug>`.
- **Mechanical Sensor Layer (Anti-Bypass Hardened):** `.githooks/commit-msg` rejects (`exit 2`) any commit missing substantive non-empty body content (`>= 5` non-space chars) under each of the 5 sections, rejects fake `Merge `/`Revert ` subject prefixes unless real `.git/MERGE_HEAD` or `.git/REVERT_HEAD` exists, and requires valid `Signed-off-by: Name <email@domain>` DCO syntax — continuously red-teamed in CI and `scripts/test-adversarial-docker.sh`.
- **Signed Identity & OPSEC:** Enforce configured GitHub `noreply` email + `gpg.format=ssh` + `commit.gpgsign=true` + `tag.gpgsign=true` + DCO 1.1 `Signed-off-by:`.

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
updated_at_utc: 2026-12-25T04:10:00Z
governed_by:
  - "docs/axioms-graph/separation-of-powers.md"
  - "docs/spec-graph/distribution-and-ci.md"
  - "docs/spec-graph/child-topologies.md"
  - "docs/adr-graph/semantic-leaf-diff-and-pr-review-contract.md"
status: active
```
<!-- meta:end -->
