# Hooks Surface & Lifecycle Map Specification

> Upward: `ARCHITECTURE.md` · Scope: authoritative orthogonal contract (`docs/spec-graph/hooks-lifecycle-map.md`) cataloging every active, deprecated, and retired Galdra Git hook and harness lifecycle hook, their exact invocation cadences, debounce rules, wire I/O contracts, fail-open vs. fail-closed boundaries, and automated drift detection enforced by `galdra hook doctor`.

## 1. Contract Scope, Surface & Compatibility Policy

- **Bounded Surface (`[OBSERVED]`):** Governs the complete hook execution plane across both Git repository hooks (`.githooks/*`) and AI coding harness lifecycle manifests (`hooks.json` in Antigravity named-block format and Claude nested `{"hooks": ...}` format), plus the deterministic verifier `galdra hook doctor` and installer `galdra hook install` / `scripts/install.sh`. Consumers are human operators, AI coding agents, CI runners, and harness plugin packagers. Upstream anchors: `ARCHITECTURE.md`, `docs/spec-graph/cli-and-errors.md`, `docs/spec-graph/distribution-and-ci.md`, and `docs/spec-graph/self-update-and-harness-sync.md`.
- **Versioning & Compatibility Rule:** Adding new active canonical hooks or tightening `galdra hook doctor` retired-mechanism detectors is backward-compatible within Epoch `v2.x` when valid native Go installations and unrelated third-party sibling hooks continue passing with `exit 0`. Retiring an active hook surface MUST mark it `retired` in Section 5 before adding fail-closed rejection in `galdra hook doctor`.

## 2. Harness Lifecycle Hook Surface (Six Canonical Events)

Galdra recognizes strictly six canonical harness event names (`SessionStart`, `PreInvocation`, `PostInvocation`, `PreToolUse`, `PostToolUse`, `Stop`). Any unknown event name fails closed in `galdra hook doctor`.

- **`PreInvocation` (`active`, native Go):**
  - *Entrypoint:* `<prefix>/bin/galdra hook pre-invocation` (registered inside named block `"galdra-pr-review"` by `galdra hook install` and `scripts/install.sh`).
  - *Cadence & Debounce Contract:* Fires on harness invocation turn setup; evaluates `invocationNum == 0` and checks user prompt intent against PR review/preview/short anchors (`prIntentRe`), resolving Git workspace roots from `GALDRA_REPO_DIR`, `cwd`, and `workspacePaths`.
  - *Wire I/O & Failure Mode:* Reads JSON from `stdin`. Returns `{}\n` (`exit 0`, silent pass) for non-matching prompts or non-Git workspaces; returns `{"injectSteps":[{"systemMessage":{"systemMessage":"..."}}]}` (`exit 0`) injecting `[GALDRA PR REVIEW CONTEXT]` when active. Fail-open on read-only lookup misses so unrelated sessions never stall.
- **`Stop` (`active`, native Go):**
  - *Entrypoint:* `<prefix>/bin/galdra hook stop` (registered inside `"galdra-pr-review"`).
  - *Cadence & Debounce Contract:* Runs strictly when `terminationReason == "NO_TOOL_CALL"` and `continuationActive == false` (never during intermediate tool turns). Audits assistant PR review responses whenever `[GALDRA PR REVIEW CONTEXT]` or PR review intent is active.
  - *Wire I/O & Failure Mode:* Returns `{}\n` (`exit 0`) on compliant or non-PR responses; returns `{"decision":"continue","reason":"..."}` (`exit 0`) blocking turn close when invariants `(a)`–`(f)` fail (tree abbreviation, width cap, Markdown tables, unreplaced `[SYNTHESIS REQUIRED]`, missing Anti-PM-Blind identity/problem sentence, or missing `[FORMAL]` bounds on `.go`/`.lean`/`.sh` changes).
- **`SessionStart` (`active`, portable POSIX wrapper over native Go binary):**
  - *Entrypoint:* `scripts/galdra-session-hook.sh` invoking `<galdra> update --check --json`.
  - *Cadence & Debounce Contract:* Runs once at harness session startup; exits `0` silently when `CI=true` or `CI=1`, honors the 24h TTL cache in `internal/updater`, and prints one concise `[GALDRA UPDATE AVAILABLE]` notice solely when `state == "UPDATE_AVAILABLE"`.
  - *Failure Mode:* Strictly fail-open (`exit 0`) on offline networks, missing binary, or corrupt cache so harness startup never blocks (`docs/spec-graph/self-update-and-harness-sync.md`).
