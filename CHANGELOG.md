# Changelog

All notable changes to this project are documented in this file.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and public releases adhere strictly to 3-part [Semantic Versioning](https://semver.org/spec/v2.0.0.html) (`MAJOR.MINOR.PATCH`).

## [Unreleased]

- Planned `v0.1.0`: pure 0-I/O DSL compiler frontend (`internal/interpreter`), stratified conformance suite, and fuzz testing (`docs/execution-graph/goals.md` `G-02`).
- Planned `v0.2.0`: kernel-confined atomic filesystem runtime (`internal/engine`), self-updater (`internal/updater`), POSIX checksummed installer (`scripts/install.sh`), and clean-room Tier 2 certification (`docs/execution-graph/goals.md` `G-03`).
- Planned `v1.0.0`: public contract graduation with signed tags, `SHA256SUMS`, SPDX SBOM, and SLSA v1.2 provenance (`docs/execution-graph/goals.md` `G-04`).

## [0.0.0] - 2026-12-19

### Added

- Established Revision 8 unified root topology (`docs/adr/0001-unified-root-topology.md`) uniting the zero-dependency Go CLI scaffold, decoupled normative constitution, technical specifications, and living execution radar.
- Created root governance documentation (`README.md`, `ARCHITECTURE.md`, `AGENTS.md`, `SECURITY.md`, `CHANGELOG.md`, `LICENSE`).
- Materialized the five constitutional axiom pillars under `constitution/axioms/` (`system-topologies.md`, `meta-engineering.md`, `epistemic-layers.md`, `separation-of-powers.md`, `document-substrate.md`).
- Migrated canonical Infometria and Engagement protocols into open-standard `SKILL.md` directories under `constitution/infometria/` and `constitution/engagement/{stg,prx,critic,sec}/`.
- Published orthogonal specifications (`spec/cli-and-errors.md`, `spec/distribution-and-ci.md`) and initialized the living Plane 1 radar (`docs/execution-graph/goals.md`).
- Established zero-dependency Go CLI core (`cmd/galdra/main.go`, `internal/diag/`, `internal/cli/`), `Makefile`, `.githooks/pre-commit`, `.github/workflows/ci.yml`, and `scripts/check-invariants.sh`.
