# CLI Surface & Tri-State Error Specification

> Scope: Orthogonal technical specification governing Galdra's `0 / 1 / 2` exit-code triad, dual-channel `stdout`/`stderr` JSON contract, neutral `internal/diag` package boundary, and single-registry `Help == Dispatch` CLI architecture in `internal/cli` and `cmd/galdra`.

## 1. Tri-State Exit-Code Contract (`0 / 1 / 2`)

Galdra separates coarse process control flow (POSIX exit codes) from machine-readable domain semantics (frozen `snake_case` `reason` enums) so CI pipelines, shell compositions, and fail-closed agent hooks can route outcomes deterministically without parsing prose:

- **`exit 0` (Success):** All requested operations and invariants succeeded. Caller may proceed.
- **`exit 1` (`KindRuntime` — Unexpected Runtime / Infrastructure Failure):** OS I/O failure, disk exhaustion, host permission fault, unexpected network timeout, or internal runtime panic/bug. Caller alerts or retries cautiously with backoff.
- **`exit 2` (`KindContract` — Deterministic Contract / Policy Violation, Fail-Closed):** Unknown command, invalid flag, missing required argument, `.galdra` syntax error, DAG cycle, path traversal or symlink escape, locked phase collision, or audit failure. Caller MUST NOT blind-retry and MUST fix input/state or deny the operation.

## 2. Dual-Channel Stream Purity (`stdout` vs. `stderr`)

- **`stdout` Purity:** Reserved exclusively for valid machine-readable JSON payloads (when `--json` is active or for JSON-native verbs) or clean human help/version output on `exit 0`. Zero diagnostic logs, warnings, or stack traces MAY be written to `stdout`. On any non-zero exit (`1` or `2`), `stdout` MUST contain **zero bytes**.
- **`stderr` Structured Diagnostic Payload:** On any non-zero exit (`1` or `2`), `cmd/galdra/main.go` serializes exactly one single-line JSON object onto `stderr`:

```json
{
  "ok": false,
  "command": "compile",
  "reason": "err_syntax_invalid",
  "message": "unexpected token '}' at line 4, column 12",
  "hint": "run 'galdra init --help' or close the block before line 4",
  "line": 4,
  "column": 12
}
```

- **Field Stability Law:** `ok` (boolean `false`), `command` (string), `reason` (frozen `snake_case` enum), and `message` (human-readable diagnostic prose) are required on every error object. Actionable remediation guidance (`hint`) and source coordinates (`file`, `line`, `column`) are optional and omitted when empty (`omitempty`). Downstream automation MUST key strictly on `reason` and exit code, never on `message` or `hint` prose.

## 3. Neutral `internal/diag` Package & Exit Boundary

- **Zero `os.Exit` Outside `cmd/galdra/`:** Packages under `internal/` MUST NEVER invoke `os.Exit`, `log.Fatal`, or write directly to `os.Stdout`/`os.Stderr`. `cmd/galdra/main.go` delegates to a testable `run(args []string, stdout, stderr io.Writer) int` function and is the sole location calling `os.Exit(run(...))`.
- **Zero-Import Neutrality:** `internal/diag` MUST NOT import any sibling `internal/*` package. Every domain package returns `*diag.Error` carrying `Kind` (`KindRuntime` or `KindContract`), `Reason`, `Message`, and optional source span (`File`, `Line`, `Column`).
- **Fail-Closed State Idempotence:** Any operation terminating with `exit 2` (`KindContract`) MUST leave persistent filesystem state untouched (zero partial files or half-applied mutations).

## 4. Frozen `snake_case` `reason` Catalog

Every error emitted by Galdra maps to a registered `snake_case` identifier in `internal/diag`. Once graduated to `v1.0.0`, published identifiers are frozen under SemVer Major compatibility:

- **CLI & Dispatch (`KindContract`, `exit 2`):** `err_unknown_command`, `err_invalid_flag`, `err_missing_required_arg`, `err_unexpected_arg`.
- **Compiler & Syntax (`KindContract`, `exit 2` — additive `internal/interpreter`):** `err_syntax_invalid`, `err_cycle_detected`, `err_undefined_symbol`, `err_invalid_template_arg`, `err_unknown_phase`.
- **Runtime & Policy (`KindContract`, `exit 2` — additive `internal/engine`):** `err_phase_already_exists`, `err_not_initialized`, `err_path_escape`, `err_policy_violation`.
- **Governance, Judiciary & Anti-Dilution (`KindContract`, `exit 2` — `internal/guard`):** `err_dag_immutability_violation`, `err_dag_ancestry_violation`, `err_topology_mismatch`, `err_airgap_violation`, `err_constitution_duplication`, `err_backmatter_invalid`, `err_blast_radius_exceeded`, `err_opsec_leak`, `err_critic_seal_invalid`, `err_arch_cycle`, `err_anti_dilution`, `err_fsm_transition_invalid`, `err_tree_abbreviated`, `err_operation_purity_violation`, `err_zone_violation`, `err_semantic_drift`, `err_origin_unwitnessed`, `err_stale_base`, `err_hook_install_invalid`, `err_sync_drift`, `err_sovereign_key_required`.
- **Infrastructure & Environment (`KindRuntime`, `exit 1`):** `err_io`, `err_network`, `err_rate_limit`, `err_substrate_missing`, `err_substrate_failed`, `err_internal`.

## 5. Single-Registry `Help == Dispatch` Contract (`internal/cli`)

