#!/usr/bin/env bash
# Galdra v1.1.0 Clean-Room Docker Behavioral & Adversarial Updater Suite (0 Python).
# Proves 6 scenarios inside disposable non-root agy-sandbox:trixie:
#   1. Adversarial: SHA-256 tampered binary -> exit 2, original v1.0.0 untouched
#   2. Adversarial: Downgrade v0.9.0 -> refused (UP_TO_DATE)
#   3. Adversarial: CI=true / non-TTY -> SKIP_NON_INTERACTIVE (0 blocking prompts)
#   4. Adversarial: Corrupt cache + offline network -> agy SessionStart hook exits 0 gracefully
#   5. Happy Path:  agy SessionStart hook notice + interactive [y/N] upgrade 1.0.0 -> 1.1.0
#   6. Efficiency:  24h TTL cache hit (CACHE_FRESH) skipping network on immediate re-check
set -euo pipefail

IMAGE="${GALDRA_CLEANROOM_IMAGE:-agy-sandbox:trixie}"
REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

command -v docker >/dev/null 2>&1 || { echo "[UNCERTIFIED] docker_absent" >&2; exit 2; }
command -v go >/dev/null 2>&1 || { echo "[FAIL] go toolchain required" >&2; exit 2; }

WORK="$(mktemp -d /tmp/galdra-updater-docker-XXXXXX)"
trap 'rm -rf "${WORK}"' EXIT

# Build real static v1.0.0 and v1.1.0 binaries + tiny Go mock release server
(
  cd "${REPO_ROOT}"
  CGO_ENABLED=0 go build -trimpath -buildvcs=false -ldflags="-s -w -buildid= -X github.com/brontesiastudio/galdra/internal/cli.Version=1.0.0 -X github.com/brontesiastudio/galdra/internal/cli.Commit=test100" -o "${WORK}/galdra-1.0.0" ./cmd/galdra
  CGO_ENABLED=0 go build -trimpath -buildvcs=false -ldflags="-s -w -buildid= -X github.com/brontesiastudio/galdra/internal/cli.Version=1.1.0 -X github.com/brontesiastudio/galdra/internal/cli.Commit=test110" -o "${WORK}/galdra-1.1.0" ./cmd/galdra
)

cat <<'GO_EOF' > "${WORK}/mockserver.go"
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

func main() {
	binPath := os.Args[1]
	addr := os.Args[2]
	binBytes, err := os.ReadFile(binPath)
	if err != nil {
		panic(err)
	}
	sum := sha256.Sum256(binBytes)
	goodHex := hex.EncodeToString(sum[:])

	mux := http.NewServeMux()
	mux.HandleFunc("/good/latest", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"tag_name": "v1.1.0",
			"assets": []map[string]string{
				{"name": "galdra-linux-amd64", "browser_download_url": "http://" + addr + "/good/bin"},
				{"name": "SHA256SUMS", "browser_download_url": "http://" + addr + "/good/sums"},
			},
		})
	})
	mux.HandleFunc("/good/bin", func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write(binBytes) })
	mux.HandleFunc("/good/sums", func(w http.ResponseWriter, r *http.Request) { fmt.Fprintf(w, "%s  galdra-linux-amd64\n", goodHex) })

	mux.HandleFunc("/tamper/latest", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"tag_name": "v1.1.0",
			"assets": []map[string]string{
				{"name": "galdra-linux-amd64", "browser_download_url": "http://" + addr + "/tamper/bin"},
				{"name": "SHA256SUMS", "browser_download_url": "http://" + addr + "/good/sums"},
			},
		})
	})
	mux.HandleFunc("/tamper/bin", func(w http.ResponseWriter, r *http.Request) { _, _ = w.Write([]byte("TAMPERED_MALICIOUS_PAYLOAD")) })

	mux.HandleFunc("/downgrade/latest", func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{
			"tag_name": "v0.9.0",
			"assets": []map[string]string{
				{"name": "galdra-linux-amd64", "browser_download_url": "http://" + addr + "/good/bin"},
				{"name": "SHA256SUMS", "browser_download_url": "http://" + addr + "/good/sums"},
			},
		})
	})

	if err := http.ListenAndServe(addr, mux); err != nil {
		panic(err)
	}
}
GO_EOF

CGO_ENABLED=0 go build -o "${WORK}/mockserver" "${WORK}/mockserver.go"
chmod 755 "${WORK}/galdra-1.0.0" "${WORK}/galdra-1.1.0" "${WORK}/mockserver"

docker run --rm \
  -v "${REPO_ROOT}:/src:ro" \
  -v "${WORK}:/work:ro" \
  "${IMAGE}" \
  bash -c '