- **`PreToolUse` (`active`, native Go — Two-Boundary Sovereign Gate):**
  - *Entrypoint:* `<prefix>/bin/galdra hook pre-tool-use` (registered under `"galdra-pr-review"` with matcher `"run_command|call_mcp_tool"` by `galdra hook install` and `scripts/install.sh`).
  - *Cadence & Trust Boundaries:* Evaluates every shell or MCP tool call before execution. Separates Boundary 1 (`git_release_key`: `git push`, `gh pr create/merge`, release tags) from Boundary 2 (`outbound_action_key`: MCP `destructiveHint: true` or `readOnlyHint: false`, external outbound mutations) against mode-`0600` `.galdra/sovereign-keys.local` with zero public defaults.
  - *Wire I/O & Failure Mode:* Strictly fail-closed (`{"decision":"deny","reason":"err_sovereign_key_required: ..."}`) when local keys are absent, permissions exceed `0600`, keys cross boundaries, keys appear only in untrusted tool/HTML payloads, Boundary 2 lacks a pre-flight preview, or a single-use human-turn token (`O_CREATE|O_EXCL` marker in `.galdra/.sovereign-used.local/`) was already consumed. Returns `{}\n` silently for read-only tools and valid single-use human authorizations.
- **`PostInvocation`, `PostToolUse` (`reserved` for native Go gates):**
  - Recognized as valid harness schema event names for sibling plugins and upcoming native Go hygiene gates.
  - `PostToolUse` with wildcard matcher `"*"` is **strictly forbidden** (`zero_dead_wildcard_hooks` in `galdra hook doctor`) because un-scoped post-tool hooks fire dead overhead on every tool call.

## 3. Git Repository Hook Surface (`.githooks/`)

Installed into target repositories via `scripts/install.sh --install-hooks <repo>` (setting local `core.hooksPath=.githooks`):

```text
.githooks/
├── pre-commit         # active | fail-closed | builds tmp galdra, runs ci + dag check + pr preview
├── commit-msg         # active | fail-closed | 5-dim contract, .c/.d, Causal Order, DCO, tree check
├── post-commit        # active | fail-open   | runs galdra hook sec-surfaces --update
└── tree-no-abbrev.sh  # active | fail-closed | helper invoked by commit-msg rejecting abbrev globs
```

- **`.githooks/pre-commit` (`active`, fail-closed `exit 2`):** Compiles a temporary static binary from `./cmd/galdra`, executes `galdra ci --base origin/main --head HEAD` (or `HEAD..HEAD` without remote), then `galdra dag check --staged`, then `galdra pr preview --staged`.
- **`.githooks/commit-msg` (`active`, fail-closed `exit 2`):** Enforces 5-dimension commit anatomy (`Problem:`, `Applied Solution:`, `Algorithmic Radius:`, `Methodology Used:`, `Empirical Proof:`, `Artifact Delta Inventory:`), `Operation: modification (.c) | addition (.d)`, `Causal Order: stg -> dev -> critic -> sec`, odometer coordinate `(a.b.c[.d])`, DCO `Signed-off-by:`, and `.githooks/tree-no-abbrev.sh`. Merge/Revert bypass applies ONLY when `.git/MERGE_HEAD` or `.git/REVERT_HEAD` physically exists on disk.
- **`.githooks/post-commit` (`active`, fail-open `exit 0`):** Invokes `galdra hook sec-surfaces --update` silently to refresh gitignored `security-surfaces.md` while verifying Syncthing critical-sync safety.

## 4. Hook Execution Topology & Drift Boundaries

```text
Harness Config (~/.gemini/config/)
├─ hooks.json              ──► galdra-pr-review (active native Go)
└─ plugins/galdra/
   └─ hooks.json [DRIFT!]  ──► flagged by galdra hook doctor if
                               retired Python or duplicate events

Share Bundle (~/.local/share/galdra/)
├─ hooks.json              ──► canonical template + manifest.sha256
└─ skills/                 ──► decoupled Progressive Disclosure skills

Repository (.githooks/)
└─ pre-commit -> commit-msg -> post-commit
```

## 5. Authoritative Lifecycle Registry (`active` / `deprecated` / `retired`)

- **Active Surfaces (`status: active`):**
  - Native Go CLI hooks: `galdra hook pre-invocation`, `galdra hook pre-tool-use`, `galdra hook stop`, `galdra hook sec-surfaces`, `galdra hook install`, `galdra hook doctor`.
  - Portable update notifier: `scripts/galdra-session-hook.sh` (wraps `galdra update --check --json`).
  - Git hooks: `.githooks/pre-commit`, `.githooks/commit-msg`, `.githooks/post-commit`, `.githooks/tree-no-abbrev.sh`.
- **Deprecated Surfaces (`status: deprecated`):**
  - None currently active inside the repository; any future deprecation MUST record a replacement entrypoint and removal epoch here before transitioning to `retired`.
- **Retired & Prohibited Surfaces (`status: retired`, hard-blocked by `galdra hook doctor`):**
  - `scripts/galdra-pr-review-hook.py` and `scripts/test-pr-review-hook.sh` (deleted in `v2.0.0`, replaced 1:1 by `galdra hook pre-invocation` and `galdra hook stop`).
  - `galdra_harness_guard.py` and legacy `"galdra-lifecycle"` Python hook blocks inside installed plugin `hooks.json` files (retired legacy Python guard; replaced by native Go binary hooks).
  - Any `python` or `python3` command wired inside a Galdra hook block or referencing a Galdra hook script.
  - Deprecated Antigravity wire key `"ephemeralMessage"` anywhere in a `hooks.json` manifest (superseded by `injectSteps[].systemMessage`).
  - Dead wildcard `"matcher": "*"` on `PostToolUse`.
  - Duplicate Galdra event registrations across multiple blocks in one `hooks.json` or conflicting across `<dir>/hooks.json` and `<dir>/plugins/galdra/hooks.json`.
  - Unmapped Galdra hook commands outside the allowlisted active subcommands (`hook pre-invocation`, `hook pre-tool-use`, `hook stop`, `hook sec-surfaces`, `update`, or `galdra-session-hook.sh`).

