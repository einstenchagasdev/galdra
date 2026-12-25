# Child-System Topologies & Output Conformance Specification

> Upward: [[ARCHITECTURE]] · Scope: Orthogonal technical specification (`[AUTHORIAL]` target for `v1.0.0`, anchored to `[OBSERVED]` `constitution/axioms/system-topologies.md`) governing the concrete directory trees, read-only audit conformance contracts for child systems (Authorial Child Project and External Open-Source Fork Workspace), and atomic local host installation layout (`~/.local/`).

## 1. Contract Scope, Surface & Compatibility Policy

* **Bounded Surface:** This specification defines the exact observable directory trees and file-level conformance rules for three external surfaces governed by Galdra: **Output A (Authorial Child Project)**, **Output B (External Open-Source Fork Workspace)**, and **Output C (Local Host Installation)**.
* **v1.0.0 Read-Only Audit Boundary vs. Additive Materialization:** In `v1.0.0`, Outputs A and B are strictly **read-only conformance contracts** audited by `galdra audit <dir>` and `galdra dag check`; `v1.0.0` MUST NOT create or mutate child-project directory trees on disk. Automated scaffolding and atomic disk materialization are deferred to additive minor releases (`internal/interpreter` + `internal/engine` with `os.OpenRoot`). Output C (`~/.local/`) is materialized atomically by `scripts/install.sh` (Base 2 of `v1.0.0`) and verified by `galdra doctor` and `galdra cd`.
* **Out-of-Scope Delegation:** CLI command signatures and substrate orchestration are governed by [[spec/control-plane-and-substrates]]. Base exit codes (`0 / 1 / 2`) and JSON error payloads are governed by [[spec/cli-and-errors]]. Release tarball packaging and `SHA256SUMS` verification are governed by [[spec/distribution-and-ci]].
* **Versioning & Compatibility Policy:** Required paths, air-gap boundaries, and Backmatter conformance rules frozen at `v1.0.0` follow SemVer Major compatibility. Adding optional subdirectories or additive metadata fields is backward-compatible (Minor); renaming mandatory anchor directories or relaxing air-gap isolation requires a Major bump.

## 2. Concrete Command, Interface & Wire Surface

Topology conformance is evaluated through the read-only `galdra audit` surface defined in [[spec/control-plane-and-substrates]]:

```text
galdra audit <dir> --mode auto --json
galdra audit <dir> --mode normative --json
```

* **Topology Detection (`--mode auto`):** Classifies `<dir>` deterministically without heuristics:
  * Presence of `constitution/axioms/system-topologies.md` + `cmd/galdra/` -> **Topology 1 (Galdra Metasystem)**.
  * Presence of `recognition/`, `hierarchy/`, and `engagement/codebase/` -> **Output B (External Open-Source Fork Workspace)**.
  * Presence of `ARCHITECTURE.md` + `docs/execution-graph/goals.md` without `constitution/` -> **Output A (Authorial Child Project)**.
  * Ambiguous or blended directory roots MUST fail closed with `exit 2` (`err_topology_mismatch`).
* **Structured Audit Envelope (`stdout` on `exit 0`):**

```json
{
  "ok": true,
  "command": "audit",
  "topology": "authorial_child_project",
  "mode": "read_only_conformance",
  "files_checked": 18,
  "violations": []
}
```

* **Idempotency & Side-Effect Declaration:** `galdra audit` is 100% read-only and idempotent across Outputs A, B, and C. `scripts/install.sh` on Output C MUST satisfy strict idempotency (`T(T(x)) == T(x)`) and zero-residue removal on `--uninstall`.

## 3. Concrete Output Topologies & Causal Flows

### Output A — Authorial Child Project (`<child-project>/`)

```text
<child-project>/
├── README.md
├── ARCHITECTURE.md
├── AGENTS.md
├── CONTRIBUTING.md
├── SECURITY.md
├── CHANGELOG.md
├── LICENSE
├── Makefile
├── .github/
│   ├── CODEOWNERS
│   ├── PULL_REQUEST_TEMPLATE.md
│   └── workflows/
│       └── ci.yml
├── .githooks/
│   ├── commit-msg
│   └── pre-commit
├── <src-tree>/
├── docs/
│   ├── prd.md
│   ├── srs.md
│   ├── axioms-graph/
│   │   └── engineering-charter.md
│   ├── adr-graph/
│   │   └── <decision-slug>.md
│   ├── spec-graph/
│   │   └── ci-cd-and-dag-laws.md
│   └── sec-graph/
│       └── vulnerability-surfaces.md
└── stg-prx-graphs/
    ├── goals.md
    └── v0/
        ├── 0-stg.md
        └── 0.1/
            ├── 0.1-stg.md
            ├── 0.1.0.1-stg.md
            └── 0.1.0.1-prx.md
```

