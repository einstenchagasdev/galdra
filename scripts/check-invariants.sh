#!/usr/bin/env bash
set -euo pipefail

# Compatibility shim: delegates all repository invariants to the pure-Go
# Galdra microkernel (zero python3 dependency).

export PATH="${HOME}/.local/bin:${HOME}/.local/share/mise/shims:${PATH}"

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
GALDRA_SRC_ROOT="$(cd "${SCRIPT_DIR}/.." && pwd)"
TARGET_ROOT="$(git rev-parse --show-toplevel 2>/dev/null || pwd)"

TMPBIN="$(mktemp /tmp/galdra-invariants.XXXXXX)"
trap 'rm -f "${TMPBIN}"' EXIT

(
  cd "${GALDRA_SRC_ROOT}"
  CGO_ENABLED=0 go build -trimpath -o "${TMPBIN}" ./cmd/galdra
)

cd "${TARGET_ROOT}"
"${TMPBIN}" audit "${TARGET_ROOT}"
"${TMPBIN}" dag check
