# Git-Native Zero-DB Adopter Ledger and Pure-Projection Problem Scoreboard

> Upward: `ARCHITECTURE.md` · Scope: normative telemetry-sovereignty, adopter-ledger, and problem-scoreboard architecture establishing (a) the orphan Git branch `registry/adopters` zero-DB adopter ledger with serialized GitHub Actions and passive GitHub Releases `download_count` aggregation, and (b) the pure-projection `Own vs. Third-Party vs. Upstream` problem scoreboard over `stg-prx-graphs/` with fail-closed witness verification and idempotent local `PENDENCES.md` synchronization.

- **Status:** Accepted
- **Date:** 2026-12-25
- **Decision Class:** Class 2 (Reversible Telemetry, Registry & Governance Projection Architecture)
- **Named Decision Maker:** Staff Systems Architect (Galdra Core Maintainer)
- **Authority:** Human Sovereign Signatory (`docs/axioms-graph/separation-of-powers.md`)

## Y-Statement Executive Summary

In the context of measuring genuine third-party Galdra adoption and tracking distinct solved problems (`own`, `third_party`, `upstream`) without introducing external database infrastructure, vendor lock-in, background phone-home telemetry, or scoreboard inflation via slice splitting, we decided for **a Git-Native Zero-DB Orphan Branch Ledger (`registry/adopters:adopters.jsonl`) with Serialized Opt-In GitHub Actions, Passive GitHub Releases `download_count` Aggregation, and a Pure-Projection Problem Scoreboard (`BuildScoreboard` + `SyncPendencesScoreboard`)** and neglected both an external serverless database ($H_1$) and offline Git contributor numbering ($H_3$), to achieve verifiable zero-PII adoption accounting, strict split-invariant problem metrics, and full alignment with Go Transparent Telemetry (`go.dev/doc/telemetry`), accepting GitHub Actions issue-triggered serialization latency for new registrations.

## Context & Drivers

- `[EMPIRICAL]` Go Transparent Telemetry (`go.dev/doc/telemetry`) establishes that trustworthy developer-tool telemetry must be strictly opt-in, publish its complete collection schema openly, avoid silent background network calls, and never collect personally identifiable information (PII).
- `[EMPIRICAL]` Maintaining an external serverless database introduces long-lived API secrets, third-party hosting dependencies, billing/availability failure modes, and a mutable off-repo trust boundary that contradicts Galdra's zero-dependency sovereign architecture.
- `[OBSERVED]` Counting sealed `*-prx.md` receipts naively inflates problem-solved metrics whenever one engineering problem is refracted across multiple `.d` slices, and allows unverified `third_party` or `upstream` claims unless every non-`own` origin is backed by an auditable witness.
- **Ranked Drivers:** (1) Zero external databases, zero third-party Go dependencies, and zero PII storage; (2) Strictly monotonic, race-free, publicly auditable adopter numbering; (3) Split-invariant (`scoreboard_split_invariant`) and witness-enforced (`diag.ReasonOriginUnwitnessed`) problem accounting derived purely from sealed `stg-prx-graphs/` receipts.

## Analysis of Competing Hypotheses (ACH)

- **H1 (Rejected — External Serverless Database such as Cloudflare D1, Supabase, or DynamoDB):** Good: sub-second concurrent writes and SQL queries. Bad: introduces external hosting credentials, vendor lock-in, recurring operational maintenance, opaque off-repo state, and a wider secret-management blast radius. Rejected as incompatible with Galdra's zero-DB sovereign substrate.
- **H2 (Chosen — Orphan Git Branch `registry/adopters` + Opt-In Issue Workflow + Passive Releases `download_count` + Pure-Projection Scoreboard):** Good: zero external infrastructure or secrets beyond ephemeral `GITHUB_TOKEN`; every adopter entry is an append-only, cryptographically chained Git commit containing only `sha256("galdra-adopter-v1:" + sender_id)`; passive download totals come from public GitHub Releases `assets[].download_count` only when explicitly requested; the problem scoreboard is a pure, deterministic projection over sealed `stg-prx-graphs/**/*-prx.md` receipts with idempotent local `PENDENCES.md` synchronization. Bad: registration requires a GitHub account and serialized GitHub Actions execution (a few seconds).
- **H3 (Rejected — Offline Git Contributor Numbering from Commit History):** Good: requires zero workflow automation. Bad: conflates code contributors with CLI adopters, exposes contributor email addresses (PII), and fails to count downstream users who adopt Galdra without opening pull requests.

## Decision Outcome

We adopt two coupled, zero-DB, offline-first subsystems under `internal/pr/` and `.github/`:

1. **Zero-DB Sovereign Adopter Ledger (`registry/adopters` + `internal/pr/adopter.go`):**
   - Opt-in registration is triggered via `.github/ISSUE_TEMPLATE/adopter-register.yml` (`labels: ["adopter-registration"]`) and executed by `.github/workflows/adopter-registry.yml`.
   - `ParseAdoptersJSONL` enforces strict `1..N` monotonicity, valid 64-character lowercase SHA-256 hex `id_hash`, and zero duplicate identities.
   - `NextAdopterNumber` deduplicates existing hashes idempotently, and `HashAdopterIdentity` computes deterministic salted hashes without storing PII.
   - `LoadLocalAdopter` reads optional `~/.config/galdra/adopter.json` offline (`nil, nil` when absent), while `FetchReleaseDownloads` aggregates GitHub Releases `assets[].download_count` strictly on explicit online invocation with a 5-second timeout and 4 MiB body limit.
