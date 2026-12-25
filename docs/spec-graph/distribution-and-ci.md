# Distribution, CI/CD & DAG Forest Ranger Specification

> Scope: Orthogonal technical specification governing `CGO_ENABLED=0` static compilation, zero-dependency enforcement, Tier 1/2/3 verification, release packaging with decoupled constitution delivery, CI supply-chain hardening, and DAG Forest Ranger repository invariants.

## 1. Static Build & Zero-Dependency Contract

- **Zero External Go Dependencies:** `go.mod` MUST contain zero third-party `require` blocks and zero `replace` directives pointing to external modules. Every runtime and CLI capability compiles exclusively against the Go standard library.
- **Reproducible Static Compilation:** Release builds execute with deterministic flags so two independent clean builds produce byte-identical SHA-256 digests:

```sh
CGO_ENABLED=0 go build -trimpath -buildvcs=false \
  -ldflags="-s -w -buildid= -X main.version=${VERSION} -X main.commit=${COMMIT}" \
  -o dist/galdra ./cmd/galdra
```

- **Target Platforms:** Primary static build targets are `linux/amd64` and `linux/arm64` (portable across Linux VPS hosts, containers, and ARM64 terminals) with zero libc or Node.js runtime requirements.
- **Strict 3-Part Public SemVer:** Release tags (`vX.Y.Z` or `vX.Y.Z-rc.N`), `CHANGELOG.md`, and `version --json` emit strictly 3-part SemVer (`^\d+\.\d+\.\d+(-rc\.\d+)?$`). Four-part `.d` staging counters NEVER enter public manifests or binary version strings.

## 2. Three-Tier Verification Pipeline (`Local == CI`)

Galdra enforces identical mechanical checks locally (`Makefile`, `.githooks/pre-commit`) and in remote CI (`.github/workflows/ci.yml`):

- **Tier 1 — Mechanical Zero-Token Oracle (Every Commit & PR, `make verify`):**
  - Formatting check (`gofmt -l .` returns empty).
  - Static analysis (`go vet ./...`).
  - Race-checked test suite (`go test -race -count=1 ./...`) including `Help == Dispatch` parity, `0 / 1 / 2` negative exit-code tests, and pure `stdout`/`stderr` assertions.
  - Repository invariant oracle (`scripts/check-invariants.sh`) enforcing DAG Forest Ranger rules and zero-dependency guarantees.
  - Vulnerability scan (`govulncheck ./...` in CI; logged verbatim as `UNCERTIFIED` locally if host binary is absent).
- **Tier 2 — Clean-Room Integrated Closure (Pre-Release & Minor/Patch Seal):**
  - Executes inside a clean container (`debian:trixie-slim` or equivalent minimal Linux image) with zero pre-installed repo state.
  - Verifies double-build SHA-256 identity (`sha256sum` match across two independent `-trimpath` builds).
  - Executes `34` clean-room adversarial red-team probes (`scripts/test-adversarial-docker.sh`: `27` attacks + `7` positive controls) proving fail-closed rejection of empty-header commit spoofing, fake `Merge ` prefix bypass without `.git/MERGE_HEAD`, malformed DCO trailers, 4-zone cross-format smuggling, sealed DAG tampering, `security-surfaces.md` OPSEC force-staging, 1-byte `hooks.json` tampering (`galdra hook doctor`), native Go `galdra hook stop` Anti-PM-Blind/`[FORMAL]` violations, and missing-binary installer failure.
  - Verifies idempotent 2x installation via `scripts/install.sh` (`T(T(x)) == T(x)`), `SHA256SUMS` validation, binary + decoupled `constitution/` materialization under `~/.local/`, and `--uninstall` leaving strictly zero residual files.
- **Tier 3 — Field / Real-World Proof (Post-Closure Only):**
  - Comparative field fire-tests executed post-seal and archived under `case-studies/<YYYY-MM-DD>-v<semver>/` (strictly excluded from compiled binaries and published release tarballs).

## 3. Release Packaging & Decoupled Constitution Delivery

Because Go packages MUST NOT embed `constitution/` Markdown files (`ARCHITECTURE.md`), release archives pair the static binary and normative constitution atomically at packaging time:

- **Release Archive Contents (`galdra_<version>_<os>_<arch>.tar.gz`):**
  - `bin/galdra` — Static `CGO_ENABLED=0` binary.
  - `share/galdra/version.json` — Release SemVer, commit SHA, and build metadata.
  - `share/galdra/constitution/` — Verified copy of `constitution/` (`axioms/`, `infometria/`, `engagement/`) plus `MANIFEST.sha256`.
  - `LICENSE`, `README.md`, `SECURITY.md`.
