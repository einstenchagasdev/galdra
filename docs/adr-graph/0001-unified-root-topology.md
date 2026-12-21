# ADR 0001: Unified Root Topology and Child-System Molds (Revision 8)

> Scope: Causal architectural decision adopting Revision 8 unified root topology for Galdra (`galdra/`), decoupling the normative constitution from the Go binary, and establishing the two symmetric child-system molds (**Authorial Child Project** and **External Open-Source Fork Workspace**).

## 1. Y-Statement Executive Summary

In the context of Galdra's genesis repository layout and multi-project governance model, facing Go tooling friction, split-brain vault drift, binary-to-prose coupling, and upstream OSS fork contamination risks, we decided for a **Unified Root Topology (`galdra/`) with a decoupled open-standard `constitution/` directory and two symmetric child-system molds**, and neglected both the nested `engagement/codebase/` multi-vault wrapper ($H_0$) and compile-time `//go:embed` constitution embedding ($H_1$), to achieve idiomatic Go ergonomics, single-repo atomic verification, and clean harness portability, accepting that third-party OSS fork workspaces must maintain an explicit outer air-gap directory outside `codebase/` and that release packaging must bundle `constitution/` alongside the binary.

## 2. Context & Decision Drivers

- **Active Forces (`[OBSERVED]` & `[AUTHORIAL]`):**
  - `[OBSERVED]` Standard Go toolchains, GitHub repository surfaces (`README.md`, `SECURITY.md`, `.github/workflows/`), and AI coding agents expect `go.mod`, `Makefile`, `ARCHITECTURE.md`, and `AGENTS.md` directly at the repository root.
  - `[OBSERVED]` Earlier multi-vault experiments separated `codebase/` from external `inf-graphs/` and `stg-prx-graphs/` trees, creating split-brain path drift and manual synchronization overhead between documentation and source code.
  - `[AUTHORIAL]` Embedding Markdown protocols via `//go:embed` couples every prose refinement to a Go compiler rebuild and binary hash churn, violating clean separation between compiled sensors and living normative guides.
  - `[AUTHORIAL]` Contributing to external open-source repositories requires keeping private intelligence and execution graphs strictly outside the forked upstream Git tree to avoid leaking private notes into pull requests.
- **Decision Drivers:**
  1. **Zero-Friction Go & Forge Ergonomics:** Native repository root for `go.mod`, `Makefile`, `.github/`, and public documentation.
  2. **Binary-vs-Constitution Decoupling:** Normative Markdown skills evolve independently of Go compilation and ship atomically via release archives.
  3. **Epistemic Hygiene & Air-Gap Safety:** Preserve strict separation between timeless architecture (`spec/`, `constitution/`, `docs/adr/`), living execution history (`docs/execution-graph/`), and third-party upstream codebases.
- **Decision Class & Owner:** `type_1_irreversible` (genesis repository structure); Named Decision Maker: Brontesia Studio Principal Maintainer.

## 3. Considered Options & Null Hypothesis Defeat

- **Null Hypothesis ($H_0$) — Nested `engagement/{codebase, inf-graphs, stg-prx-graphs}` Multi-Vault Split:**
  - *Good, because:* Keeps public Git code physically outside internal note vaults by default.
  - *Bad, because:* Breaks single-repo `Local == CI` invariant verification across specs and code, creates chronic cross-tree path drift, forces awkward `cd engagement/codebase` commands, and prevents public reviewers from auditing the architecture, constitution, and execution radar in one coherent repository. **Defeated.**
- **Option 1 ($H_1$) — Unified Root with `//go:embed` Constitution Compiled into the Binary:**
  - *Good, because:* Guarantees a single binary carries its own protocol prose without archive packaging.
  - *Bad, because:* Forces a full Go rebuild, new binary SHA-256, and re-attestation whenever a Markdown protocol typo or skill rule changes, and couples `internal/` Go packages directly to documentation file layout. **Defeated.**