2. **Pure-Projection Problem Scoreboard (`internal/pr/scoreboard.go`):**
   - `BuildScoreboard` walks `stg-prx-graphs/` in deterministic sorted order, includes only receipts with `mutability: sealed`, falls back to legacy filename stems and `own` origin when legacy receipts omit `problem_id`/`problem_origin`, and validates every declared origin via `guard.ParseProblemOrigin` (failing closed with `diag.ReasonOriginUnwitnessed` on unwitnessed `third_party`/`upstream` or maintainer-spoofed `third_party`).
   - Receipts sharing identical `problem_id` increment `SliceCount` without inflating `TotalDistinctProblems` (`scoreboard_split_invariant`).
   - `RenderScoreboard` emits prose and bullet lists with zero Markdown tables, and `SyncPendencesScoreboard` updates strictly between `<!-- scoreboard:start -->` and `<!-- scoreboard:end -->` in local untracked `PENDENCES.md` with guaranteed idempotency (`T(T(x)) == T(x)`).

## Threat Model & Security Surface Delta ($\Delta\Sigma$)

- **Template Injection & Untrusted Issue Input:** Mitigated by never reading `github.event.issue.body` or `github.event.issue.title` in shell. Only GitHub-generated numeric `github.event.sender.id` and `github.event.issue.number` are passed via `env:` (zero `${{ ... }}` interpolation inside `run:`) and validated against `^[0-9]+$`.
- **Token Leakage (`artipacked`) & Excessive Permissions:** Mitigated by top-level `permissions: {}`, minimal job-level `permissions: { contents: write, issues: write }`, SHA-40 pinned `actions/checkout` with `persist-credentials: false`, and scoped `gh auth setup-git` pushing exclusively to `registry/adopters`.
- **Concurrency Races & Sybil Duplication:** Mitigated by top-level `concurrency: { group: adopter-registry, cancel-in-progress: false }` serializing all writes, deterministic `sha256("galdra-adopter-v1:" + sender_id)` identity hashing, and fail-closed `1..N` monotonicity checks in `ParseAdoptersJSONL`.
- **Scoreboard Gaming & Origin Spoofing:** Mitigated by `problem_id` deduplication (`scoreboard_split_invariant`) and fail-closed `diag.ReasonOriginUnwitnessed` rejection of unwitnessed or maintainer-spoofed `third_party` claims.
- **Security Surface Delta:** `Positive Hardening (Zero-DB Sovereign Ledger + Fail-Closed Origin Witnessing + Zizmor-Pedantic Workflow)`.

## Go Transparent Telemetry Alignment

- **Opt-In Only:** Zero silent phone-home or background network beacons; `galdra` remains 100% offline-first unless the operator explicitly invokes an online fetch or submits the opt-in registration issue.
- **Public Auditability:** Every ledger entry is inspectable in plain JSONL on the orphan `registry/adopters` branch, and every scoreboard count is deterministically recomputable from committed `stg-prx-graphs/` receipts.
- **Zero PII:** Only salted SHA-256 hashes of numeric GitHub IDs are persisted by default.

## Confirmation, Reversal Path & Review Trigger

- **Confirmation:** Verified by `go test -race ./internal/pr/...` (covering mixed origins, split invariance, fail-closed negative controls, idempotent `PENDENCES.md` sync, monotonic JSONL parsing, and local `httptest.NewServer` download aggregation), `actionlint`, and `zizmor --offline --persona=pedantic --no-ignores` with zero findings.
- **Reversal Path:** Supersede this ADR via signed PR; disable `.github/workflows/adopter-registry.yml` and archive `registry/adopters` without affecting any `main` history or `galdra` CLI offline functionality.
- **Review Trigger:** Re-evaluate if registered adopters exceed `100,000` lines in `adopters.jsonl` (warranting sharded JSONL buckets on `registry/adopters`) or if GitHub Actions introduces native `queue: max` schema support in `actionlint`.

## Causal Graph Links

- **Upward Architecture:** `ARCHITECTURE.md`, `docs/axioms-graph/separation-of-powers.md`
- **Sibling ADRs:** `docs/adr-graph/intermediate-branch-ci-flow-fsm-and-isolated-test-profiles.md`

<!-- meta:start -->
```yaml
id: GALDRA-ADR-GIT-NATIVE-ZERO-DB-ADOPTER-LEDGER
title: "Git-Native Zero-DB Adopter Ledger and Pure-Projection Problem Scoreboard"
node_type: adr
layer: infometria
mutability: living
domain: galdra
created_at_utc: 2026-12-25T03:30:00Z
updated_at_utc: 2026-12-25T03:30:00Z
governed_by:
  - "ARCHITECTURE.md"
  - "docs/axioms-graph/separation-of-powers.md"
status: active
```
<!-- meta:end -->
