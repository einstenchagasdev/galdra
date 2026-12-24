# Control Plane & Substrate Orchestration Specification

> Upward: [[ARCHITECTURE]] · Scope: Orthogonal technical specification (`[AUTHORIAL]` target for `v1.0.0`, anchored to `[OBSERVED]` genesis `cmd/galdra`, `internal/diag`, and `internal/cli`) governing Galdra's top-level CLI control plane (`doctor`, `audit`, `ci`, `cd`, `dag`, `pr`), strict acyclic substrate orchestration (`make`, `git`, `docker`, linters), fail-closed missing-tool handling with explicit non-certified skip semantics, and executable conformance test vectors.

## 1. Contract Scope, Surface & Compatibility Policy

* **Bounded Surface:** This specification governs the operational command plane where the `galdra` static binary acts as the single control plane orchestrating repository-local leaf substrates (`Makefile` targets, `git`, `actionlint`, `zizmor`, `govulncheck`, `docker`, and `scripts/install.sh`) across human terminals, local Git hooks, and GitHub Actions runners.
* **Out-of-Scope Delegation:** Base exit codes (`0 / 1 / 2`), `stdout`/`stderr` JSON stream purity, `internal/diag` neutrality, and `Help == Dispatch` registry mechanics are governed by [[spec/cli-and-errors]]. Build flags, release packaging, and SLSA/clean-room requirements are governed by [[spec/distribution-and-ci]]. Read-only child-system directory layouts are governed by [[spec/child-topologies]].
* **Versioning & Compatibility Policy:** All subcommand names, long flags, JSON envelope keys, and `reason` enums frozen in this specification follow SemVer Major compatibility once `v1.0.0` is tagged. Adding new optional flags or additive JSON fields is backward-compatible (Minor); removing/renaming commands, changing default fail-closed exit codes, or breaking JSON field types requires a Major bump.

## 2. Concrete Command, Interface & Wire Surface

All control-plane verbs register inside `internal/cli` alongside `[OBSERVED]` `help` and `version`, inheriting `--json` output support and the `0 / 1 / 2` exit triad.

```text
galdra doctor [--json]
galdra audit <dir> [--mode auto|normative] [--json]
galdra ci [--base <ref>] [--head <ref>] [--skip <stage,...>] [--proceed-anyway] [--json]
galdra cd [--json]
galdra dag check --base <ref> --head <ref> [--json]
galdra dag graph [--format ansi|mermaid|d2] [--range <rev>] [-o <path>]
galdra pr preview --base <ref> --head <ref> [--format terminal|github-summary]
```

* **`galdra doctor [--json]` (Read-Only):** Inspects local operator readiness—active `core.hooksPath`, repository-local Git identity, SSH commit/tag signing configuration (`gpg.format`, `commit.gpgsign`, `user.signingkey`), and availability of leaf substrate binaries (`go`, `make`, `git`, `gh`, `actionlint`, `zizmor`, `docker`) on `PATH`. Never reads private key material.
* **`galdra audit <dir> [--mode auto|normative] [--json]` (Read-Only):** Executes zero-token structural and document-substrate invariants against `<dir>` (zero external Go deps, zero `os.Exit` in `internal/`, zero `//go:embed` of `constitution/`, Line-1 `# H1`, Zero-Table Markdown, valid flat-YAML Backmatter, unique `id:`, and child-system topology conformance per [[spec/child-topologies]]).
* **`galdra ci [--base <ref>] [--head <ref>] [--skip <stage,...>] [--proceed-anyway] [--json]` (Read-Only Orchestration):** Runs the full local/CI verification pipeline in deterministic order: leaf `make` build/test recipes (`fmt`, `vet`, `test`, `build`), `galdra audit .`, `galdra dag check`, `actionlint`, and `zizmor --offline --persona=regular`. Defaults `--base` to `origin/main` and `--head` to `HEAD`.
* **`galdra cd [--json]` (Strict Pre-Release Orchestration):** Runs strict pre-release verification with **zero skip overrides permitted**: `zizmor --persona=pedantic --no-ignores`, leaf `make dist`, reproducible double-build SHA-256 comparison, and clean-room `debian:trixie-slim` Docker validation of `scripts/install.sh` (2x idempotency + zero-residue uninstall).
* **`galdra dag check --base <ref> --head <ref> [--json]` (Read-Only):** Runs the DAG Forest Ranger over `<base>..<head>` using read-only `git` commands—blocking retroactive mutation or deletion of `mutability: sealed` / `frozen` files, enforcing append-only `## Critic Verdict Log` sections on `*-prx.md`, verifying hotfix ancestry on `release/*` branches, and blocking `stage/*` or 4-part SemVer leaks in public manifests.
* **`galdra dag graph [--format ansi|mermaid|d2] [--range <rev>] [-o <path>]` (Read-Only / Optional File Output):** Projects the coupled three-lane causal graph (ADRs + Git Merkle DAG + `execution-graph` nodes) in topological left-to-right order to `stdout` (or `-o <path>` when explicitly requested).
* **`galdra pr preview --base <ref> --head <ref> [--format terminal|github-summary]` (Read-Only):** Audits `<base>..<head>` for `git diff --check` hygiene, DCO `Signed-off-by:` trailers, cryptographic commit signature status, and touched sensitive surfaces (`.github/`, `scripts/`, `constitution/`, `spec/`), embedding a Mermaid DAG slice. `--format github-summary` outputs Markdown suitable for `>> "$GITHUB_STEP_SUMMARY"` under least-privilege `contents: read`.
* **Idempotency & Side-Effect Declaration:** `doctor`, `audit`, `dag check`, `pr preview`, and `dag graph` (without `-o`) are strictly read-only and idempotent. `ci` and `cd` may write only to ephemeral `/tmp` or `dist/` build directories and MUST NEVER mutate tracked Git files or `~/.gitconfig`.

