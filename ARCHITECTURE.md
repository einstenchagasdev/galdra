# Galdra — Architecture Overview

> Scope: Living present-tense system map (`v2.8.0`, Revision 15) for **Galdra**—a closed deterministic harness for agentic Forward Deployed Engineering (FDE) that contains stochastic LLM chaos via Chameleon trust rooting, Singularity causal ablation ($\Delta^- \prec \Delta^{\leftrightarrow} \prec \Delta^+$), linear/Pareto convergence, Lean 4 differential proofs, and adversarial verification, backed by a zero-dependency Go 1.27 microkernel and decoupled open-standard skill constitution.

## 1. System Overview, Regime & Epistemic Status

- **Architecture Version & Regime:** `v2.8.0` (Revision 15, `live_operational_map` on Epoch `v2.0.0` sterilized trajectory). All root governance files, `10` flat Go packages under `internal/`, `cmd/galdra`, non-tautological Lean 4.37.1 kernel (`proofs/GaldraCore.lean`), curated English monographs (`research/`), repo-native hooks and CI workflows (`.githooks/`, `.github/workflows/`), installers and clean-room Docker harnesses (`scripts/`), normative skills (`skills/`), specification/ADR/axiom graphs (`docs/`), and execution graph (`stg-prx-graphs/`) are `[OBSERVED]` repository artifacts.
- **System Purpose:** Galdra turns unconstrained stochastic coding agents into a closed deterministic FDE engine—separating pre-contract host-native trust adaptation (`/chameleon`) from post-contract causal ablation (`/singularity`), selecting winners ($x^*$) via untouched control baselines $A(x)$ and falsifiable holdout oracles, and enforcing every boundary mechanically through a zero-dependency static Go microkernel (`CGO_ENABLED=0`), differentially coupled Lean 4 proofs, `44/44` clean-room adversarial Docker probes, and a decoupled progressive-disclosure Markdown constitution (`docs/`, `skills/`, `stg-prx-graphs/`).

## 2. Full Unified Directory Tree (Revision 15)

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
├── .gitignore
├── .github/
│   ├── ISSUE_TEMPLATE/
│   │   ├── adopter-register.yml
│   │   ├── bug-report.yml
│   │   ├── config.yml
│   │   ├── feature-proposal.yml
│   │   └── qa-finding.yml
│   └── workflows/
│       ├── ci.yml
│       └── adopter-registry.yml
├── .githooks/
│   ├── commit-msg
│   ├── post-commit
│   ├── pre-commit
│   └── tree-no-abbrev.sh
├── cmd/
│   └── galdra/
│       └── main.go
├── internal/
│   ├── cli/         # Single-registry Help==Dispatch CLI surface
│   ├── diag/        # Zero-import 0/1/2 diagnostic triad & err_* enums
│   ├── engine/      # Kernel-confined (os.OpenRoot) atomic workspace engine
│   ├── gitx/        # Deterministic Git CLI runner with bounded timeouts
│   ├── guard/       # DAG Forest Ranger, OPSEC, Bounds, FlowFSM, Semantics
│   ├── hook/        # Native Go PreInvocation/PreToolUse/Stop, Sec & Doctor
│   ├── interpreter/ # Pure 0-I/O lexer, parser, and topology compiler
│   ├── pr/          # PR preview, review, <5s short, [FORMAL], scoreboard, adopter
│   ├── substrate/   # Local == CI verification microkernel & doctor
│   └── updater/     # SHA-256 verified self-updater with 24h TTL
├── proofs/
│   └── GaldraCore.lean
├── manifest/
│   ├── I.md
│   ├── II.md
│   ├── III.md
│   ├── IV.md
│   └── V.md
├── research/
│   ├── README.md
│   ├── 01-cartesian-genealogical-graphs-and-bounded-exponentiality.md
│   ├── 02-probabilistic-contingency-chains.md
│   ├── 03-causal-algorithms-asymptotic-oracles-and-galdra-algebra.md
│   ├── 04-bayesian-sre-prism-graphs-and-resolution-economics.md
│   ├── 05-singularity-fde-operators.md
│   └── 06-fde-trust-and-operating-models.md
├── scripts/
│   ├── check-invariants.sh
│   ├── galdra-session-hook.sh
│   ├── install.sh
│   ├── test-adversarial-docker.sh
│   ├── test-dag-guard.sh
│   ├── test-updater-docker.sh
│   └── test-user-side-external-dag-docker.sh
├── docs/
│   ├── axioms-graph/
│   ├── spec-graph/
│   └── adr-graph/
├── skills/
│   ├── delivery/
│   ├── engagement/
│   ├── infometry/
│   └── skill-builder/
└── stg-prx-graphs/
    ├── goals.md
    ├── v0/
    ├── v1/
    └── v2/
