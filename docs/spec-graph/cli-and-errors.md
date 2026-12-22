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
  "line": 4,
  "column": 12
}
```

- **Field Stability Law:** `ok` (boolean `false`), `command` (string), `reason` (frozen `snake_case` enum), and `message` (human-readable diagnostic prose) are required on every error object. Source coordinates (`file`, `line`, `column`) are omitted when not applicable (`omitempty`). Downstream automation MUST key strictly on `reason` and exit code, never on `message` prose.

## 3. Neutral `internal/diag` Package & Exit Boundary

- **Zero `os.Exit` Outside `cmd/galdra/`:** Packages under `internal/` MUST NEVER invoke `os.Exit`, `log.Fatal`, or write directly to `os.Stdout`/`os.Stderr`. `cmd/galdra/main.go` delegates to a testable `run(args []string, stdout, stderr io.Writer) int` function and is the sole location calling `os.Exit(run(...))`.
- **Zero-Import Neutrality:** `internal/diag` MUST NOT import any sibling `internal/*` package. Every domain package returns `*diag.Error` carrying `Kind` (`KindRuntime` or `KindContract`), `Reason`, `Message`, and optional source span (`File`, `Line`, `Column`).
- **Fail-Closed State Idempotence:** Any operation terminating with `exit 2` (`KindContract`) MUST leave persistent filesystem state untouched (zero partial files or half-applied mutations).

## 4. Frozen `snake_case` `reason` Catalog

Every error emitted by Galdra maps to a registered `snake_case` identifier in `internal/diag`. Once graduated to `v1.0.0`, published identifiers are frozen under SemVer Major compatibility:

- **CLI & Dispatch (`KindContract`, `exit 2`):** `err_unknown_command`, `err_invalid_flag`, `err_missing_required_arg`, `err_unexpected_arg`.
- **Compiler & Syntax (`KindContract`, `exit 2` — additive `internal/interpreter`):** `err_syntax_invalid`, `err_cycle_detected`, `err_undefined_symbol`, `err_invalid_template_arg`, `err_unknown_phase`.
- **Runtime & Policy (`KindContract`, `exit 2` — additive `internal/engine` & `internal/cli`):** `err_phase_already_exists`, `err_not_initialized`, `err_path_escape`, `err_policy_violation`, `err_not_found`.
- **Self-Updater & Integrity (`KindContract`, `exit 2` — `internal/updater`):** `err_invalid_semver`, `err_asset_missing`, `err_sha256_mismatch`.
- **Infrastructure & Environment (`KindRuntime`, `exit 1`):** `err_io`, `err_network`, `err_rate_limit`, `err_internal`.

## 5. Single-Registry `Help == Dispatch` Contract (`internal/cli`)

- **Single Source of Truth (`Help == Dispatch` Zero-Drift Guarantee):** All CLI verbs, short descriptions, usage templates, accepted local flags, subcommands, and handler bindings MUST be declared once inside `Commands()` in `internal/cli/cli.go`. Both `galdra help` (human overview) and `galdra help --json` (machine-readable introspection schema) iterate exclusively over `Commands()`, and `TestHelpDispatchParityAndTopic` in `internal/cli/cli_test.go` enforces at test time that every registered command and subcommand is live-dispatched and documented with zero static drift. Static hand-written `help.go` text detached from the command dispatcher is strictly prohibited.
- **Genesis Surface (`v0.0.0` Core):**
  - `galdra help [command] [--json]` — Renders usage documentation derived directly from the live command registry (`exit 0`; unknown topic returns `exit 2` with `err_unknown_command`).
  - `galdra version [--json]` — Emits strict 3-part SemVer metadata (`version`, `commit`, `build_date`) injected via `-ldflags` (`exit 0`, zero 4-part strings).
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
updated_at_utc: 2026-12-19T03:05:00Z
governed_by:
  - "constitution/infometria/error-protocol/SKILL.md"
  - "constitution/axioms/document-substrate.md"
depends_on:
  - "ARCHITECTURE.md"
status: active
```
<!-- meta:end -->