## 3. Concrete Output Topologies & Causal Flows

Galdra enforces a strict top-down **Directed Acyclic Graph (DAG)** between triggers, the `galdra` control plane, and leaf substrates.

```text
[TRIGGERS]                      [CONTROL PLANE]            [LEAF SUBSTRATES]
                                                           ┌─▶ make (fmt, vet, test, build, dist)
Human terminal ───────────────┐                            ├─▶ git (config, diff, log, merge-base, tag)
.githooks/pre-commit ─────────┼─▶ galdra <verb> ───────────┼─▶ actionlint / zizmor / govulncheck
.github/workflows/ci.yml ─────┤   (cold CI: go run)        ├─▶ docker (debian:trixie-slim)
.github/workflows/release.yml ┘                            └─▶ scripts/install.sh (cold bootstrap)

ACYCLICITY LAW: galdra ──▶ leaf substrate (ALLOWED) | leaf substrate ─[X]─▶ galdra (FORBIDDEN)
```

* **Cold-CI Bootstrap Flow:** On a fresh GitHub Actions runner where `~/.local/bin/galdra` is not yet installed, `.github/workflows/ci.yml` builds or invokes `go run ./cmd/galdra ci` once; from that point onward, `galdra` owns orchestration and invokes `make`, `git`, and linters as pure leaf substrates.
* **Structured JSON Report Envelope (`--json` on `exit 0`):**

```json
{
  "ok": true,
  "command": "ci",
  "certified": true,
  "skipped_stages": [],
  "stages": [
    {"name": "make-test", "status": "pass", "duration_ms": 840},
    {"name": "dag-check", "status": "pass", "duration_ms": 42}
  ]
}
```

## 4. Deterministic Error Taxonomy, Exit Codes & Edge-Case Semantics

* **Inherited Exit Triad:** Success returns `0`, unexpected runtime/environment faults return `1` (`KindRuntime`), and deterministic contract/policy violations return `2` (`KindContract`) with zero bytes on `stdout` and one JSON object on `stderr` per [[spec/cli-and-errors]].
* **Missing Substrate Handling (Zero Panics, Fail-Closed Default):** When a required leaf substrate binary is absent from `PATH` or returns an OS execution error, `galdra` MUST NEVER panic; by default it fails closed with `exit 1` and `reason: "err_substrate_missing"` naming the missing tool in `message`.
* **Explicit Skip & Interactive Proceed-Anyway Semantics (`ci` Only):**
  * **Flag-Based Skip (`--skip <stage>`):** Permits bypassing named non-core local stages (e.g., `--skip zizmor`) during deliberate local iteration. The command MUST set `"certified": false`, list every bypassed stage under `"skipped_stages"`, and emit an explicit `UNCERTIFIED` banner in human output—never presenting a skipped run as a clean pass.
  * **Interactive Proceed-Anyway (`--proceed-anyway` or TTY prompt):** In an interactive human terminal (`isatty(stdin)` and `--json` inactive), `galdra ci` MAY offer a fail-closed `[y/N]` prompt to proceed past a missing optional substrate; defaulting to `N` (`exit 1`). In non-interactive CI (`CI=true`, non-TTY, or `--json`), prompts are strictly disabled and missing substrates fail closed immediately with `exit 1`.
  * **Strict `cd` Lock:** `galdra cd` MUST reject `--skip` and `--proceed-anyway` with `exit 2` (`err_invalid_flag`); pre-release certification cannot be bypassed.
