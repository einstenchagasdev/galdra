#!/usr/bin/env bash
# Non-blocking Antigravity (agy) SessionStart hook for Galdra self-update awareness.
# Never blocks offline sessions and stays strictly silent when CI=true.
set -euo pipefail

[ "${CI:-}" = "true" ] && exit 0
[ "${CI:-}" = "1" ] && exit 0

GALDRA_BIN="${GALDRA_BIN:-$HOME/.local/bin/galdra}"
[ -x "${GALDRA_BIN}" ] || exit 0

OUT="$("${GALDRA_BIN}" update --check --json 2>/dev/null || true)"
if echo "${OUT}" | grep -q '"state":"UPDATE_AVAILABLE"'; then
  CUR="$(echo "${OUT}" | sed -n 's/.*"current_version":"\([^"]*\)".*/\1/p')"
  NEW="$(echo "${OUT}" | sed -n 's/.*"latest_version":"\([^"]*\)".*/\1/p')"
  echo "[GALDRA UPDATE AVAILABLE] ${CUR} -> ${NEW}. Run 'galdra update --prompt' (or 'galdra update --apply') to upgrade binary and verify SHA-256."
fi
exit 0
