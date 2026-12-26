# Distribution, CI/CD & DAG Forest Ranger Specification

> Scope: Orthogonal technical specification governing `CGO_ENABLED=0` static compilation, zero-dependency enforcement, Tier 1/2/3 verification, release packaging with decoupled skills/constitution delivery, CI supply-chain hardening, and DAG Forest Ranger repository invariants for Galdra `v2.0.0+`.

## 1. Static Build & Zero-Dependency Contract

- **Zero External Go Dependencies:** `go.mod` MUST contain zero third-party `require` blocks and zero `replace` directives pointing to external modules. Every runtime and CLI capability compiles exclusively against the Go standard library (`go 1.27+`).
- **Reproducible Static Compilation:** Release builds execute with deterministic flags so two independent clean builds produce byte-identical SHA-256 digests:

```sh
CGO_ENABLED=0 go build -trimpath -buildvcs=false \
  -ldflags="-s -w -buildid= -X main.version=${VERSION} -X main.commit=${COMMIT}" \
  -o dist/galdra ./cmd/galdra
```

- **Target Platforms:** Primary static build targets are `linux/amd64` and `linux/arm64` (portable across Linux VPS hosts, containers, and ARM64 terminals) with zero libc or Node.js runtime requirements.
- **Strict 3-Part Public SemVer:** Release tags (`vX.Y.Z` or `vX.Y.Z-rc.N`), `CHANGELOG.md`, and `version --json` emit strictly 3-part SemVer (`^\d+\.\d+\.\d+(-rc\.\d+)?$`). Four-part `.d` staging counters NEVER enter public manifests or binary version strings.

## 2. Three-Tier Verification Pipeline (`Local == CI`)

Galdra enforces identical mechanical checks locally (`Makefile`, `.githooks/pre-commit`, `galdra ci`) and in remote CI (`.github/workflows/ci.yml`):

- **Tier 1 — Mechanical Zero-Token Oracle (Every Commit & PR, `galdra ci`):**
  - Formatting check (`gofmt -l .` returns empty) and static analysis (`go vet ./...`).
  - Race-checked test suite (`go test -race -count=1 ./...`) including `Help == Dispatch` parity, `0 / 1 / 2` negative exit-code tests, `internal/gitx` unit tests, the Google Tricorder monotonic total file-size ratchet (`guard.monotonic_file_ratchet`), and the `< 50ms` Go-to-Lean differential and mutation oracle (`internal/guard/lean_differential_test.go` against `proofs/GaldraCore.lean`).
  - Live structural & semantic guards (`galdra audit .` + `galdra dag check`) enforcing the 4-zone + curated `research/` topology, `<= 12` flat `internal/` package cap (`internal/substrate/topology.go`), live `.c` AST surface conservation (`VerifyPatchSurfaceConservation`), frozen `write_scope` containment (`VerifyWriteScopeContainment`), and `Stale-Base Forbidden` CAS (`VerifyStaleBaseCAS`).
  - Workflow static security gates (`actionlint` and `zizmor --offline --persona=pedantic --no-ignores`) plus `govulncheck ./...` in CI (logged verbatim as `UNCERTIFIED` locally if host binary is absent).