* **Additive Frozen `reason` Identifiers:**
  * `err_substrate_missing` (`KindRuntime`, `exit 1`): Required external leaf binary absent from `PATH`.
  * `err_substrate_failed` (`KindRuntime`, `exit 1`): External leaf process terminated unexpectedly due to environment/OS fault.
  * `err_dag_immutability_violation` (`KindContract`, `exit 2`): Retroactive modification or deletion of a `sealed`/`frozen` artifact or non-append-only Critic log.
  * `err_dag_ancestry_violation` (`KindContract`, `exit 2`): Missing `main` hotfix ancestry or leaked `stage/*` / 4-part SemVer tag.

## 5. Normative Invariants & Enforcement Rules

* **Strict Acyclicity (`MUST NOT`):** Leaf `Makefile` targets (`fmt`, `vet`, `test`, `build`, `dist`) MUST NOT invoke `galdra` recursively; enforced by `galdra audit` static inspection of `Makefile` and CI tests.
* **Zero Silent Green (`MUST`):** Any `ci` execution that skips a stage MUST emit `certified: false` (JSON) or `UNCERTIFIED` (terminal); enforced by `internal/cli` unit tests.
* **Zero `//go:embed` Coupling (`MUST NOT`):** Control-plane packages (`internal/guard` and `internal/gitx`, `internal/pr`) MUST inspect repository files at runtime and MUST NOT embed `constitution/` into the compiled binary; enforced by `galdra audit`.
* **Least-Privilege GitHub Actions Integration (`MUST`):** Workflows invoking `galdra ci` and `galdra pr preview --format github-summary` MUST operate under `permissions: contents: read` with `fetch-depth: 0`; enforced by `actionlint` and `zizmor`.

## 6. Executable Conformance Test Vectors

* **Vector 1 (Positive — Clean `ci` Run):** Given a compliant repository with all substrates on `PATH` -> `galdra ci --json` exits `0` with `{"ok":true,"command":"ci","certified":true,"skipped_stages":[]}` on `stdout` and `0` bytes on `stderr`.
* **Vector 2 (Negative — Missing Substrate Fail-Closed):** Given `PATH` lacking `zizmor` and non-TTY stdin -> `galdra ci --json` exits `1`, writes `0` bytes to `stdout`, and emits `{"ok":false,"command":"ci","reason":"err_substrate_missing",...}` on `stderr`.
* **Vector 3 (Positive — Explicit Skip Honesty):** Given `PATH` lacking `zizmor` -> `galdra ci --skip zizmor --json` exits `0` with `"certified":false` and `"skipped_stages":["zizmor"]`.
* **Vector 4 (Negative — `cd` Rejects Skip):** `galdra cd --skip docker` exits `2`, writes `0` bytes to `stdout`, and emits `reason: "err_invalid_flag"` on `stderr`.
* **Vector 5 (Negative — Retroactive Sealed Mutation in `t.TempDir()`):** Given a synthetic Git repo where commit 2 edits 1 line of a `mutability: sealed` Markdown file -> `galdra dag check --base HEAD~1 --head HEAD --json` exits `2` with `reason: "err_dag_immutability_violation"`.
* **Vector 6 (Negative — Non-Interactive Prompt Suppression):** Given `CI=true` and missing `actionlint` -> `galdra ci` MUST NOT block waiting on stdin and MUST exit `1` immediately.

## 7. Traceability & Cross-Spec Offload Map

* **Governing Architecture & Axioms:** [[ARCHITECTURE]] · [[constitution/axioms/system-topologies]] · [[constitution/axioms/document-substrate]]
* **Sibling Specifications:** [[spec/cli-and-errors]] · [[spec/distribution-and-ci]] · [[spec/child-topologies]]
* **Automated Enforcement Targets:** `internal/cli/*_test.go`, `internal/guard/guard_test.go`, `internal/pr/preview_test.go`, and `.github/workflows/ci.yml`.

<!-- meta:start -->
```yaml
id: GALDRA-SPEC-CONTROL-PLANE
title: "Control Plane & Substrate Orchestration Specification"
node_type: spec
layer: infometria
mutability: living
domain: galdra
created_at_utc: 2026-12-19T12:32:00Z
updated_at_utc: 2026-12-19T12:32:00Z
governed_by:
  - "skills/infometry/spec/SKILL.md"
  - "docs/axioms-graph/document-substrate.md"
depends_on:
  - "ARCHITECTURE.md"
  - "docs/spec-graph/cli-and-errors.md"
  - "docs/spec-graph/distribution-and-ci.md"
status: active
gate_receipt:
  source_approval: "approved (2026-12-19: GALDRA-SPEC-CLI-ERRORS, GALDRA-SPEC-DISTRIBUTION-CI, GALDRA-AXIOM-SYSTEM-TOPOLOGIES, GALDRA-ARCHITECTURE)"
  human_go: "approved (2026-12-19: visual anchor Rev 1 + 2-spec deterministic split, 1 at a time)"
  overrides: "Context Budget calibrated to 100-320 target / 400 hard cap per operator Gate 0B calibration"
```
<!-- meta:end -->