#!/usr/bin/env bash
set -euo pipefail

export PATH="${HOME}/.local/bin:${HOME}/.local/share/mise/shims:${PATH}"

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
REPO_ROOT="$(cd "${SCRIPT_DIR}/.." && pwd)"
CHECK_SCRIPT="${REPO_ROOT}/scripts/check-invariants.sh"

if [[ ! -f "${CHECK_SCRIPT}" ]]; then
  echo "[FAIL] Missing check script: ${CHECK_SCRIPT}" >&2
  exit 1
fi

TMP_ROOT="$(mktemp -d /tmp/galdra-dag-guard.XXXXXX)"
cleanup() {
  rm -rf "${TMP_ROOT}"
}
trap cleanup EXIT

fail() {
  echo "[FAIL] $*" >&2
  exit 1
}

pass() {
  echo "[PASS] $*"
}

create_fixture_repo() {
  local name="$1"
  local repo_dir="${TMP_ROOT}/${name}"
  mkdir -p "${repo_dir}/cmd/galdra" "${repo_dir}/docs/axioms-graph" "${repo_dir}/internal/diag" "${repo_dir}/docs/adr-graph" "${repo_dir}/.github/workflows"

  cp "${REPO_ROOT}/go.mod" "${repo_dir}/go.mod"

  cat <<'GOEOF' > "${repo_dir}/cmd/galdra/main.go"
package main

func main() {}
GOEOF

  cat <<'MDEOF' > "${repo_dir}/docs/axioms-graph/system-topologies.md"
# System Topologies

Fixture axiom for metasystem topology classification.

<!-- meta:start -->
```yaml
id: axiom-system-topologies
title: System Topologies
node_type: leaf
layer: estratografia
mutability: living
domain: governance
created_at_utc: "2026-01-01T00:00:00Z"
status: active
```
<!-- meta:end -->
MDEOF

  cat <<'GOEOF' > "${repo_dir}/internal/diag/diag.go"
package diag

// Code is a minimal synthetic diagnostic code for invariant testing.
type Code string
GOEOF

  cat <<'MDEOF' > "${repo_dir}/CHANGELOG.md"
# Changelog

## [0.0.0] - 2026-01-01

Initial genesis release.
MDEOF

  cat <<'MDEOF' > "${repo_dir}/docs/adr-graph/0001-sealed-genesis.md"
# Sealed Genesis ADR

This architectural decision record is sealed after genesis.

<!-- meta:start -->
```yaml
id: adr-0001-sealed-genesis
title: Sealed Genesis ADR
node_type: adr
layer: estratografia
mutability: sealed
domain: governance
created_at_utc: "2026-01-01T00:00:00Z"
status: active
```
<!-- meta:end -->
MDEOF

  cat <<'MDEOF' > "${repo_dir}/docs/living-notes.md"
# Living Notes

This living document may evolve in subsequent commits.

<!-- meta:start -->
```yaml
id: leaf-living-notes
title: Living Notes
node_type: leaf
layer: praxiology
mutability: living
domain: governance
created_at_utc: "2026-01-01T00:00:00Z"
status: active
```
<!-- meta:end -->
MDEOF

  cat <<'YMLEOF' > "${repo_dir}/.github/workflows/ci.yml"
name: Fixture CI

on:
  push:
    branches:
      - main
YMLEOF

  (
    cd "${repo_dir}"
    git init -q -b main
    git config user.name "Galdra Forest Ranger"
    git config user.email "ranger@galdra.invalid"
    git config commit.gpgsign false
    git add -A
    git commit -q -m "chore: genesis fixture commit"
  )

  printf "%s\n" "${repo_dir}"
}

run_check() {
  local repo_dir="$1"
  (
    cd "${repo_dir}"
    env -u GITHUB_BASE_REF -u GITHUB_HEAD_REF -u GITHUB_EVENT_NAME bash "${CHECK_SCRIPT}"
  )
}

# Case 1 (Positive — Clean Root Commit)
repo1="$(create_fixture_repo "case1-clean-root")"
set +e
out1="$(run_check "${repo1}" 2>&1)"
rc1=$?
set -e
if [[ "${rc1}" -ne 0 ]]; then
  fail "Case 1 (Clean Root Commit): expected exit 0, got ${rc1}; output: ${out1}"
fi
pass "Case 1 (Positive — Clean Root Commit): exit 0 verified"

