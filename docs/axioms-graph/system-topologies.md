# System Topologies & Symmetry Invariants

> Scope: Constitutional axiom uniting Galdra's three canonical repository topologies (**Galdra Metasystem**, **Authorial Child Project**, and **External Open-Source Fork Workspace**) and codifying the symmetry invariants that hold across every instantiation.

## 1. The Three Canonical Topologies

Galdra recognizes three distinct operational topologies. Every concrete engineering workspace maps onto exactly one mold so humans and agents share identical epistemic coordinates without contaminating public source repositories.

### Topology 1 — Galdra Metasystem (Unified Root Topology)

The metasystem itself co-locates its zero-dependency Go toolchain, orthogonal specs, decoupled open-standard constitution, causal decision graph, and living execution radar at the repository root:

```text
galdra/
├── README.md, ARCHITECTURE.md, AGENTS.md, SECURITY.md, CHANGELOG.md, LICENSE
├── Makefile, go.mod
├── .github/workflows/ci.yml
├── .githooks/pre-commit
├── cmd/galdra/main.go
├── internal/
│   ├── diag/
│   └── cli/
├── scripts/
│   └── check-invariants.sh
├── spec/
│   ├── cli-and-errors.md
│   └── distribution-and-ci.md
├── constitution/
│   ├── axioms/
│   ├── infometria/
│   └── engagement/
└── docs/
    ├── adr/
    └── execution-graph/
```

### Topology 2 — Authorial Child Project (Owned Repository Mold)

An authorial software project governed by Galdra inherits the constitution externally (installed under `~/.local/share/galdra/constitution/` or referenced by versioned path) and mirrors the exact same root governance, spec, ADR, and execution-graph planes without duplicating Galdra's constitution inside its own repository:

```text
<child-project>/
├── README.md, ARCHITECTURE.md, AGENTS.md, SECURITY.md, CHANGELOG.md, LICENSE
├── Makefile
├── .github/workflows/ci.yml
├── .githooks/pre-commit
├── <src-tree>/                  # Language-native source tree (e.g., cmd/, internal/, src/)
├── scripts/
│   └── check-invariants.sh
├── spec/
│   └── <dimension>.md
└── docs/
    ├── adr/
    │   └── 0001-<decision>.md
    └── execution-graph/
        ├── goals.md
        └── v0/
            ├── 0-stg.md
            └── 0.1/
                ├── 0.1-stg.md
                ├── 0.1.0.1-stg.md
                └── 0.1.0.1-prx.md
```

### Topology 3 — External Open-Source Fork Workspace (Air-Gapped Contribution Mold)

When contributing to a third-party open-source repository where maintainers own the repository layout, private intelligence and execution-graph records MUST stay strictly outside the upstream Git clone so zero private governance artifacts ever enter a pull request diff:

```text
<workspace>/<org>/<upstream-repo>/
├── recognition/
│   ├── inf/                     # Ecosystem & governance intelligence (read-only observations)
│   └── stg-prx/                 # Investigation waves & disconfirming ACH hypotheses
├── hierarchy/
│   ├── inf/                     # Maintainer organography, review bottlenecks, decision norms
│   └── stg-prx/                 # Positioning & joining-script calibration
└── engagement/
    ├── inf/                     # Upstream contract alignment (SPDX, DCO/CLA, CI rules)
    ├── execution-graph/         # Private goals.md, -stg.md, -prx.md (NEVER inside codebase/)
    └── codebase/                # Clean fork clone of upstream repository (0 private notes)
```

## 2. Cross-Topology Symmetry Invariants

Despite structural differences between owned repositories and third-party forks, six non-negotiable invariants remain preserved across all three topologies:

- **Epistemic Layer Symmetry:** Every artifact in all three topologies declares exactly one epistemic layer (`infometria`, `estratografia`, or `praxiology`) and never mixes timeless specifications (`spec/`, `ARCHITECTURE.md`, `adr/`) with chronological execution contracts (`-stg.md`, `-prx.md`).
- **Zero-Duplication Constitution Binding:** Child projects and fork workspaces bind to Galdra's normative laws via Backmatter `governed_by:` references rather than copying `constitution/` prose into every repository, preventing drift and context bloat.
- **Execution-Graph Separation:** Living strategic priorities (`goals.md`) and immutable `(a, b, c, d)` odometer records (`-stg.md`, `-prx.md`) live strictly under `docs/execution-graph/` (Topologies 1 and 2) or `engagement/execution-graph/` (Topology 3), never scattered across source directories or `spec/`.
- **Public-vs-Private Air-Gap & Fork Hygiene:** In Topology 3, `engagement/codebase/` contains exclusively upstream-compatible files matching upstream style, license (`SPDX`), and provenance (`DCO 1.1` / `CLA`) rules. Zero private intelligence notes, agent scratchpads, or `.galdra` staging files may ever be staged inside `engagement/codebase/`.
- **Strict 3-Part Public SemVer Boundary:** Across Topologies 1 and 2, public manifests, Git tags (`vX.Y.Z`), and `CHANGELOG.md` use strictly 3-part SemVer (`a.b.c`, optional `-rc.N`). Four-part `.d` staging counters exist exclusively inside execution-graph records and private `stage/<a.b.c.d>` tags.
- **Deterministic Local == CI Parity:** Every owned repository (Topologies 1 and 2) exposes a zero-token mechanical verification entrypoint (`make verify` + `scripts/check-invariants.sh`) shared between local `.githooks/pre-commit` and `.github/workflows/ci.yml`.

## 3. Operational Limits & Boundary Violations

- **Topology Blending Prohibited:** Do not graft `recognition/` or `hierarchy/` directories inside an owned repository's `docs/` tree, and do not inject `constitution/` copies into a third-party fork's `codebase/`.
- **Upstream Transmission Air-Gap:** In Topology 3, no autonomous agent MAY push upstream pull requests or post public issue comments directly; every external packet halts at the **Human Sovereign Signatory** gate (`constitution/axioms/separation-of-powers.md`).

<!-- meta:start -->
```yaml
id: GALDRA-AXIOM-SYSTEM-TOPOLOGIES
title: "System Topologies & Symmetry Invariants"
node_type: leaf
layer: infometria
mutability: living
domain: galdra
created_at_utc: 2026-12-19T03:05:00Z
updated_at_utc: 2026-12-19T03:05:00Z
governed_by:
  - "docs/axioms-graph/epistemic-layers.md"
  - "docs/axioms-graph/document-substrate.md"
depends_on:
  - "docs/adr-graph/0001-unified-root-topology.md"
status: active
```
<!-- meta:end -->
