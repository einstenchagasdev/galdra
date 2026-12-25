#!/usr/bin/env bash
# Galdra Zero-Abbreviation Blast-Radius Tree & Inventory Gate (exit 2 on breach).
# Scans ASCII tree lines (├── / └──) and Artifact Delta Inventory blocks,
# rejecting brace globs ({a,b}), wildcard path globs (skills/*, *.go),
# tree ellipsis collapses (├── ...), and aggregated counts ((10 files), etc.).
set -euo pipefail

INPUT_FILE="${1:-}"
TMP_IN=""
cleanup() { [ -n "${TMP_IN}" ] && rm -f "${TMP_IN}" || true; }
trap cleanup EXIT

if [ -z "${INPUT_FILE}" ] || [ "${INPUT_FILE}" = "-" ]; then
  TMP_IN="$(mktemp)"
  cat > "${TMP_IN}"
  INPUT_FILE="${TMP_IN}"
fi

[ -f "${INPUT_FILE}" ] || { echo "[FAIL] err_tree_abbreviated: input file not found: ${INPUT_FILE}" >&2; exit 2; }

FAIL=0
IN_INV=0
LINE_NO=0
while IFS= read -r raw || [ -n "${raw}" ]; do
  LINE_NO=$((LINE_NO + 1))
  case "${raw}" in
    "Artifact Delta Inventory:")
      IN_INV=1
      continue
      ;;
    "Problem:"|"Applied Solution:"|"Methodology Used:"|"Empirical Proof:"|"Operation:"|"Signed-off-by:"*)
      IN_INV=0
      ;;
  esac

  IS_TREE=0
  case "${raw}" in
    *"├──"*|*"└──"*) IS_TREE=1 ;;
  esac

  if [ "${IN_INV}" -eq 0 ] && [ "${IS_TREE}" -eq 0 ]; then
    continue
  fi

  # Strip trailing descriptive comment ("  # ...") and Go pointer receivers ("(*Type)") before scanning paths
  CHECK="$(printf '%s' "${raw}" | sed -E 's/[[:space:]]{2,}#.*$//; s/\(\*[A-Za-z0-9_]+\)/(PTR)/g')"

  if printf '%s' "${CHECK}" | grep -Eq '\{[^}]*,[^}]*\}'; then
    echo "[FAIL] err_tree_abbreviated: line ${LINE_NO} uses brace-glob abbreviation: ${raw}" >&2
    FAIL=1
  fi
  if printf '%s' "${CHECK}" | grep -Eq '(^|[[:space:]/])\*([./[:alnum:]_-]|$)|[./[:alnum:]_-]\*'; then
    echo "[FAIL] err_tree_abbreviated: line ${LINE_NO} uses wildcard glob abbreviation: ${raw}" >&2
    FAIL=1
  fi
  if printf '%s' "${CHECK}" | grep -Eq '(├──|└──|[[:space:]-])\.\.\.|\.\.\.[[:space:]]*$'; then
    echo "[FAIL] err_tree_abbreviated: line ${LINE_NO} uses ellipsis (...) tree truncation: ${raw}" >&2
    FAIL=1
  fi
  if printf '%s' "${CHECK}" | grep -Eiq '\([0-9]+[[:space:]]+(files?|arquivos?|more|itens?)\)|etc\.'; then
    echo "[FAIL] err_tree_abbreviated: line ${LINE_NO} collapses files into an aggregated count or etc.: ${raw}" >&2
    FAIL=1
  fi
done < "${INPUT_FILE}"

if [ "${FAIL}" -ne 0 ]; then
  echo "[FAIL] Blast-Radius Tree / Artifact Delta Inventory abbreviation is forbidden (err_tree_abbreviated)" >&2
  exit 2
fi