# Case 2 (Negative — Retroactive Sealed File Mutation)
repo2="$(create_fixture_repo "case2-sealed-mutation")"
cat <<'MDEOF' > "${repo2}/docs/adr-graph/0001-sealed-genesis.md"
# Sealed Genesis ADR

This architectural decision record is sealed after genesis.
Unauthorized retroactive edit line.

<!-- meta:start -->
```yaml
id: adr-0001-sealed-genesis
title: Sealed Genesis ADR
node_type: adr
layer: estratografia
mutability: sealed
domain: governance
created_at_utc: "2026-01-01T00:00:00Z"
status: active
```
<!-- meta:end -->
MDEOF
(
  cd "${repo2}"
  git add docs/adr-graph/0001-sealed-genesis.md
  git commit -q -m "test: retroactive mutation of sealed ADR"
)
set +e
out2="$(run_check "${repo2}" 2>&1)"
rc2=$?
set -e
if [[ "${rc2}" -eq 0 ]]; then
  fail "Case 2 (Retroactive Sealed File Mutation): expected non-zero exit, got 0"
fi
if [[ "${out2}" != *"err_dag_immutability_violation"* ]]; then
  fail "Case 2 (Retroactive Sealed File Mutation): expected err_dag_immutability_violation diagnostic, got: ${out2}"
fi
pass "Case 2 (Negative — Retroactive Sealed File Mutation): rejected with err_dag_immutability_violation"

# Case 3 (Negative — Retroactive Sealed File Deletion)
repo3="$(create_fixture_repo "case3-sealed-deletion")"
(
  cd "${repo3}"
  git rm -q docs/adr-graph/0001-sealed-genesis.md
  git commit -q -m "test: retroactive deletion of sealed ADR"
)
set +e
out3="$(run_check "${repo3}" 2>&1)"
rc3=$?
set -e
if [[ "${rc3}" -eq 0 ]]; then
  fail "Case 3 (Retroactive Sealed File Deletion): expected non-zero exit, got 0"
fi
if [[ "${out3}" != *"err_dag_immutability_violation"* ]]; then
  fail "Case 3 (Retroactive Sealed File Deletion): expected err_dag_immutability_violation diagnostic, got: ${out3}"
fi
pass "Case 3 (Negative — Retroactive Sealed File Deletion): rejected with err_dag_immutability_violation"

# Case 4 (Negative — 4-Part SemVer Leak)
repo4="$(create_fixture_repo "case4-four-part-semver")"
cat <<'MDEOF' >> "${repo4}/CHANGELOG.md"

## [0.1.0.1] - 2026-01-02

Forbidden four-part version leak.
MDEOF
(
  cd "${repo4}"
  git add CHANGELOG.md
  git commit -q -m "test: leak 4-part SemVer in CHANGELOG.md"
)
set +e
out4="$(run_check "${repo4}" 2>&1)"
rc4=$?
set -e
if [[ "${rc4}" -eq 0 ]]; then
  fail "Case 4 (4-Part SemVer Leak): expected non-zero exit, got 0"
fi
if [[ "${out4}" != *"err_dag_ancestry_violation"* ]] || [[ "${out4}" != *"4-part SemVer"* ]]; then
  fail "Case 4 (4-Part SemVer Leak): expected err_dag_ancestry_violation + 4-part SemVer diagnostic, got: ${out4}"
fi
pass "Case 4 (Negative — 4-Part SemVer Leak): rejected with err_dag_ancestry_violation"

# Case 5 (Positive — Living File Update)
repo5="$(create_fixture_repo "case5-living-update")"
cat <<'MDEOF' > "${repo5}/docs/living-notes.md"
# Living Notes

This living document may evolve in subsequent commits.
Appended legitimate living update.

<!-- meta:start -->
```yaml
id: leaf-living-notes
title: Living Notes
node_type: leaf
layer: praxiology
mutability: living
domain: governance
created_at_utc: "2026-01-01T00:00:00Z"
status: active
```
<!-- meta:end -->
MDEOF
(
  cd "${repo5}"
  git add docs/living-notes.md
  git commit -q -m "test: legitimate update to living document"
)
set +e
out5="$(run_check "${repo5}" 2>&1)"
rc5=$?
set -e
if [[ "${rc5}" -ne 0 ]]; then
  fail "Case 5 (Living File Update): expected exit 0, got ${rc5}; output: ${out5}"
fi
pass "Case 5 (Positive — Living File Update): exit 0 verified"

echo "[PASS] Adversarial DAG Forest Ranger suite passed (5/5 cases)"