* **Contract Semantics (RPC / Control-Plane Plugin Model):** Owned child repositories NEVER duplicate Galdra's `skills/` directory (Zero Knowledge Duplication). Instead, Galdra acts as an external control-plane and skill-distribution plugin system installed under `~/.local/share/galdra/skills/` and bound via Backmatter `governed_by:` references. Each child system anchors its domain-specific invariants in `docs/axioms-graph/engineering-charter.md`, its Git DAG evidence and CI laws in `docs/spec-graph/ci-cd-and-dag-laws.md`, and its public architectural threat surfaces in `docs/sec-graph/vulnerability-surfaces.md`, enforced mechanically by `.githooks/{pre-commit,commit-msg}` and `.github/{CODEOWNERS,PULL_REQUEST_TEMPLATE.md,workflows/ci.yml}`. `<src-tree>/` is language-native (`cmd/`, `internal/`, `android/`, etc.).

### Output B — External Open-Source Fork Workspace (`<workspace>/<org>/<upstream-repo>/`)

```text
<workspace>/<org>/<upstream-repo>/
├── recognition/
│   ├── inf/
│   └── stg-prx/
├── hierarchy/
│   ├── inf/
│   └── stg-prx/
└── engagement/
    ├── inf/
    ├── execution-graph/
    └── codebase/
```

* **Contract Semantics:** Private intelligence (`recognition/`, `hierarchy/`) and private planning (`engagement/inf/`, `engagement/execution-graph/`) MUST remain strictly outside `engagement/codebase/`. The `engagement/codebase/` directory is a clean Git fork clone containing strictly upstream-compatible source files.

### Output C — Local Host Installation (`~/.local/`)

```text
~/.local/
├── bin/
│   └── galdra
└── share/
    └── galdra/
        ├── version.json
        └── constitution/
            ├── MANIFEST.sha256
            ├── axioms/
            ├── infometria/
            └── engagement/
```

* **Contract Semantics:** Materialized atomically by `scripts/install.sh` via POSIX `rename` after `SHA256SUMS` verification. Provides the single shared constitution root referenced by all local child projects and AI harnesses.

## 4. Deterministic Error Taxonomy, Exit Codes & Edge-Case Semantics

* **Inherited Exit Triad:** Compliant topologies exit `0`; host I/O or unreadable directory errors exit `1` (`KindRuntime`); structural, air-gap, or Backmatter violations exit `2` (`KindContract`) with zero bytes on `stdout` and one JSON diagnostic object on `stderr` per [[spec/cli-and-errors]].
* **Additive Frozen `reason` Identifiers (`KindContract`, `exit 2`):**
  * `err_topology_mismatch`: Target directory fails to match a single canonical topology or blends incompatible roots (e.g., `recognition/` inside an Authorial Child Project).
  * `err_airgap_violation`: Private governance files, `.galdra` staging artifacts, or `execution-graph/` records detected inside `engagement/codebase/` of Output B.
  * `err_constitution_duplication`: A local `constitution/` directory is duplicated inside Output A or Output B instead of referencing the installed constitution externally.
  * `err_backmatter_invalid`: Missing or malformed `<!-- meta:start/end -->` flat-YAML block, duplicate `id:`, or `title:` mismatch against Line-1 `# H1`.
* **Edge-Case Handling:** Symlinks pointing outside `<dir>` during `galdra audit` MUST NOT be followed and MUST fail closed with `exit 2` (`err_path_escape`). Empty `<child-project>/` directories fail closed with `exit 2` (`err_topology_mismatch`).

## 5. Normative Invariants & Enforcement Rules