- **Single Source of Truth:** All CLI verbs, short descriptions, usage templates, accepted local flags, and handler bindings MUST be declared once in a programmatic registry inside `internal/cli`. Static hand-written `help.go` text detached from the command dispatcher is strictly prohibited.
- **Universal `-h` / `--help` Contract:** Every registered command and subcommand MUST honor `-h` and `--help`, rendering registry-derived usage onto `stdout` with `exit 0` and zero side effects (honoring `--json` when passed).
- **Live Registered Command Surface (`internal/cli`):**
  - `galdra help [command] [--json]` — Renders usage documentation derived directly from the live command registry (`exit 0`; unknown topic returns `exit 2` with `err_unknown_command`).
  - `galdra version [--json]` — Emits strict 3-part SemVer metadata (`version`, `commit`, `build_date`) injected via `-ldflags` (`exit 0`, zero 4-part strings).
  - `galdra init (<tipo> <project> | --sovereign-keys [--dir <repo>]) [--dry-run] [--json]` — Materializes kernel-confined (`os.OpenRoot`) topology workspaces with atomic two-pass preflight or interactively provisions mode-`0600` gitignored `.galdra/sovereign-keys.local` with zero public defaults.
  - `galdra doctor [--json]` — Audits host substrate tool availability (`git`, `make`, `go`, `actionlint`, `zizmor`).
  - `galdra audit [dir] [--mode normative] [--json]` — Runs 4-zone Markdown/Backmatter, skill-namespace, and DSM modularity checks.
  - `galdra ci [--base <ref>] [--head <ref>] [--skip <stage,...>] [--proceed-anyway] [--json]` — Executes the local-==CI verification microkernel.
  - `galdra cd [--json]` — Emits the CD promotion readiness boundary contract.
  - `galdra dag` (`galdra dag check`, `galdra dag graph`, `galdra dag prune`) — Enforces DAG immutability, OPSEC quarantine, P-18 anti-dilution, `stg -> prx` FSM, Empirical PR Bounds, and Mermaid/DOT commit graph rendering.
  - `galdra pr` (`galdra pr preview`, `galdra pr review`, `galdra pr short`, `galdra pr scoreboard`) — Renders the Canonical PR Identity Card, Adaptive Bimodal Semantic Leaf Diff (`--leaf-literal-max`, default `5` lines literal vs. `> 5` lines synthesis, `--leaf-mode`), zero-wrap compact indexed tree + zero-indent leaf cards (`--layout cards|inline`), `no-color.org`/`clig.dev` `micro`-style ANSI semantic type palette (`--color auto|always|never`), `[FORMAL]` equations/theorems block, Empirical PR Bounds verdict, optional `git range-diff`, offline-safe `gh pr view` metadata, `--out <path>` export, `< 5s` executive `galdra pr short` cards with `<= 50`-col box-drawing DAGs, and pure-projection `galdra pr scoreboard` with optional `--sync-pendences`.
  - `galdra update [--check|--prompt|--apply] [--force-check] [--api-url <url>] [--prefix <dir>] [--json]` — Checks releases with 24h TTL and applies SHA-256 verified upgrades.
  - `galdra adopter [--ledger <path>] [--config <path>] [--online] [--api-url <url>] [--json]` — Reads the zero-DB sovereign `adopters.jsonl` ledger and local adopter config, with optional passive GitHub Releases `download_count` aggregation.
  - `galdra hook` (`galdra hook pre-invocation`, `galdra hook pre-tool-use`, `galdra hook stop`, `galdra hook sec-surfaces`, `galdra hook doctor`, `galdra hook install`) — Executes native Go harness PreInvocation/PreToolUse/Stop hooks over stdin/stdout JSON (including fail-closed two-boundary sovereign authorization), updates local `.gitignore`-quarantined `security-surfaces.md` while verifying Syncthing `.stignore` Critical Off-Git Mobile Sync safety, and cryptographically verifies installed Antigravity/Claude `hooks.json` against `manifest.sha256` (`exit 2` fail-closed on tampering).
- **Causal Flow & Feature Map:** End-to-end downward causal spine, lateral `[FALLBACK]` anti-happy-path edges, and full feature map are formalized in `docs/spec-graph/causal-flow-and-feature-map.md`.
- **Additive Future Surface (`[AUTHORIAL]` Planned Minors):** `compile`, `init`, `update` (and subsequent `audit`, `ingest`) register additively into the same `internal/cli` registry without modifying existing exit codes, JSON envelopes, or help generation mechanics.
- **Parity Fitness Check:** Automated unit tests in `internal/cli` and `cmd/galdra` MUST verify that every dispatched command appears in `galdra help --json`, every documented command dispatches cleanly, unknown commands/flags fail closed with `exit 2` and zero `stdout` bytes, and `grep` across `internal/` confirms zero `os.Exit` calls.

<!-- meta:start -->
```yaml
id: GALDRA-SPEC-CLI-ERRORS
title: "CLI Surface & Tri-State Error Specification"
node_type: spec
layer: infometria
mutability: living
domain: galdra
created_at_utc: 2026-12-19T03:05:00Z
updated_at_utc: 2026-12-25T05:24:00Z
governed_by:
  - "skills/infometry/error-protocol/SKILL.md"
  - "docs/axioms-graph/document-substrate.md"
  - "docs/adr-graph/semantic-leaf-diff-and-pr-review-contract.md"
  - "docs/adr-graph/branch-only-engineering-and-personal-features-isolation.md"
depends_on:
  - "ARCHITECTURE.md"
status: active
```
<!-- meta:end -->
