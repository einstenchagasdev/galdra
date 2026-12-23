#!/usr/bin/env bash
# Non-blocking Antigravity (agy) SessionStart hook for Galdra self-update awareness.
# Never blocks offline sessions and stays strictly silent when CI=true.
set -euo pipefail

[ "${CI:-}" = "true" ] && exit 0
[ "${CI:-}" = "1" ] && exit 0

resolve_galdra_bin() {
  if [ -n "${GALDRA_BIN:-}" ] && [ -x "${GALDRA_BIN}" ]; then
    printf '%s\n' "${GALDRA_BIN}"
    return 0
  fi
  if command -v galdra >/dev/null 2>&1; then
    command -v galdra
    return 0
  fi
  if [ -n "${HOME:-}" ] && [ -x "${HOME}/.local/bin/galdra" ]; then
    printf '%s\n' "${HOME}/.local/bin/galdra"
    return 0
  fi
  case "${HOME:-}" in
    */.agy-profiles/*)
      local primary_home="${HOME%%/.agy-profiles/*}"
      if [ -n "${primary_home}" ] && [ -x "${primary_home}/.local/bin/galdra" ]; then
        printf '%s\n' "${primary_home}/.local/bin/galdra"
        return 0
      fi
      ;;
  esac
  return 1
}

GALDRA_BIN="$(resolve_galdra_bin || true)"
[ -n "${GALDRA_BIN}" ] && [ -x "${GALDRA_BIN}" ] || exit 0

OUT="$("${GALDRA_BIN}" update --check --json 2>/dev/null || true)"
if echo "${OUT}" | grep -q '"state":"UPDATE_AVAILABLE"'; then
  CUR="$(echo "${OUT}" | sed -n 's/.*"current_version":"\([^"]*\)".*/\1/p')"
  NEW="$(echo "${OUT}" | sed -n 's/.*"latest_version":"\([^"]*\)".*/\1/p')"
  echo "[GALDRA UPDATE AVAILABLE] ${CUR} -> ${NEW}. Run 'galdra update --prompt' (or 'galdra update --apply') to upgrade binary and verify SHA-256."
fi
exit 0