- **Tier 2 — Clean-Room Integrated Closure (Pre-Release & Minor/Patch Seal):**
  - Executes inside a clean container (`debian:trixie-slim` or equivalent minimal Linux image) with zero pre-installed repo state.
  - Verifies double-build SHA-256 identity (`sha256sum` match across two independent `-trimpath` builds) and kernel verification of `proofs/GaldraCore.lean` (`5/5` inductive theorems, `0 sorryAx`, plus broken-theorem negative control).
  - Executes `44` clean-room adversarial red-team probes (`scripts/test-adversarial-docker.sh`: `35` attacks + `9` positive controls) proving fail-closed rejection of empty-header commit spoofing, fake `Merge ` prefix bypass without `.git/MERGE_HEAD`, malformed DCO trailers, 4-zone cross-format smuggling, sealed DAG tampering, P-18 Lean `sorry` / CI bypass / surviving-module silent test deletion, retired legacy Python hook removal, `security-surfaces.md` OPSEC force-staging, 1-byte `hooks.json` tampering, retired Python `galdra_harness_guard.py` / `ephemeralMessage`, and sibling `plugins/galdra/hooks.json` drift (`galdra hook doctor` 10-check contract per `docs/spec-graph/hooks-lifecycle-map.md`), native Go `galdra hook stop` Anti-PM-Blind/`[FORMAL]` violations, trunk `galdra dag prune` refusal, 2D `(c, d)` odometer `c=0` rejection, two-boundary sovereign key fail-closed/cross-boundary/prompt-injection/OPSEC/single-use probes (`galdra hook pre-tool-use` + `galdra init --sovereign-keys`), and missing-binary installer failure.
  - Executes `9` clean-room user-side external OSS DAG probes (`scripts/test-user-side-external-dag-docker.sh`) against an independent external Go repository (`tailscale/golink`), verifying non-destructive hook installation, `galdra pr short` latency (`< 100ms`), commit-msg enforcement, and lossless pre-main `galdra dag prune` + restore.
  - Verifies idempotent 2x installation via `scripts/install.sh` (`T(T(x)) == T(x)`), `SHA256SUMS` validation, binary + decoupled `skills/` materialization under `~/.local/`, and `--uninstall` leaving strictly zero residual files.
- **Tier 3 — Field / Real-World Proof (Post-Closure Only):**
  - Comparative field fire-tests executed post-seal and archived under `case-studies/<YYYY-MM-DD>-v<semver>/` (strictly excluded from compiled binaries and published release tarballs).

## 3. Release Packaging & Decoupled Skills Delivery

Because Go packages embed only minimal runtime assets and keep normative governance modular (`ARCHITECTURE.md`), release archives pair the static binary and normative skills atomically at packaging time:

- **Release Archive Contents (`galdra_<version>_<os>_<arch>.tar.gz`):**
  - `bin/galdra` — Static `CGO_ENABLED=0` binary.
  - `share/galdra/version.json` — Release SemVer, commit SHA, and build metadata.
  - `share/galdra/skills/` — Verified copy of `skills/` plus `manifest.sha256`.
  - `LICENSE`, `README.md`, `SECURITY.md`.
- **Cryptographic Integrity & Provenance:** Every public release publishes `SHA256SUMS`, SPDX SBOM metadata, cryptographically signed annotated tags (`tag.gpgsign=true`), immutable GitHub Release artifacts, and targets **SLSA v1.2** build and source provenance attestations verifiable via `gh attestation verify`.
- **Atomic POSIX Installer (`scripts/install.sh`):** Stages and atomically installs `bin/galdra`, decoupled `share/galdra/skills/`, canonical Antigravity `share/galdra/hooks.json` (plus optional `--install-harness <dir>`), deterministic `share/galdra/manifest.sha256` covering binary + hooks + skills, and `.githooks/{commit-msg,tree-no-abbrev.sh,post-commit}` (`--install-hooks`), then runs fail-closed `galdra hook doctor --hooks-file ... --manifest ...` (`10` checks per `docs/spec-graph/hooks-lifecycle-map.md`; `exit 2` on any schema, executable-bit, dry-run, SHA-256 tamper, retired Python hook, `ephemeralMessage`, duplicate Galdra block, unmapped command, or sibling `plugins/galdra/hooks.json` drift fault). Legacy Python hooks (`scripts/galdra-pr-review-hook.py`, `galdra_harness_guard.py`) are permanently retired and mechanically blocked.

## 4. CI/CD Supply-Chain Hardening