set -euo pipefail
PREFIX="$HOME/.local"
/src/scripts/install.sh --from-binary /work/galdra-1.0.0 --prefix "$PREFIX" >/dev/null
BIN="$PREFIX/bin/galdra"

/work/mockserver /work/galdra-1.1.0 127.0.0.1:18080 &
MOCK_PID=$!
trap "kill $MOCK_PID 2>/dev/null || true" EXIT
sleep 0.5

echo "=== SCENARIO 1 (Adversarial): Tampered SHA-256 ==="
set +e
"$BIN" update --apply --api-url http://127.0.0.1:18080/tamper/latest --prefix "$PREFIX" >/tmp/s1.out 2>&1
RC1=$?
set -e
[ "$RC1" -eq 2 ] || { echo "[FAIL] Scenario 1 expected exit 2, got $RC1"; cat /tmp/s1.out; exit 1; }
"$BIN" version --json | grep -q "\"version\":\"1.0.0\"" || { echo "[FAIL] Scenario 1 mutated original binary!"; exit 1; }
echo "[OK] Scenario 1: Tampered binary blocked (exit 2) and v1.0.0 preserved"

echo "=== SCENARIO 2 (Adversarial): Downgrade attack v0.9.0 ==="
OUT2="$("$BIN" update --apply --api-url http://127.0.0.1:18080/downgrade/latest --prefix "$PREFIX" --json)"
echo "$OUT2" | grep -q "\"state\":\"UP_TO_DATE\"" || { echo "[FAIL] Scenario 2 did not refuse downgrade: $OUT2"; exit 1; }
echo "[OK] Scenario 2: Downgrade v0.9.0 refused (UP_TO_DATE)"

echo "=== SCENARIO 3 (Adversarial): CI=true / non-TTY silence ==="
OUT3="$(CI=true "$BIN" update --prompt --api-url http://127.0.0.1:18080/good/latest --json)"
echo "$OUT3" | grep -q "\"state\":\"SKIP_NON_INTERACTIVE\"" || { echo "[FAIL] Scenario 3 prompted in CI: $OUT3"; exit 1; }
echo "[OK] Scenario 3: CI=true stayed strictly silent (SKIP_NON_INTERACTIVE)"

echo "=== SCENARIO 4 (Adversarial): Corrupt cache + offline SessionStart hook ==="
mkdir -p "$HOME/.cache/galdra"
echo "{corrupt-json" > "$HOME/.cache/galdra/update-check.json"
GALDRA_BIN="$BIN" GALDRA_UPDATE_API_URL="http://127.0.0.1:1/unreachable" /src/scripts/galdra-session-hook.sh
echo "[OK] Scenario 4: Corrupt cache + offline degraded cleanly (exit 0, zero agy startup block)"

echo "=== SCENARIO 5 (Happy Path): agy SessionStart hook + interactive [y/N] upgrade 1.0.0 -> 1.1.0 ==="
HOOK_OUT="$(GALDRA_BIN="$BIN" GALDRA_UPDATE_API_URL="http://127.0.0.1:18080/good/latest" /src/scripts/galdra-session-hook.sh)"
echo "$HOOK_OUT"
echo "$HOOK_OUT" | grep -q "GALDRA UPDATE AVAILABLE" || { echo "[FAIL] SessionStart hook missed update notice"; exit 1; }

printf "y\n" | GALDRA_FORCE_TTY=1 "$BIN" update --prompt --force-check --api-url http://127.0.0.1:18080/good/latest --prefix "$PREFIX"
VER_AFTER="$("$BIN" version --json)"
echo "Post-upgrade version: $VER_AFTER"
echo "$VER_AFTER" | grep -q "\"version\":\"1.1.0\"" || { echo "[FAIL] Expected upgraded v1.1.0, got $VER_AFTER"; exit 1; }
echo "[OK] Scenario 5: Interactive [y/N] upgrade succeeded atomically (1.0.0 -> 1.1.0)"

echo "=== SCENARIO 6 (Efficiency): 24h TTL cache hit ==="
OUT6="$("$BIN" update --check --api-url http://127.0.0.1:1/unreachable --json)"
echo "$OUT6" | grep -q "\"state\":\"CACHE_FRESH\"" || { echo "[FAIL] Expected CACHE_FRESH, got $OUT6"; exit 1; }
echo "[OK] Scenario 6: 24h TTL cache hit (CACHE_FRESH) with zero network call"

echo "=== ALL 6 UPDATER CLEAN-ROOM SCENARIOS PASSED (100%) ==="
'
