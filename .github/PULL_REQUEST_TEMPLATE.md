# Pull Request Evidence Manifest

## 1. Problem

- Describe the exact technical defect, architectural gap, or requirement addressed by this PR (no vague `chore`/`update` labels).

## 2. Applied Solution

- Describe the exact mechanism created or modified and which structural, DAG, or security invariants it preserves.

## 3. Methodology Used & Concrete Grounding

- Cite ONLY methodologies/standards genuinely executed in this PR and explain concretely how each shaped the artifact and which failure mode it blocked (no decorative acronym lists).

## 4. Empirical Proof & Verification Locations

- List exact commands executed, observed exit codes, test/artifact paths, and CI run URLs (record `UNCERTIFIED: <reason>` verbatim for any unexecuted remote or optional scanner check).
- `make fmt && make vet && make test && make build` -> exit `0`
- `go run ./cmd/galdra ci` -> exit `0`
- `actionlint` & `zizmor --offline --persona=pedantic --no-ignores .github/workflows` -> exit `0`

## 5. Artifact Delta Inventory

- Enumerate every file created, modified, or removed strictly within the declared `write_scope`:
  - `<path>` — `<purpose>`

## DeltaSigma Security & Separation-of-Powers Checklist (`Critic != Sec`)

- [ ] **DCO & Signed Identity:** Every commit includes `Signed-off-by:` and verifies with a valid cryptographic signature (`SSH`/`GPG`).
- [ ] **Write-Scope Confinement:** Changes remain strictly within the declared `write_scope`; no `frozen` or `sealed` DAG nodes were mutated.
- [ ] **OPSEC & Secret Hygiene:** Zero tokens, private keys, `.env`/`.jks`/`.keystore`, private IPs, personal non-`noreply` emails, or local host paths introduced.
- [ ] **Supply-Chain & CI Hardening:** Any `.github/workflows/`, `.githooks/`, `scripts/`, `SECURITY.md`, `skills/engagement/sec/`, or `docs/sec-graph/` delta (`DeltaSigma`) is reviewed by `@einstenchagasdev` and passes `Security Gate` (`actionlint` + `zizmor --offline --persona=pedantic --no-ignores`).
- [ ] **Zero External Dependencies & Boundary Confinement:** `go.mod` contains zero third-party `require`/`replace` directives, zero `os.Exit` under `internal/`, and zero `//go:embed` of `constitution/` or `skills/`.