- **Full-SHA Action Pinning:** Every `uses:` entry in `.github/workflows/*.yml` MUST pin a 40-character commit SHA (never mutable tags like `@v4` or `@main`).
- **Least-Privilege Permissions:** Declare top-level `permissions: contents: read` (or `permissions: {}` where strictly isolated) and grant elevated scopes (`id-token: write`, `attestations: write`) exclusively to the isolated release job that requires them.
- **Anti-Deadlock Rule (Zero Root `paths:` Filter):** Required PR workflows MUST NOT use top-level `on.pull_request.paths:` filters that cause GitHub branch protection rulesets to hang permanently waiting on skipped checks.
- **Zero-Duplicate Branch Concurrency:** `.github/workflows/ci.yml` groups top-level `concurrency` by `${{ github.workflow }}-${{ github.head_ref || github.ref_name }}` with `cancel-in-progress: ${{ github.ref != 'refs/heads/main' }}`, eliminating duplicate `push` + `pull_request` runs per SHA while never cancelling `main`.
- **Zero-DB Adopter Ledger Workflow (`.github/workflows/adopter-registry.yml`):** Serialized least-privilege workflow (`permissions: {}` top-level, 40-hex SHA action pins) appending deduplicated monotonic user numbers to `registry/adopters:adopters.jsonl` with zero findings under `actionlint` and `zizmor --offline --persona=pedantic --no-ignores`.
- **Workflow Static Auditing:** Audit workflows with `actionlint` and two-gear `zizmor` (`--offline --persona=regular` in daily CI; `--persona=pedantic --no-ignores` prior to public release).

## 5. DAG Forest Ranger Invariants (`galdra audit` & `galdra dag check`)

Every commit and pull request passes deterministic zero-token checks enforcing structural and epistemic health:

- **Go Core Integrity:** Zero third-party `require` directives in `go.mod`, `<= 12` flat packages under `internal/`, zero `os.Exit` calls under `internal/`, monotonic total file-size ratchet (`<= 400` SLOC for new production `.go` files; `newSLOC <= oldSLOC` for grandfathered files), and zero committed ELF binaries or Node/npm artifacts (`package.json`, `node_modules/`).
- **Document Substrate Parity:** Every `.md` file under root docs, `docs/`, `stg-prx-graphs/`, and curated `research/` starts on Line 1 with `# `, contains zero Markdown tables outside fenced code blocks, contains zero `TBD`/`TODO`/`FIXME` stubs in operational prose, and uses strict `kebab-case` filenames (exceptions: `docs/adr-graph/0001-*.md`, `research/README.md`, and uppercase `SKILL.md`).
- **Backmatter Validity:** Every `.md` file under `docs/`, `skills/`, and `stg-prx-graphs/` (and `ARCHITECTURE.md` / `AGENTS.md`) closes with a valid flat-YAML Backmatter block delimited by `meta:start` and `meta:end` HTML comment sentinels containing required core keys, closed enum values, strict UTC timestamps, zero inline `#` comments, unique `id:`, and exact `title:` parity with Line-1 `# H1`.
- **Immutability Guard:** Files declaring `mutability: frozen` or `mutability: sealed` MUST NOT be silently modified in place after commitment; changes require a superseding record (`supersedes:` / `superseded_by:`).

## 6. Intermediate-Branch Continuous CI & Causal Commit Gate

- `.github/workflows/ci.yml` executes `Verify` and `Security Gate` continuously on `push` to intermediate branches (`release/**`, `pr/**`), `pull_request` to `main`, and `merge_group` to `main`, ensuring `sha_ci == sha_head` prior to sovereign `alakazam` promotion (`VerifyStaleBaseCAS`).
- Local `galdra ci` mirrors GitHub Actions runner variables (`GITHUB_HEAD_REF`, `GITHUB_BASE_REF`) inside `make test` (`ciParityEnv`), and `.githooks/commit-msg` fails closed (`exit 2`) on decorative methodologies, missing empirical proof tokens, or violated `Causal Order: stg -> dev -> critic -> sec`.

<!-- meta:start -->
```yaml
id: GALDRA-SPEC-DISTRIBUTION-CI
title: "Distribution, CI/CD & DAG Forest Ranger Specification"
node_type: spec
layer: infometria
mutability: living
domain: galdra
created_at_utc: 2026-12-19T03:05:00Z
updated_at_utc: 2026-12-26T01:05:00Z
governed_by:
  - "skills/engagement/sec/supply-chain-and-ci/SKILL.md"
  - "skills/engagement/prx/verification-tiers/SKILL.md"
  - "docs/axioms-graph/document-substrate.md"
depends_on:
  - "ARCHITECTURE.md"
status: active
```
<!-- meta:end -->
