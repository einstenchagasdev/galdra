# Canonical PR Blast-Radius Tree and Pipeline Restoration Specification

This specification establishes the Staff Pull Request Blast-Radius Tree law inside Galdra and defines the two-slice restoration architecture for the zero-dependency operational pipeline (`init`, `rec`, `hrc`, `eng`, `wfull`, and `full`) under Goal `G-03` (`v1.2.0`).

## 1. Canonical PR Blast-Radius Tree Law

Every Pull Request preview produced by `galdra pr preview` (in both `--format terminal` and `--format github-summary` modes) must render a deterministic, sorted ASCII directory tree reflecting the exact blast radius of the staged index or Git revision range (`<base>..<head>`). Each leaf path is derived directly from `git diff --name-status -z` and annotated with its single-character Git status badge (`[A]` added, `[M]` modified, `[D]` deleted, `[R]` renamed, `[C]` copied, `[T]` type-changed). Directories are sorted ahead of files at every level so human reviewers can verify scope containment, zone isolation, and sensitive-surface impact in a single visual pass before granting merge approval.

## 2. Odometer Pull Request Governance

Changes advancing Minor (`.b`), Patch (`.c`), and Dev (`.d`) counters execute on isolated feature branches governed by frozen Stratography contracts (`stg-prx-graphs/v1/1.2/1.2-stg.md` and `1.2.0.1-stg.md`). Each slice opens a dedicated Pull Request carrying its `galdra pr preview` Blast-Radius Tree, passes `go test -race` and `galdra ci`, receives a clean-context Read-Only Critic `PASS`, and waits for explicit Human Sovereign Signatory approval before merging to `main`.

## 3. Pipeline Restoration Architecture (`1.2.0.1` -> `1.2.0.2`)

Slice `1.2.0.1` restores the pure standard-library foundation (`builtin/`, `internal/interpreter/`, `internal/engine/`, `internal/gh/`, `internal/md/`, `internal/draft/`) and exposes `galdra init <rec|hrc|eng|full> <enterprise>/<project>` with fail-closed path normalization and zero third-party dependencies. Slice `1.2.0.2` builds on this verified foundation to restore `galdra rec` (`ls`, `org`, `user`, `w0..w5`, `wfull`, `full`), `galdra hrc` (`w0..w5`, `wfull`, `full`), `galdra eng` (`clone`, `fork`, `commit`, `submit`, `inf`, `status`, `issue`, `pr`, `release`, `wfull`, `full`), and the top-level `galdra full <enterprise>/<project>` composite orchestrator.

<!-- meta:start -->
```yaml
id: GALDRA-SPEC-PR-BLAST-RADIUS-AND-PIPELINE
title: "Canonical PR Blast-Radius Tree and Pipeline Restoration Specification"
node_type: spec
layer: infometria
mutability: living
domain: galdra
created_at_utc: 2026-12-22T00:10:00Z
updated_at_utc: 2026-12-22T00:10:00Z
governed_by:
  - "stg-prx-graphs/v1/1.2/1.2-stg.md"
  - "docs/axioms-graph/separation-of-powers.md"
status: active
```
<!-- meta:end -->