- **Cryptographic Integrity & Provenance:** Every public release publishes `SHA256SUMS`, SPDX SBOM metadata, cryptographically signed annotated tags (`tag.gpgsign=true`), immutable GitHub Release artifacts, and targets **SLSA v1.2** build and source provenance attestations verifiable via `gh attestation verify`.
- **Atomic POSIX Installer (`scripts/install.sh`):** Stages and atomically installs `bin/galdra`, decoupled `share/galdra/skills/`, canonical Antigravity `share/galdra/hooks.json` (plus optional `--install-harness <dir>`), deterministic `share/galdra/manifest.sha256` covering binary + hooks + skills, and `.githooks/{commit-msg,tree-no-abbrev.sh,post-commit}` (`--install-hooks`), then runs fail-closed `galdra hook doctor --hooks-file ... --manifest ...` (`exit 2` on any schema, executable-bit, dry-run, or SHA-256 tamper fault).

## 4. CI/CD Supply-Chain Hardening

- **Full-SHA Action Pinning:** Every `uses:` entry in `.github/workflows/*.yml` MUST pin a 40-character commit SHA (never mutable tags like `@v4` or `@main`).
- **Least-Privilege Permissions:** Declare top-level `permissions: contents: read` (or `read-all` where strictly needed) and grant elevated scopes (`id-token: write`, `attestations: write`) exclusively to the isolated release job that requires them.
- **Anti-Deadlock Rule (Zero Root `paths:` Filter):** Required PR workflows MUST NOT use top-level `on.pull_request.paths:` filters that cause GitHub branch protection rulesets to hang permanently waiting on skipped checks.
- **Zero-Duplicate Branch Concurrency:** `.github/workflows/ci.yml` groups top-level `concurrency` by `${{ github.workflow }}-${{ github.head_ref || github.ref_name }}` with `cancel-in-progress: ${{ github.ref != 'refs/heads/main' }}`, eliminating duplicate `push` + `pull_request` runs per SHA while never cancelling `main`.
- **Zero-DB Adopter Ledger Workflow (`.github/workflows/adopter-registry.yml`):** Serialized least-privilege workflow (`permissions: {}` top-level, 40-hex SHA action pins) appending deduplicated monotonic user numbers to `registry/adopters:adopters.jsonl` with zero findings under `actionlint` and `zizmor --offline --persona=pedantic --no-ignores`.
- **Workflow Static Auditing:** Audit workflows with `actionlint` and two-gear `zizmor` (`--offline --persona=regular` in daily CI; `--persona=pedantic --no-ignores` prior to public release).

## 5. DAG Forest Ranger Invariants (`scripts/check-invariants.sh`)

Every commit and pull request passes deterministic zero-token checks enforcing structural and epistemic health:

- **Go Core Integrity:** Zero third-party `require` directives in `go.mod`, zero `os.Exit` calls under `internal/`, zero `//go:embed` references to `constitution/`, zero committed ELF binaries or Node/npm artifacts (`package.json`, `node_modules/`).
- **Document Substrate Parity:** Every `.md` file under root docs, `spec/`, `constitution/`, and `docs/` starts on Line 1 with `# `, contains zero Markdown tables outside fenced code blocks, contains zero `TBD`/`TODO`/`FIXME` stubs in operational prose, and uses strict `kebab-case` filenames (only exceptions: `docs/adr/0001-*.md` and uppercase `SKILL.md`).
- **Backmatter Validity:** Every `.md` file under `constitution/`, `spec/`, and `docs/` (and `ARCHITECTURE.md` / `AGENTS.md`) closes with a valid flat-YAML Backmatter block delimited by `meta:start` and `meta:end` HTML comment sentinels containing required core keys, closed enum values, strict UTC timestamps, zero inline `#` comments, unique `id:`, and exact `title:` parity with Line-1 `# H1`.
- **Immutability Guard:** Files declaring `mutability: frozen` or `mutability: sealed` MUST NOT be silently modified in place after commitment; changes require a superseding record (`supersedes:` / `superseded_by:`).

## Intermediate-Branch Continuous CI & Causal Commit Gate (`Q0..Q7`)

- `.github/workflows/ci.yml` executes `Verify` and `Security Gate` continuously on `push` to intermediate branches (`release/**`, `pr/**`), `pull_request` to `main`, and `merge_group` to `main`, ensuring `sha_ci == sha_head` prior to sovereign `alakazam` promotion (`Q6 -> Q7`).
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
updated_at_utc: 2026-12-25T04:12:00Z
governed_by:
  - "skills/engagement/sec/supply-chain-and-ci/SKILL.md"
  - "skills/engagement/prx/verification-tiers/SKILL.md"
  - "docs/axioms-graph/document-substrate.md"
depends_on:
  - "ARCHITECTURE.md"
status: active
```
<!-- meta:end -->
