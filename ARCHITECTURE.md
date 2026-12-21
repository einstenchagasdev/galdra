# Galdra — Architecture Overview

> Scope: Living present-tense system map (`v2.0.0`, Revision 8 — Unified Root Topology) for **Galdra**, a harness-agnostic, zero-dependency static Go CLI and decoupled open-standard normative constitution.

## 1. System Overview, Regime & Epistemic Status

- **Architecture Version & Regime:** `v2.0.0` (Revision 8, `live_operational_map` at `v0.0.0` genesis). All root governance files, Go skeleton packages (`cmd/galdra`, `internal/diag`, `internal/cli`), CI/hook verifiers, `spec/`, `constitution/`, and `docs/` are `[OBSERVED]` genesis artifacts materialized at repository root. Planned additive modules (`internal/interpreter`, `internal/engine`, `internal/updater`, `scripts/install.sh`) are explicitly marked `[AUTHORIAL]` target slots for subsequent minor releases.
- **System Purpose:** Galdra pairs a minimal, fail-closed static Go binary (`CGO_ENABLED=0`, zero external dependencies) with a decoupled, open-standard Markdown constitution (`constitution/`) and a versioned execution graph (`docs/execution-graph/`). Together they give human engineers and autonomous coding agents deterministic diagnostics, mechanical invariant enforcement, and reusable governance protocols without locking into a single AI harness or embedding prose into compiled binaries.

## 2. Full Unified Directory Tree (Revision 8)

```text
galdra/
├── README.md
├── ARCHITECTURE.md
├── AGENTS.md
├── SECURITY.md
├── CHANGELOG.md
├── LICENSE
├── Makefile
├── go.mod
├── .github/
│   └── workflows/
│       └── ci.yml
├── .githooks/
│   └── pre-commit
├── cmd/
│   └── galdra/
│       └── main.go
├── internal/
│   ├── diag/
│   ├── cli/
│   ├── interpreter/                     # [AUTHORIAL] 0-I/O pure DSL frontend
│   ├── engine/                          # [AUTHORIAL] Kernel-confined atomic runtime
│   └── updater/                         # [AUTHORIAL] Checksum-verified self-updater
├── scripts/
│   ├── check-invariants.sh
│   └── install.sh                       # [AUTHORIAL] POSIX checksummed installer
├── spec/
│   ├── cli-and-errors.md
│   └── distribution-and-ci.md
├── constitution/
│   ├── axioms/
│   │   ├── system-topologies.md
│   │   ├── meta-engineering.md
│   │   ├── epistemic-layers.md
│   │   ├── separation-of-powers.md
│   │   └── document-substrate.md
│   ├── infometria/
│   │   ├── commissioning/SKILL.md
│   │   ├── architecture-overview/SKILL.md
│   │   ├── adr/SKILL.md
│   │   ├── prd/SKILL.md
│   │   ├── srs/SKILL.md
│   │   ├── error-protocol/SKILL.md
│   │   └── graph-engineering/SKILL.md
│   └── engagement/
│       ├── stg/
│       │   ├── goals/SKILL.md
│       │   ├── major/SKILL.md
│       │   └── minor/SKILL.md
│       ├── prx/
│       │   ├── branching-and-release-gates/SKILL.md
│       │   ├── verification-tiers/SKILL.md
│       │   ├── plugin-verification-gates/SKILL.md
│       │   ├── patch/SKILL.md
│       │   └── development/SKILL.md
│       ├── critic/
│       │   ├── read-only-audit/SKILL.md
│       │   ├── verdict-taxonomy/SKILL.md
│       │   └── normative-gates/SKILL.md
│       └── sec/
│           └── supply-chain-and-ci/SKILL.md
└── docs/
    ├── adr/
    │   └── 0001-unified-root-topology.md
    └── execution-graph/
        └── goals.md
```

## 3. Coarse-Grained Codemap & Macro Rationales