* **Zero-Duplication Constitution Binding (`MUST NOT`):** Output A and Output B repositories MUST NOT vendor copies of `constitution/`; enforced by `galdra audit`.
* **Strict Fork Air-Gap (`MUST NOT`):** Zero private intelligence, agent scratchpads, or execution-graph files MAY exist inside `engagement/codebase/` in Output B; enforced by `galdra audit` and `galdra pr preview`.
* **Zero Topology Blending (`MUST NOT`):** `recognition/` and `hierarchy/` MUST NOT appear inside Output A (`docs/`), and `constitution/` MUST NOT appear inside Output B (`engagement/codebase/`); enforced by `galdra audit`.
* **Strict 3-Part Public SemVer (`MUST`):** Public manifests, Git tags (`vX.Y.Z`), and `CHANGELOG.md` in Output A MUST use 3-part SemVer; 4-part `.d` staging counters are confined strictly to `execution-graph/` and private `stage/*` tags; enforced by `galdra dag check`.
* **Atomic Clean-Room Host Install (`MUST`):** Output C installation MUST pass 2x idempotent install and zero-residue uninstall inside `debian:trixie-slim`; enforced by `galdra cd`.

## 6. Executable Conformance Test Vectors

* **Vector 1 (Positive — Compliant Output A):** Given a synthetic `<child-project>/` in `t.TempDir()` containing all required root files, `spec/`, `docs/adr/`, and `docs/execution-graph/goals.md` with valid Backmatter and no local `constitution/` -> `galdra audit <dir> --mode auto --json` exits `0` with `"topology":"authorial_child_project"` and `"violations":[]`.
* **Vector 2 (Negative — Constitution Duplication in Output A):** Given Output A containing a vendored `constitution/axioms/` directory -> `galdra audit <dir> --mode auto --json` exits `2` with `reason: "err_constitution_duplication"` and `0` bytes on `stdout`.
* **Vector 3 (Negative — Fork Air-Gap Breach in Output B):** Given Output B with a `goals.md` or `.galdra` file placed inside `engagement/codebase/` -> `galdra audit <dir> --mode auto --json` exits `2` with `reason: "err_airgap_violation"`.
* **Vector 4 (Negative — Topology Blending):** Given Output A containing a `recognition/inf/` directory at root -> `galdra audit <dir> --mode auto --json` exits `2` with `reason: "err_topology_mismatch"`.
* **Vector 5 (Positive — Output C Clean-Room Idempotency):** Running `scripts/install.sh --from-dir dist/` twice in `debian:trixie-slim` leaves byte-identical `~/.local/bin/galdra` and `~/.local/share/galdra/constitution/MANIFEST.sha256` (`exit 0`), and `scripts/install.sh --uninstall` leaves zero residual files under `~/.local/bin/galdra` and `~/.local/share/galdra/`.

## 7. Traceability & Cross-Spec Offload Map

* **Governing Axiom & Architecture:** [[constitution/axioms/system-topologies]] · [[ARCHITECTURE]] · [[constitution/axioms/document-substrate]]
* **Sibling Specifications:** [[spec/control-plane-and-substrates]] · [[spec/cli-and-errors]] · [[spec/distribution-and-ci]]
* **Automated Enforcement Targets:** `internal/cli/*_test.go`, `internal/guard/guard_test.go`, `scripts/install.sh`, and `.github/workflows/cleanroom.yml`.

<!-- meta:start -->
```yaml
id: GALDRA-SPEC-CHILD-TOPOLOGIES
title: "Child-System Topologies & Output Conformance Specification"
node_type: spec
layer: infometria
mutability: living
domain: galdra
created_at_utc: 2026-12-19T13:18:00Z
updated_at_utc: 2026-12-19T13:18:00Z
governed_by:
  - "skills/infometry/spec/SKILL.md"
  - "docs/axioms-graph/system-topologies.md"
  - "docs/axioms-graph/document-substrate.md"
depends_on:
  - "ARCHITECTURE.md"
  - "docs/spec-graph/control-plane-and-substrates.md"
  - "docs/spec-graph/cli-and-errors.md"
  - "docs/spec-graph/distribution-and-ci.md"
status: active
gate_receipt:
  source_approval: "approved (2026-12-19: GALDRA-SPEC-CLI-ERRORS, GALDRA-SPEC-DISTRIBUTION-CI, GALDRA-AXIOM-SYSTEM-TOPOLOGIES, GALDRA-ARCHITECTURE)"
  human_go: "approved (2026-12-19: visual anchor Rev 1 + 2-spec deterministic split, 1 at a time)"
  overrides: "Context Budget calibrated to 100-320 target / 400 hard cap per operator Gate 0B calibration"
```
<!-- meta:end -->