---
name: engagement-prx-branching-and-release-gates
description: "Governs protected main and release/* branch topology, the 3-generation grandchild subbranch DAG, Tier 1 to Tier 3 promotion gates, remote CI UNCERTIFIED blocking, surgical .c hotfix exemptions, and stage/<a.b.c.d> versus v<a.b.c> tag isolation. Activate when creating release or hotfix branches, tagging stage anchors, gating PR merges, or promoting sealed releases to main."
---

# Branching & Release Gates Skill

> Scope: Praxiology release-engineering skill governing protected `main` and `release/*` branch topology, Tier 1 -> Tier 2 -> Tier 3 promotion gates, remote CI/CD `UNCERTIFIED` promotion blocking, surgical `.c` hotfix exemptions, and `stage/<a.b.c.d>` vs. `v<a.b.c>` tag isolation.

## Skill Binding

```yaml
trigger: "Creating release/* or hotfix branches, tagging stage/<a.b.c.d> step anchors, gating PR merges, or promoting sealed releases to main (v<a.b.c>)"
galdra_primitives:
  - "galdra help --json"
  - "galdra version --json"
cognitive_scope: "Coordinator Release Gatekeeper — enforce branch protection, signed commits/tags, stage vs. public tag isolation, negative 4-part SemVer checks, remote CI/CD UNCERTIFIED honesty, and Tier 1 -> Tier 2 -> Tier 3 promotion prerequisites"
exit_gate: "Signed public v<a.b.c> tag strictly on main (or stage/<a.b.c.d> on release/*), 0 4-part SemVer leaks in public manifests, 0 unverified UNCERTIFIED remote checks on public promotion, and terminal -prx.md sealed"
```

## 0. Three-Generation Subbranch DAG (`main` -> PR Parent -> `.c`/`.d` Grandchild)

- Every `.c` (modification) or `.d` (addition) commit develops on a grandchild subbranch `sub/<parent-slug>/<c|d>/<coord>-<slug>` descending from its PR parent branch (e.g., `release/1.2`), verified by `ValidateSubbranchTopology` and `ValidateCommitOperationPurity`, and merges back into its PR parent via `--no-ff` before the PR parent promotes to `main` (`docs/adr-graph/unabbreviated-trees-operation-purity-and-subbranch-dag.md`).

## 1. Protected Branch Topology & Tag Isolation

1. **Server-Side Branch Protection (`main` & `release/*`):** In Git-backed repositories, both `main` and `release/*` enforce PR-only merges, green Tier 1 CI (`make verify`), signed commits and tags (`commit.gpgsign=true`, `tag.gpgsign=true`, DCO 1.1 `Signed-off-by:`), and disabled force-pushes. Once a staging branch is certified by a terminal `v<a>/a.b/a.b.c.d-prx.md` Tier 2 closure, its history is NEVER rebased or amended. (In uninitialized `GIT=NO` workspaces, the Coordinator enforces strictly serial wave locks and pre/post file-tree `sha256sum` manifest parity per `constitution/engagement/prx/development/SKILL.md`.)
2. **Tag Isolation (`stage/<a.b.c.d>` vs. `v<a.b.c>`):** Private `.d` step anchors (`stage/<a.b.c.d>`) live strictly on `release/*` and MUST NEVER trigger public release workflows. Annotated public tags (`vX.Y.Z` or `vX.Y.Z-rc.N` during release-candidate freezes) are created strictly on `main`.
3. **Coordinator-Only `.d` Increments & Sealing:** Only the Coordinator increments `.d`, appends Read-Only Critic evaluations into `## Critic Verdict Log`, and seals `-prx.md` (`mutability: sealed`) after Out-of-Band verification passes.

## 2. Promotion Gates & Remote CI/CD `UNCERTIFIED` Boundary

- **Development -> `release/*` (`Verification Tier 1`):** Zero-token deterministic mechanical checks (`make verify`: `gofmt`, `go vet`, `go test -race`, `scripts/check-invariants.sh`, `govulncheck`, negative 4-part SemVer manifest guard).
- **`release/*` Minor / Patch Closure (`Verification Tier 2`):** Clean-room container functional closure (double-build SHA-256 identity, idempotent 2x install, zero-residue uninstall) plus **Macro-Critic `PASS`** sealed directly on the terminal `v<a>/a.b/a.b.c.d-prx.md` receipt (`d -> 0`).
- **`release/*` -> `main` (`Verification Tier 3`):** Post-closure or pre-graduation live field fire-testing (`case-studies/<YYYY-MM-DD>-v<semver>/`, excluded from release tarballs) plus explicit **Human Sovereign Signatory** approval.
- **Remote CI/CD Honesty Boundary (`UNCERTIFIED` Blocks Public Promotion):** Any step dependent on remote forge runners, OIDC/SLSA attestations, registry secrets, or server-side ruleset APIs MUST remain logged verbatim as `UNCERTIFIED: <reason>` until an actual remote execution receipt returns green. Local `.d` construction MAY seal local evidence honestly while flagging remote checks `UNCERTIFIED`, but final public promotion to `main` (`v<a.b.c>`) is **hard-blocked** until every required remote check transitions from `UNCERTIFIED` to empirically verified `PASS`.
- **Surgical `.c` Hotfix Exemption:** Non-behavioral `.c` surgical hotfixes (including $k = 1$ Single-Atom Patches under `constitution/engagement/prx/patch/SKILL.md`) MAY qualify via `Verification Tier 1` + `Verification Tier 2` with explicit operator sign-off; any behavioral, protocol, or adapter change requires full `Verification Tier 3` convergence.

## 3. Negative Operational Limits

- **Zero Local-Only Public Releases:** Passing `make verify` on a developer machine NEVER substitutes for remote CI, clean-room container verification, or signed provenance attestations when publishing a public tag.
- **No Anti-Deadlock Violations:** Required CI workflows guarding `main` MUST NOT attach top-level `on.pull_request.paths:` filters that leave branch-protection checks stuck waiting permanently on documentation-only PRs (`spec/distribution-and-ci.md`).

<!-- meta:start -->
```yaml
id: GALDRA-PRX-BRANCHING-GATES-SKILL
title: "Branching & Release Gates Skill"
node_type: leaf
layer: infometria
mutability: living
domain: galdra
created_at_utc: 2026-12-19T03:05:00Z
updated_at_utc: 2026-12-19T03:05:00Z
governed_by:
  - "skills/engagement/prx/verification-tiers/SKILL.md"
  - "docs/axioms-graph/separation-of-powers.md"
  - "docs/axioms-graph/document-substrate.md"
status: active
```
<!-- meta:end -->