- **Root Governance & Operational Surface (`README.md`, `ARCHITECTURE.md`, `AGENTS.md`, `SECURITY.md`, `CHANGELOG.md`, `LICENSE`, `Makefile`, `go.mod`):** Establishes the public engineering interface, single-entrypoint agent discovery, security posture, and `Local == CI` verification targets at the repository root. Unifying code, specs, and constitution at root eliminates nested `codebase/` indirection and matches standard Go repository tooling; governed by `docs/adr/0001-unified-root-topology.md`.
- **Repo-Native CI, Hooks & Verification Scripts (`.github/workflows/ci.yml`, `.githooks/pre-commit`, `scripts/check-invariants.sh`):** Executes deterministic formatting, static checks, race-checked tests, and zero-token structural invariant guards locally and in CI. Keeping verification scripts co-located with CI guarantees `Local == CI` parity and prevents drift; see `spec/distribution-and-ci.md`.
- **CLI Entrypoint (`cmd/galdra/main.go`):** Thin binary entrypoint wiring the declarative CLI registry and translating typed diagnostics into POSIX exit codes (`0 / 1 / 2`) and pure `stdout`/`stderr` streams. Confining `os.Exit` exclusively to `cmd/galdra/` keeps all internal packages deterministic and testable in memory; see `spec/cli-and-errors.md`.
- **Neutral Diagnostics & Single-Registry CLI (`internal/diag/`, `internal/cli/`):** `internal/diag` holds the neutral error model (`KindRuntime` vs. `KindContract`, frozen `snake_case` `reason` enums, source spans) with zero internal imports, while `internal/cli` owns the single programmatic command registry enforcing `Help == Dispatch`. Decoupling diagnostics prevents circular imports across sibling packages; see `spec/cli-and-errors.md`.
- **Planned Pure Compiler & Confined Runtime (`internal/interpreter/`, `internal/engine/`, `internal/updater/` — `[AUTHORIAL]`):** `internal/interpreter` isolates the pure in-memory lexer, recursive-descent parser, DAG typechecker, and evaluator with zero I/O; `internal/engine` isolates kernel-confined (`os.OpenRoot`) and POSIX atomic (`write-fsync-rename`) disk mutations; `internal/updater` isolates checksum-verified binary upgrades. Separating pure compilation from side effects ensures fuzz safety and sub-millisecond verification.
- **Orthogonal Technical Specifications (`spec/`):** Holds deep, falsifiable interface and distribution contracts (`spec/cli-and-errors.md`, `spec/distribution-and-ci.md`) offloaded from this overview so `ARCHITECTURE.md` remains concise and present-tense.
- **Decoupled Normative Constitution (`constitution/`):** Houses foundational engineering laws (`constitution/axioms/`) and open-standard executable skills (`constitution/infometria/*/SKILL.md`, `constitution/engagement/*/*/SKILL.md`). Keeping normative prose decoupled from Go source allows independent evolution and clean distribution alongside release binaries.
- **Decision Graph & Living Execution Radar (`docs/adr/`, `docs/execution-graph/`):** `docs/adr/` records causal architectural decisions, while `docs/execution-graph/goals.md` holds the living Plane 1 strategic radar cleanly separated from timeless architecture specs.

## 4. Hard Subsystem Boundaries & Runtime Dataflow

- **Decoupled Binary-vs-Constitution Boundary:** Go packages under `cmd/` and `internal/` MUST NOT embed (`//go:embed`), parse, or mutate `constitution/` Markdown files at compile time. Normative delivery and integrity checks happen via release archive packaging and checksummed installation (`SHA256SUMS`) rather than coupling prose churn to binary compilation.
- **Zero `os.Exit` Outside `cmd/galdra/`:** No package under `internal/` MAY call `os.Exit` or write directly to process `stdout`/`stderr`. All internal packages return structured values or `*diag.Error` instances translated exclusively at `cmd/galdra/main.go`.
- **Zero-Import Neutrality in `internal/diag/`:** `internal/diag` MUST NOT import any sibling `internal/*` package, ensuring every compiler, runtime, and CLI package shares one error contract without dependency cycles.
- **Strict 0-I/O Compiler Boundary (`internal/interpreter/` — `[AUTHORIAL]`):** Once materialized, `internal/interpreter` MUST NOT import `os`, `net`, `syscall`, or filesystem I/O packages; it transforms in-memory byte slices into AST and resolved plan IR exclusively.
- **Primary Flow — CLI Dispatch & Fail-Closed Diagnostics:** `cmd/galdra/main.go` -> `internal/cli` resolves verb and flags from the single registry -> executes handler (or future pure `internal/interpreter` -> confined `internal/engine`) -> emits pure JSON or help text on `stdout` (`exit 0`), or serializes a single JSON diagnostic object on `stderr` (`exit 1` for `KindRuntime`, `exit 2` for `KindContract`).
- **Primary Flow — Verification & DAG Forest Ranger:** Local `.githooks/pre-commit` and CI `.github/workflows/ci.yml` execute `Makefile` targets and `scripts/check-invariants.sh`, failing closed before commit or merge on any structural, dependency, or immutability breach.