- **Option 2 ($H_2$ — Chosen) — Unified Root Topology with Decoupled `constitution/` & Two Child Molds:**
  - *Good, because:* Aligns 100% with Go, GitHub, and AI-agent conventions (`AGENTS.md`, `ARCHITECTURE.md`, `constitution/*/SKILL.md`), enables zero-token `scripts/check-invariants.sh` across both code and docs in one atomic commit, keeps the Go binary zero-dependency and prose-free, and generalizes cleanly into **Authorial Child Project** and **External Open-Source Fork Workspace** molds (`constitution/axioms/system-topologies.md`).
  - *Bad, because:* Requires release packaging and `scripts/install.sh` to bundle and verify `constitution/` alongside the binary, and requires external OSS contributions to use Topology 3's outer workspace container so private graphs never enter the upstream fork.

## 4. Decision Outcome & Topological Delta

We adopt **Revision 8 Unified Root Topology** as Galdra's permanent genesis layout (`ARCHITECTURE.md`) and codify its two symmetric downstream molds (**Authorial Child Project** and **External Open-Source Fork Workspace**) in `constitution/axioms/system-topologies.md`:

```text
galdra/ (Unified Root — Revision 8)
├── README.md, ARCHITECTURE.md, AGENTS.md, SECURITY.md, CHANGELOG.md, LICENSE
├── Makefile, go.mod, .github/workflows/ci.yml, .githooks/pre-commit
├── cmd/galdra/, internal/{diag,cli}/, scripts/check-invariants.sh
├── spec/{cli-and-errors.md, distribution-and-ci.md}
├── constitution/{axioms/, infometria/*/SKILL.md, engagement/*/*/SKILL.md}
└── docs/{adr/0001-unified-root-topology.md, execution-graph/goals.md}
```

## 5. Consequences, Negative Limits & Security Surface Delta

- **Positive Consequences:** Single-command `make verify` audits Go code, CI configs, specs, and constitution atomically; zero `//go:embed` coupling keeps `cmd/` and `internal/` minimal and reproducible; external contributors and coding agents orient immediately from root `README.md`, `ARCHITECTURE.md`, and `AGENTS.md`.
- **Negative Consequences & Operational Limits:** Release automation must package `constitution/` plus `MANIFEST.sha256` alongside `bin/galdra` rather than shipping a bare binary alone; private operational scratch or unpublished intelligence must never be committed into this public-ready root tree; and sequential numbering (`0001-`) is tolerated strictly inside `docs/adr/` while all other paths enforce strict non-numeric `kebab-case`.
- **Security Surface Delta ($\Delta\Sigma$):** Eliminates compile-time coupling between untrusted prose edits and static binary compilation; introduces release-tarball manifest verification (`SHA256SUMS` + `MANIFEST.sha256`) tracked under `spec/distribution-and-ci.md`.

## 6. Confirmation, Reversal Path & Review Trigger

- **Confirmation Mechanism:** `scripts/check-invariants.sh` (executed by `.githooks/pre-commit` and `.github/workflows/ci.yml`) enforces zero `//go:embed` references to `constitution/`, zero external Go deps, Line-1 `# H1`, Zero-Table compliance, strict `kebab-case` naming, and valid Backmatter across the root tree.
- **Reversal / Rollback Path:** If a downstream distribution environment requires a single self-contained file with zero archive extraction, an additive opt-in build tag (`-tags embed_constitution`) could be evaluated in a future Major without breaking default decoupled release bundles.
- **Review Trigger:** Revisit only if clean-room Tier 2 installation (`scripts/install.sh`) reveals irreconcilable packaging drift between binary versions and installed `~/.local/share/galdra/constitution/` trees across two consecutive minor releases.

## 7. Causal Graph Links

- **Supersedes / Superseded By:** `supersedes: none` · `superseded_by: none` (genesis decision).
- **Governed Artifacts:** `ARCHITECTURE.md`, `constitution/axioms/system-topologies.md`, `spec/distribution-and-ci.md`, `docs/execution-graph/goals.md`.

<!-- meta:start -->
```yaml
id: GALDRA-ADR-0001-UNIFIED-ROOT-TOPOLOGY
title: "ADR 0001: Unified Root Topology and Child-System Molds (Revision 8)"
node_type: adr
layer: infometria
mutability: sealed
domain: galdra
created_at_utc: 2026-12-19T03:05:00Z
updated_at_utc: 2026-12-19T03:05:00Z
governed_by:
  - "constitution/infometria/adr/SKILL.md"
  - "constitution/axioms/document-substrate.md"
depends_on: []
status: active
```
<!-- meta:end -->
