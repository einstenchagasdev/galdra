---
name: infometry-error-protocol
description: "Establishes the institutional error-signaling protocol governing the deterministic 0/1/2 POSIX exit-code triad, dual-channel stdout/stderr JSON purity, frozen snake_case reason identifiers, and zero os.Exit outside cmd/. Activate when designing, implementing, or auditing CLI/DSL exit codes, structured error payloads, fail-closed hook denials, or cross-package diagnostic boundaries."
---

# Error Protocol Skill — Tri-State Exit Codes & Stream Purity

> Scope: Timeless institutional error-signaling protocol (`layer: infometria`, `mutability: living`) establishing POSIX/harness lineage, the deterministic `0 / 1 / 2` exit-code triad, dual-channel `stdout`/`stderr` JSON purity, frozen `snake_case` semantic identifiers, and runtime boundary laws shared across CLIs, DSLs, sidecars, and hooks.

## Skill Binding

```yaml
trigger: "Designing, implementing, or auditing CLI/DSL exit codes, structured error payloads, fail-closed hook denials, or cross-package diagnostic boundaries"
galdra_primitives:
  - "galdra help --json"
  - "galdra version --json"
cognitive_scope: "Universal Error-Signaling Transport Architect — enforce 0/1/2 exit triad, stdout/stderr JSON isolation, frozen snake_case reason enums, zero os.Exit outside cmd/, and neutral internal/diag decoupling without duplicating per-project error catalogs"
exit_gate: "Tri-state exit contract (0/1/2), zero stdout bytes on error, single-object JSON stderr payloads, frozen snake_case reason codes, and zero os.Exit calls outside cmd/ verified by Tier 1 negative tests"
```

## 1. Historical Lineage & Systems Rationale

Process error signaling is a settled systems-engineering invariant built on four historical lessons:

1. **Unix 8-Bit Asymmetry:** POSIX `exit(status)` / `wait()` preserves only 8 bits (`0..255`). Mapping `0` to singular success and `1..255` to plural failure enables deterministic shell composition (`cmd1 && cmd2 || fallback`).
2. **POSIX / GNU Tri-State Ranges:** Classic tools (`grep`, `diff`, POSIX shells) reserve `0` (success), `1` (generic/unexpected runtime failure), `2` (usage, syntax, or contract error), `126` (non-executable), `127` (not found), and `128 + N` (kernel signal `N`).
3. **The BSD `sysexits.h` Lesson:** Encoding domain taxonomies inside numeric ranges (`64..78`) fails composition across evolving ecosystems. Across POSIX, RFC 9457 (HTTP Problem Details), and gRPC, the durable architecture is strict separation: **integers for coarse control-flow routing, frozen symbolic strings for domain semantics**.
4. **Fail-Closed Agentic Harnesses:** Synchronous guard hooks must distinguish a crashed runtime (`exit 1`, infrastructure fault) from an intentional policy/invariant denial (`exit 2`, deterministic `deny`). Unifying CLIs, DSLs, CI gates, and hooks on `exit 2` creates one consistent control plane.

## 2. Three Orthogonal Signaling Channels

Every executable mechanism, CLI, DSL compiler, sidecar driver, or guard hook governed by Galdra MUST separate signaling into three orthogonal channels:

```text
Channel 1 — Exit Code (Coarse Control-Flow Routing for OS / CI / Orchestrator):
- exit 0 : Success — all invariants satisfied; caller may advance.
- exit 1 : Unexpected Runtime / Infrastructure Failure (KindRuntime) — I/O fault,
           OS permission error, network timeout, or internal bug; caller alerts or
           retries cautiously.
- exit 2 : Deterministic Contract / Policy Violation (KindContract, Fail-Closed) —
           invalid syntax, unknown command/flag, DAG cycle, path escape, locked phase,
           or audit failure; caller MUST NOT blind-retry and MUST fix input/state.

Channel 2 — Semantic Identifier (Machine-Readable Contract):
- Frozen snake_case enum in JSON field "reason" (e.g., err_syntax_invalid,
  err_cycle_detected, err_policy_violation).
- Human-readable prose lives strictly in "message" and may evolve freely without
  breaking automated callers.

Channel 3 — Stream Hygiene (Unix Pipeline Separation):
- stdout : Reserved exclusively for valid machine-readable data payloads or help/version
           output on exit 0. MUST emit 0 bytes on exit != 0.
- stderr : Reserved exclusively for a single JSON diagnostic object on exit != 0:
           {"ok":false,"command":"...","reason":"err_...","message":"..."}
```

## 3. Architectural Runtime Boundary Laws

1. **Zero `os.Exit` Outside `cmd/`:** Internal packages (`internal/*`) MUST NEVER terminate the process or write directly to process `stdout`/`stderr`. They return typed error values carrying `Kind` (`KindRuntime` vs. `KindContract`), `Reason`, `Message`, and optional source coordinates (`File`, `Line`, `Column`).
2. **Single Entry-Point Translation:** Only `cmd/<binary>/main.go` (invoking a testable `run(args, stdout, stderr) int` function) translates returned errors into `exit 0 / 1 / 2` and serializes the diagnostic JSON object onto `stderr`.
3. **Neutral Diagnostic Package (`internal/diag`):** Core domain packages (CLI registry, parsers, engines, auditors) MUST NOT import error structs from sibling adapter packages. Centralize diagnostics in `internal/diag` with **zero internal package imports**.
4. **Fail-Closed State Idempotence:** Any operation terminating with `exit 2` MUST leave persistent disk state and lockfiles completely unchanged (zero partial writes).

## 4. Universal Law vs. Domain Catalog Separation

- **Universal Transport Law (this skill):** Fixed once in `constitution/infometria/error-protocol/SKILL.md` and inherited via `governed_by:`. Teams MUST NOT re-litigate `0 / 1 / 2`, `stdout`/`stderr` purity, or `snake_case` `reason` structure per project.
- **Domain Error Catalog (per-system `spec/`):** Concrete `err_*` enumerations and recovery rules belong inside each system's orthogonal specification (`spec/cli-and-errors.md`). Upon graduating to `v1.0.0`, published `err_*` reasons freeze as part of the public contract $S(v)$.

## 5. Tier 1 Verification & Negative Limits

- **Mandatory Negative Tests:** Every CLI/DSL slice MUST include deterministic Tier 1 tests proving: (a) invalid inputs, unknown flags, policy breaches, or path escapes return `exit 2`, emit valid single-object JSON with a frozen `err_*` `reason` on `stderr`, and leak **zero bytes** to `stdout`; and (b) unexpected OS/runtime faults return `exit 1` rather than masquerading as contract denials.
- **Negative Operational Limit:** Distinguishing expected contract collisions (e.g., `ENOTDIR` or missing required file -> `exit 2`) from unexpected OS I/O faults (disk full / permission denied -> `exit 1`) requires explicit error-wrapping discipline at every boundary in `internal/engine` and `cmd/`.

<!-- meta:start -->
```yaml
id: GALDRA-INF-ERROR-PROTOCOL-SKILL
title: "Error Protocol Skill — Tri-State Exit Codes & Stream Purity"
node_type: leaf
layer: infometria
mutability: living
domain: galdra
created_at_utc: 2026-12-19T03:05:00Z
updated_at_utc: 2026-12-19T03:05:00Z
governed_by:
  - "docs/axioms-graph/document-substrate.md"
  - "docs/axioms-graph/meta-engineering.md"
status: active
```
<!-- meta:end -->