## 6. Deterministic Verification (`galdra hook doctor` — 10-Check Contract) & Conformance Vectors

`galdra hook doctor [--hooks-file <path>] [--manifest <path>] [--json]` executes ten fail-closed checks (`exit 0` on all pass; `exit 2` with reason `err_hook_install_invalid` on any failure):

1. `hooks_json_exists_and_valid`: valid non-empty Antigravity named-block or Claude nested JSON.
2. `valid_event_names`: every event key is in the 6-event canonical allowlist.
3. `zero_dead_wildcard_hooks`: rejects `PostToolUse` with `"matcher": "*"`.
4. `command_binary_executable`: every handler executable resolves and holds executable mode bits.
5. `required_galdra_events`: both `PreInvocation` and `Stop` Galdra handlers are present.
6. `manifest_sha256_integrity`: verifies SHA-256 of every file in `manifest.sha256` when `--manifest` is supplied (`skip` otherwise).
7. `dry_run_protojson_probe`: invokes the configured `PreInvocation` command with benign JSON stdin and requires `{}` JSON stdout within `3s`.
8. `zero_retired_legacy_hooks`: blocks retired Python Galdra scripts (`galdra-pr-review-hook.py`, `galdra_harness_guard.py`, Python commands inside Galdra blocks), deprecated `ephemeralMessage` keys, and legacy drift in sibling `plugins/galdra/hooks.json` or parent `hooks.json`.
9. `zero_duplicate_galdra_hooks`: blocks duplicate Galdra registrations of the same event across blocks or conflicting primary vs. sibling `plugins/galdra/hooks.json`.
10. `canonical_galdra_commands_only`: rejects any Galdra hook handler invoking an unmapped or obsolete subcommand/script outside the active allowlist.

- **Positive Conformance Vector 1 (Clean Native Install):** `hooks.json` containing `"galdra-pr-review"` (`PreInvocation` -> `galdra hook pre-invocation`, `Stop` -> `galdra hook stop`) + valid `manifest.sha256` -> `ok: true`, `10/10` checks pass, `exit 0`.
- **Positive Conformance Vector 2 (Unrelated Sibling Python Plugin — Zero False Positive):** Clean `"galdra-pr-review"` block coexisting with non-Galdra sibling `"custom-helper"` executing `python3 /path/to/helper.py` -> `ok: true`, `exit 0` (`zero_retired_legacy_hooks` scopes Python rejection strictly to Galdra-owned blocks/scripts).
- **Negative Conformance Vector 1 (Retired Python Guard):** Block `"galdra-lifecycle"` or any handler invoking `python3 ./hooks/galdra_harness_guard.py` or `galdra-pr-review-hook.py` -> `zero_retired_legacy_hooks: fail`, `exit 2`.
- **Negative Conformance Vector 2 (Sibling Plugin Drift):** Clean `<dir>/hooks.json` accompanied by stale `<dir>/plugins/galdra/hooks.json` invoking `galdra_harness_guard.py` -> `zero_retired_legacy_hooks: fail`, `exit 2`.
- **Negative Conformance Vector 3 (Deprecated Key / Duplicate / Unmapped Command):** Manifest containing `"ephemeralMessage"`, two separate Galdra `PreInvocation` blocks, or `galdra legacy-guard` -> fails respective check, `exit 2`.

## 7. Traceability & Cross-Spec Links

- **Upstream & Sibling Specs:** `ARCHITECTURE.md`, `docs/spec-graph/cli-and-errors.md`, `docs/spec-graph/distribution-and-ci.md`, `docs/spec-graph/self-update-and-harness-sync.md`, `docs/spec-graph/causal-flow-and-feature-map.md`.
- **Automated Enforcement Suites:** `internal/hook/doctor.go`, `internal/hook/doctor_test.go`, `internal/hook/install_test.go`, `internal/hook/pr_review_test.go`, and `scripts/test-adversarial-docker.sh`.

<!-- meta:start -->
```yaml
id: GALDRA-SPEC-HOOKS-LIFECYCLE-MAP
title: "Hooks Surface & Lifecycle Map Specification"
node_type: spec
layer: infometria
mutability: living
domain: galdra
created_at_utc: 2026-12-25T22:50:00Z
updated_at_utc: 2026-12-26T01:05:00Z
governed_by:
  - "ARCHITECTURE.md"
  - "docs/axioms-graph/separation-of-powers.md"
  - "docs/spec-graph/cli-and-errors.md"
  - "docs/spec-graph/distribution-and-ci.md"
status: active
```
<!-- meta:end -->
