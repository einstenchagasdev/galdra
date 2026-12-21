# Self-Update Finite State Machine & Harness Sync Specification

> Scope: Orthogonal technical specification (`node_type: spec`, `layer: infometria`) defining Galdra's deterministic self-update finite state machine (`internal/updater/`), interactive TTY upgrade prompt, Antigravity (`agy`) `SessionStart` sync hook (`scripts/galdra-session-hook.sh`), and the empirical happy-path + adversarial Docker verification ledger (`scripts/test-updater-docker.sh`).

## 1. Formal Finite State Machine & Guarantees

Let the updater operate as a deterministic finite state machine $M = (Q, \Sigma, \delta, q_0)$ with states $Q = \{\texttt{SKIP\_NON\_INTERACTIVE}, \texttt{CACHE\_FRESH}, \texttt{UP\_TO\_DATE}, \texttt{UPDATE\_AVAILABLE}, \texttt{VERIFY\_FAILED}, \texttt{UPGRADED}, \texttt{OFFLINE\_DEGRADED}\}$:

- **Zero Automation Disruption:** Whenever `CI=true`, `--json`, or non-TTY I/O holds, interactive prompting transitions unconditionally to `SKIP_NON_INTERACTIVE` (zero blocking stdin reads).
- **Zero Daily Latency:** Local TTL cache (`~/.cache/galdra/update-check.json`, default 24h) transitions to `CACHE_FRESH` with zero network I/O when `now - checked_at < 24h` and cached version is not newer.
- **Anti-Downgrade Order Invariant:** Strict 3-part SemVer comparison rejects 4-part or malformed versions (`exit 2`) and transitions any `remote <= local` release to `UP_TO_DATE` (zero downgrades).
- **Fail-Closed Cryptographic Integrity:** Before mutating `<prefix>/bin/galdra`, `Apply` downloads `SHA256SUMS` and the platform binary, computing SHA-256 in memory; any mismatch transitions to `VERIFY_FAILED` (`exit 2`, `err_update_sha256_mismatch`) leaving the installed binary byte-identical.
- **Atomic Replacement & Offline Resilience:** Verified binaries commit via same-directory `CreateTemp` + `Sync` + `Chmod(0755)` + `os.Rename`. Network errors or corrupt cache JSON transition to `OFFLINE_DEGRADED` (`exit 0` on read-only check / `SessionStart` hook) so offline harnesses never stall.

## 2. Harness Sync Integration (`agy` SessionStart)

`scripts/galdra-session-hook.sh` runs non-blockingly at Antigravity `SessionStart`, exits immediately when `CI=true`, invokes `galdra update --check --json`, and prints a single concise notice (`[GALDRA UPDATE AVAILABLE] <cur> -> <new>`) strictly when `state == "UPDATE_AVAILABLE"`.

## 3. Infometric Empirical Test Ledger (`scripts/test-updater-docker.sh`)

All six behavioral and adversarial scenarios were empirically observed inside a disposable non-root `agy-sandbox:trixie` Docker container (`[OBSERVED]` 2026-12-21):

- **Scenario 1 — Tampered SHA-256 Attack (Risk Reduction):** Serving a malicious payload whose digest mismatches `SHA256SUMS` exited `2` (`VERIFY_FAILED`) and preserved the installed `1.0.0` binary untouched.
- **Scenario 2 — Downgrade Attack `v0.9.0` (Risk Reduction):** Advertising `v0.9.0` against installed `1.0.0` returned `UP_TO_DATE` with zero binary mutation.
- **Scenario 3 — Non-TTY / `CI=true` Silence (Reliability):** Invoking `galdra update --prompt` under `CI=true` returned `SKIP_NON_INTERACTIVE` with zero blocking prompts.
- **Scenario 4 — Corrupt Cache & Offline Network (Resilience):** Corrupting `~/.cache/galdra/update-check.json` with an unreachable endpoint exited `0` cleanly in `scripts/galdra-session-hook.sh` without blocking harness startup.
- **Scenario 5 — Happy Path `agy` Hook + Interactive `[y/N]` Upgrade (Behavior Gain):** `scripts/galdra-session-hook.sh` emitted `[GALDRA UPDATE AVAILABLE] 1.0.0 -> v1.1.0`; confirming `y` verified SHA-256, atomically replaced `/sandbox/.local/bin/galdra`, and `galdra version --json` reported `1.1.0`.
- **Scenario 6 — 24h TTL Cache Hit (Efficiency Gain):** Immediate re-check against an unreachable endpoint returned `CACHE_FRESH` with zero network call.

<!-- meta:start -->
```yaml
id: GALDRA-SPEC-SELF-UPDATE-HARNESS-SYNC
title: "Self-Update Finite State Machine & Harness Sync Specification"
node_type: spec
layer: infometria
mutability: living
domain: galdra
created_at_utc: 2026-12-21T23:54:00Z
updated_at_utc: 2026-12-21T23:54:00Z
governed_by:
  - "docs/axioms-graph/separation-of-powers.md"
  - "docs/spec-graph/distribution-and-ci.md"
status: active
```
<!-- meta:end -->