## 5. Architectural Invariants & DAG Forest Ranger Enforcement

- **Zero External Go Dependencies:** `go.mod` MUST declare zero third-party `require` directives (`CGO_ENABLED=0` static builds); enforced by `scripts/check-invariants.sh` and CI.
- **Fail-Closed `0 / 1 / 2` Exit Triad:** Success returns `0`, unexpected runtime/OS faults return `1`, and deterministic contract/policy violations return `2` with pure JSON `stderr` payloads and zero bytes leaked to `stdout`; enforced by `internal/diag` and `cmd/galdra` contract tests.
- **Single-Registry `Help == Dispatch`:** Every command, alias, and flag exposed in help output MUST originate from the exact dispatch registry in `internal/cli`; enforced by automated parity unit tests.
- **DAG Forest Ranger Document Invariants:** Every `.md` file under root docs, `spec/`, `constitution/`, and `docs/` MUST start on Line 1 with `# <Title>`, contain zero Markdown tables outside fenced code blocks, obey strict `kebab-case` naming (only exception: `docs/adr/0001-*.md` ADR sequence and uppercase `SKILL.md`), and end with valid flat-YAML `<!-- meta:start/end -->` Backmatter (`constitution/**`, `spec/**`, `docs/**`). Artifacts marked `mutability: frozen` or `mutability: sealed` are protected against silent post-seal mutation; enforced by `scripts/check-invariants.sh` and pre-commit/CI checks.
- **Strict 3-Part Public SemVer:** Public manifests, tags, and `CHANGELOG.md` use strictly 3-part SemVer (`a.b.c`, optional `-rc.N`); 4-part internal staging counters (`a.b.c.d`) NEVER leak into public manifests.

## 6. Harness Plugin & Sidecar Fallback Contingency

Galdra's primary operating model is a **harness-agnostic CLI + open-standard `constitution/` directory** consumed directly by any terminal, editor, or AI coding harness. If an upstream AI harness restricts raw shell execution, enforces plugin-only tool discovery, or requires synchronous in-process hook interception, Galdra activates a two-tier fallback contingency without altering the Go core:

- **Tier A — Thin Intra-Harness Plugin Adapter (Opt-In, Out-of-Core):** A separate, downstream harness plugin wraps `constitution/` skills and invokes the compiled `galdra` static binary as its `< 5 ms` fail-closed hook sensor (`exit 2` on policy denial). The plugin owns zero domain compilation logic and MUST pass the 5-surface verification gates in `constitution/engagement/prx/plugin-verification-gates/SKILL.md`.
- **Tier B — External Sidecar Drivers (`galdra-<driver>` on `PATH`):** Domain-specific integrations (e.g., forge APIs, external MCP bridges, or TypeScript UI adapters) run as separate sidecar executables invoked over JSON stdin/stdout under the identical `0 / 1 / 2` diagnostic triad (`spec/cli-and-errors.md`). Removing a plugin or sidecar degrades cleanly back to pure `galdra` CLI execution with zero loss of core invariants.

## 7. Navigation Map

- **Specifications:** `spec/cli-and-errors.md` · `spec/distribution-and-ci.md`
- **Constitution Axioms:** `constitution/axioms/system-topologies.md` · `constitution/axioms/meta-engineering.md` · `constitution/axioms/epistemic-layers.md` · `constitution/axioms/separation-of-powers.md` · `constitution/axioms/document-substrate.md`
- **Causal Decisions & Execution Radar:** `docs/adr/0001-unified-root-topology.md` · `docs/execution-graph/goals.md`

<!-- meta:start -->
```yaml
id: GALDRA-ARCHITECTURE
title: "Galdra — Architecture Overview"
node_type: hub
layer: infometria
mutability: living
domain: galdra
created_at_utc: 2026-12-19T03:05:00Z
updated_at_utc: 2026-12-19T03:05:00Z
governed_by:
  - "constitution/axioms/system-topologies.md"
  - "constitution/axioms/document-substrate.md"
  - "constitution/infometria/architecture-overview/SKILL.md"
depends_on:
  - "docs/adr/0001-unified-root-topology.md"
status: active
```
<!-- meta:end -->