```

## 3. Coarse-Grained Codemap & Macro Rationales

- **Root Governance & Operational Surface (`README.md`, `ARCHITECTURE.md`, `AGENTS.md`, `SECURITY.md`, `CHANGELOG.md`, `LICENSE`, `Makefile`, `go.mod`):** Establishes the public engineering interface, single-entrypoint agent contract, security posture, and `Local == CI` verification recipes; governed by `docs/adr-graph/0001-unified-root-topology.md`.
- **Repo-Native CI, Issue Forms, Hooks & Verification Scripts (`.github/ISSUE_TEMPLATE/`, `.github/workflows/ci.yml`, `.github/workflows/adopter-registry.yml`, `.githooks/*`, `scripts/*`):** Enforces zero-duplicate branch CI concurrency (Actions v7 SHA-pinned), serialized zero-DB adopter registration, atomic POSIX installation with fail-closed `galdra hook doctor`, `44` clean-room Docker adversarial checks, and `9` user-side external OSS DAG checks (`tailscale/golink`); see `docs/spec-graph/distribution-and-ci.md`.
- **CLI Entrypoint & Diagnostics (`cmd/galdra/main.go`, `internal/diag/`, `internal/cli/`):** Confines `os.Exit` exclusively to `cmd/galdra/main.go`, shares zero-import typed errors (`0 / 1 / 2` triad, frozen `err_*` codes) via `internal/diag/`, and enforces single-registry `Help == Dispatch` parity across all verbs (`help`, `version`, `init`, `doctor`, `audit`, `ci`, `cd`, `dag`, `pr`, `update`, `adopter`, `hook`) in `internal/cli/`; see `docs/spec-graph/cli-and-errors.md`.
- **Pure Compiler & Confined Runtime (`internal/interpreter/`, `internal/engine/`, `internal/gitx/`, `internal/updater/`):** Separates 0-I/O pure parsing (`internal/interpreter/`) from kernel-confined `os.OpenRoot` atomic writes (`internal/engine/`), bounded Git subprocess invocation (`internal/gitx/`), and checksummed upgrades (`internal/updater/`).
- **Governance Judiciary & Formal Proofs (`internal/guard/`, `internal/substrate/`, `proofs/GaldraCore.lean`):** Enforces 4-zone Markdown/Backmatter integrity, OPSEC quarantine (`PENDENCES.md`, `security-surfaces.md`, `personal-features/`), Empirical PR Bounds (`<= 10` semantic files, `<= 400` added SLOC) plus the monotonic total file-size ratchet, DSM modularity (`<= 12` flat packages under `internal/`, currently `10/12`, enforced by `internal/guard/archmath.go` + `internal/substrate/topology.go`), live Semantic Conservation (exported Go surface + frozen write-scope containment + stale-base CAS), and `5` non-tautological Lean 4.37.1 theorems (`proofs/GaldraCore.lean`, `0 sorryAx`) verified bit-for-bit against Go via `internal/guard/lean_differential_test.go`.
- **PR Intelligence & Zero-DB Telemetry (`internal/pr/`):** Implements `galdra pr preview`, `galdra pr review`, sub-5-second `galdra pr short` with `<= 50`-col box-drawing DAGs, automatic `[FORMAL]` equations/theorem extraction, `go/scanner` `micro`-style Go diff coloring, pragmatic robotic post-`alakazam` receipts, pure-projection Own vs. Third-Party vs. Upstream `galdra pr scoreboard`, and zero-DB `adopters.jsonl` parsing (`galdra adopter`).
- **Native Go Harness Hook Kernel (`internal/hook/`):** Eliminates Python runtime coupling by executing `< 5ms` in-process `PreInvocation`, fail-closed Two-Boundary Sovereign `PreToolUse` (`galdra hook pre-tool-use`, mode-`0600` zero-default `.galdra/sovereign-keys.local`), and 6-invariant `Stop` auditing (including Anti-PM-Blind `(e)` and `[FORMAL]` `(f)`), atomic `DeltaSigma` `security-surfaces.md` synchronization with Syncthing `.stignore` Critical Off-Git Mobile Sync verification, and Gaia-inspired dual-schema (`antigravity` + `claude`) programmatic `galdra hook doctor`.
- **Decoupled Normative Constitution & Execution Graphs (`docs/`, `skills/`, `stg-prx-graphs/`):** Keeps axioms, orthogonal specs, causal ADRs, modular `SKILL.md` skills, and versioned `*-stg.md`/`*-prx.md` receipts strictly outside compiled Go packages.

## 4. Hard Subsystem Boundaries & Runtime Dataflow

- **Decoupled Binary-vs-Constitution Boundary:** Go packages under `cmd/` and `internal/` MUST NOT embed (`//go:embed`) Markdown constitution or skill files at compile time.
- **Zero `os.Exit` Outside `cmd/galdra/` & Zero-Import `internal/diag/`:** All internal packages return values or `*diag.Error`; `internal/diag/` imports zero sibling `internal/*` packages.
- **Package Count Ceiling (`<= 12` flat packages):** `internal/` currently houses `10/12` flat packages (`cli` split into 6 files `<= 400` LOC each, `diag`, `engine`, `gitx`, `guard`, `hook`, `interpreter`, `pr`, `substrate`, `updater`), enforced mechanically by `internal/guard/archmath.go` (`MaxInternalFlatPackages = 12`) and `internal/substrate/topology.go`.
- **Primary Flow:** See `docs/spec-graph/causal-flow-and-feature-map.md` for the canonical downward box-drawing causal spine (`stg -> dev -> critic -> sec -> ci -> pr -> alakazam -> main`) and lateral anti-happy-path `[FALLBACK]` edges.

## 5. Architectural Invariants & DAG Forest Ranger Enforcement

- **Zero External Go Dependencies:** `go.mod` declares strictly `0` third-party `require` or `replace` entries (`CGO_ENABLED=0` reproducible static builds).
- **Fail-Closed `0 / 1 / 2` Exit Triad & Stream Purity:** `exit 0` clean stdout, `exit 1` runtime JSON stderr (`0` stdout bytes), `exit 2` fail-closed contract JSON stderr (`0` stdout bytes).
- **OPSEC Quarantine + Critical Off-Git Mobile Sync:** `PENDENCES.md`, `security-surfaces.md`, `personal-features/`, `*.local.md`, and `*.private.md` are blocked from Git staging (`err_opsec_leak`, `exit 2`) while `.stignore` verification ensures active Syncthing peers do not drop `security-surfaces.md` or `PENDENCES.md` (`err_sync_drift`, `exit 2`).
- **DAG Immutability & 3-Part Public SemVer:** `mutability: frozen`/`sealed` nodes cannot be silently mutated; public manifests and `galdra version` emit strictly 3-part SemVer.

## 6. Harness Plugin & Sidecar Fallback Contingency

Galdra operates primarily as a harness-agnostic static Go CLI + decoupled `skills/` directory with native `galdra hook` sensors registered in `hooks.json` and cryptographically checked by `galdra hook doctor`. Downstream harness plugins or `galdra-<driver>` sidecars wrap the compiled binary over JSON stdin/stdout without altering Go core invariants.

## 7. Navigation Map

- **Specifications:** `docs/spec-graph/cli-and-errors.md` · `docs/spec-graph/distribution-and-ci.md` · `docs/spec-graph/hooks-lifecycle-map.md` · `docs/spec-graph/causal-flow-and-feature-map.md` · `docs/spec-graph/control-plane-and-substrates.md` · `docs/spec-graph/child-topologies.md`
- **Axioms:** `docs/axioms-graph/system-topologies.md` · `docs/axioms-graph/meta-engineering.md` · `docs/axioms-graph/epistemic-layers.md` · `docs/axioms-graph/separation-of-powers.md` · `docs/axioms-graph/document-substrate.md`
- **Causal Decisions, Research & Execution Radar:** `docs/adr-graph/sota-base-fundamentals-history-root-and-thesis-kill.md` · `docs/adr-graph/mathematical-sterilization-and-zero-trust-kernel.md` · `docs/adr-graph/trichotomy-wave-quarantine-and-course-fsm.md` · `docs/adr-graph/heuristic-compression-and-mature-proof-criterion.md` · `docs/adr-graph/cookieless-media-transcription-cascade.md` · `docs/adr-graph/singularity-fde-order.md` · `docs/adr-graph/chameleon-fde-lifecycle.md` · `docs/adr-graph/issue-arena-and-routing.md` · `manifest/I.md` (`I`–`V`) · `research/README.md` · `stg-prx-graphs/v2/2-stg.md` · `stg-prx-graphs/goals.md`
