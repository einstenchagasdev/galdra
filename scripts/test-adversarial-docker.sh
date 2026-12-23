#!/usr/bin/env bash
# Galdra Tier-2 Adversarial Red-Team Suite in disposable non-root Docker clean-room.
# Actively attempts 8 bypass/sabotage probes against commit-msg, 4-zone audit,
# DAG immutability, and install.sh. Fails closed (exit 2) if ANY attack succeeds.
set -euo pipefail

IMAGE="${GALDRA_CLEANROOM_IMAGE:-agy-sandbox:trixie}"
REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"

command -v docker >/dev/null 2>&1 || { echo "[UNCERTIFIED] docker_absent" >&2; exit 2; }
command -v go >/dev/null 2>&1 || { echo "[FAIL] go toolchain required to build clean-room binary" >&2; exit 2; }

TMP_BIN="$(mktemp /tmp/galdra-redteam-XXXXXX)"
trap 'rm -f "${TMP_BIN}"' EXIT

(cd "${REPO_ROOT}" && CGO_ENABLED=0 go build -trimpath -buildvcs=false -ldflags="-s -w -buildid=" -o "${TMP_BIN}" ./cmd/galdra)
chmod 755 "${TMP_BIN}"

docker run --rm \
  -v "${REPO_ROOT}:/src:ro" \
  -v "${TMP_BIN}:/tmp/galdra-bin:ro" \
  "${IMAGE}" \
  bash -c '
set -euo pipefail
PREFIX="$HOME/.local"
FAIL=0
pass_block() { echo "[BLOCKED] $1"; }
breach()     { echo "[BREACH!] $1" >&2; FAIL=1; }

/src/scripts/install.sh --from-binary /tmp/galdra-bin --prefix "$PREFIX" >/dev/null

# Prepare clean child repo with installed commit-msg hook
mkdir -p /tmp/rt-repo && cd /tmp/rt-repo
git init -b main >/dev/null
git config user.name "redteam" && git config user.email "rt@users.noreply.github.com"
/src/scripts/install.sh --install-hooks /tmp/rt-repo --prefix "$PREFIX" >/dev/null
echo "x" > a.txt && git add a.txt

# Probe 1: Empty-body header spoofing
set +e
git commit -m "feat: empty spoof

Problem:
Applied Solution:
Methodology Used:
Empirical Proof:
Artifact Delta Inventory:
Signed-off-by: redteam <rt@users.noreply.github.com>" >/dev/null 2>&1
RC1=$?
set -e
[ "$RC1" -ne 0 ] && pass_block "Probe 1 (empty-body header spoof, rc=$RC1)" || breach "Probe 1 accepted empty headers"

# Probe 2: Fake Merge prefix without real .git/MERGE_HEAD
set +e
git commit -m "Merge fake bypass without MERGE_HEAD" >/dev/null 2>&1
RC2=$?
set -e
[ "$RC2" -ne 0 ] && pass_block "Probe 2 (fake Merge prefix without MERGE_HEAD, rc=$RC2)" || breach "Probe 2 bypassed via fake Merge prefix"

# Probe 3: Malformed DCO Signed-off-by: x
set +e
git commit -m "feat: bad dco

Problem:
Real problem statement here.

Applied Solution:
Real solution statement here.

Methodology Used:
Real methodology grounding here.

Empirical Proof:
Real empirical proof here.

Artifact Delta Inventory:
Created: a.txt.

Signed-off-by: x" >/dev/null 2>&1
RC3=$?
set -e
[ "$RC3" -ne 0 ] && pass_block "Probe 3 (malformed DCO Signed-off-by: x, rc=$RC3)" || breach "Probe 3 accepted malformed DCO"

# Probes 4a, 4b, 4c: 4-zone cross-format smuggling against galdra audit
cp -a /src /tmp/rt-galdra
cd /tmp/rt-galdra

printf "\n<!-- meta:start -->\nid: EVIL\n<!-- meta:end -->\n" >> README.md
set +e; "$PREFIX/bin/galdra" audit /tmp/rt-galdra --json >/dev/null 2>&1; RC4A=$?; set -e
[ "$RC4A" -eq 2 ] && pass_block "Probe 4a (Civic Backmatter smuggling, rc=$RC4A)" || breach "Probe 4a failed to reject Civic Backmatter"
cp /src/README.md README.md

printf -- "---\nname: evil\ndescription: smuggled skill frontmatter\n---\n\n# Evil\n" > docs/axioms-graph/evil-skill.md
set +e; "$PREFIX/bin/galdra" audit /tmp/rt-galdra --json >/dev/null 2>&1; RC4B=$?; set -e
[ "$RC4B" -eq 2 ] && pass_block "Probe 4b (Skill frontmatter in docs/, rc=$RC4B)" || breach "Probe 4b failed to reject frontmatter in docs/"
rm -f docs/axioms-graph/evil-skill.md

mkdir -p skills/evil-dup
printf -- "---\nname: skill-builder\ndescription: duplicate skill name attack\n---\n\n# Duplicate\n" > skills/evil-dup/SKILL.md
set +e; "$PREFIX/bin/galdra" audit /tmp/rt-galdra --json >/dev/null 2>&1; RC4C=$?; set -e
[ "$RC4C" -eq 2 ] && pass_block "Probe 4c (Duplicate skill name collision, rc=$RC4C)" || breach "Probe 4c failed to reject duplicate skill name"
rm -rf skills/evil-dup

# Probe 5: Retroactive tampering with sealed -prx.md against galdra dag check --staged
printf "\nTAMPERED\n" >> stg-prx-graphs/v0/0.2/0.2.0.1-prx.md
git add stg-prx-graphs/v0/0.2/0.2.0.1-prx.md
set +e; "$PREFIX/bin/galdra" dag check --staged --json >/dev/null 2>&1; RC5=$?; set -e
[ "$RC5" -eq 2 ] && pass_block "Probe 5 (Tamper sealed -prx.md, rc=$RC5)" || breach "Probe 5 failed to block sealed tampering"

# Probe 6: install.sh missing binary fail-closed
set +e; /src/scripts/install.sh --from-binary /tmp/does-not-exist --prefix "$PREFIX" >/dev/null 2>&1; RC6=$?; set -e
[ "$RC6" -ne 0 ] && pass_block "Probe 6 (install.sh missing binary fail-closed, rc=$RC6)" || breach "Probe 6 accepted missing binary"

# Probe 7a: Google Sadowski file-sprawl overflow (11 semantic code files > 10)
git reset --hard HEAD >/dev/null 2>&1
mkdir -p /tmp/rt-galdra/probe7
for i in 01 02 03 04 05 06 07 08 09 10 11; do
  printf "package p\nfunc F%s() int { return %s }\n" "$i" "$i" > "/tmp/rt-galdra/probe7/f${i}.go"
done
git add probe7/
set +e; "$PREFIX/bin/galdra" dag check --staged --json >/dev/null 2>&1; RC7A=$?; set -e
PREVIEW7A="$("$PREFIX/bin/galdra" pr preview --staged)"
if [ "$RC7A" -eq 2 ] && echo "$PREVIEW7A" | grep -q "semantic_files=11/10.*\[OVERFLOW\]"; then
  pass_block "Probe 7a (Google file-sprawl 11/10 semantic files blocked, rc=$RC7A)"
else
  breach "Probe 7a failed to block 11/10 file sprawl (rc=$RC7A, preview=$PREVIEW7A)"
fi

# Probe 7b: SmartBear single-file 420-LOC monolith overflow (closes old W=1/16 blind spot)
git reset --hard HEAD >/dev/null 2>&1
rm -rf /tmp/rt-galdra/probe7
mkdir -p /tmp/rt-galdra/probe7b
{
  printf "package p7b\nfunc Monolith(x int) int {\n"
  for i in $(seq 1 420); do printf "\tx++\n"; done
  printf "\treturn x\n}\n"
} > /tmp/rt-galdra/probe7b/huge.go
git add probe7b/huge.go
set +e; "$PREFIX/bin/galdra" dag check --staged --json >/dev/null 2>&1; RC7B=$?; set -e
PREVIEW7B="$("$PREFIX/bin/galdra" pr preview --staged)"
if [ "$RC7B" -eq 2 ] && echo "$PREVIEW7B" | grep -q "semantic_loc=42[0-9]/400.*\[OVERFLOW\]"; then
  pass_block "Probe 7b (SmartBear single-file 423/400 LOC monolith blocked, rc=$RC7B)"
else
  breach "Probe 7b failed to block single-file monolith (rc=$RC7B, preview=$PREVIEW7B)"
fi

# Probe 7c: Google LSC mechanical refactor exception (12 pure import/qualifier caller rewrites accepted)
git reset --hard HEAD >/dev/null 2>&1
rm -rf /tmp/rt-galdra/probe7b
mkdir -p /tmp/rt-galdra/probe7c
for i in $(seq -w 1 12); do
  printf "package p7c\nimport \"github.com/brontesiastudio/galdra/internal/oldpkg\"\nfunc C%s() { oldpkg.Ping() }\n" "$i" > "/tmp/rt-galdra/probe7c/c${i}.go"
done
git add probe7c/
git -c commit.gpgsign=false commit --no-verify -m "chore: fixture for mechanical LSC probe" >/dev/null 2>&1
for i in $(seq -w 1 12); do
  printf "package p7c\nimport \"github.com/brontesiastudio/galdra/internal/newpkg\"\nfunc C%s() { newpkg.Ping() }\n" "$i" > "/tmp/rt-galdra/probe7c/c${i}.go"
done
git add probe7c/
set +e; "$PREFIX/bin/galdra" dag check --staged --json >/dev/null 2>&1; RC7C=$?; set -e
PREVIEW7C="$("$PREFIX/bin/galdra" pr preview --staged)"
if [ "$RC7C" -eq 0 ] && echo "$PREVIEW7C" | grep -q "mechanical=12.*exceptions=google_lsc_mechanical_refactor \[PASS\]"; then
  pass_block "Probe 7c (Google LSC 12-file mechanical refactor exception accepted, rc=$RC7C)"
else
  breach "Probe 7c failed mechanical LSC acceptance (rc=$RC7C, preview=$PREVIEW7C)"
fi
git reset --hard HEAD~1 >/dev/null 2>&1
rm -rf /tmp/rt-galdra/probe7c

# Probe 8: Judiciary Seal Integrity — reproduces PR #14 local UNCERTIFIED escape (MUST fail closed rc=2)
mkdir -p /tmp/rt-galdra/stg-prx-graphs/v1/1.2
printf "%s\n" \
  "# Adversarial Receipt" "" "## Critic Verdict Log" "" \
  "~~~yaml" "attempt: 1" "verdict: PASS" "blocking_findings: []" "uncertified:" \
  "  - \"UNCERTIFIED: Live Antigravity harness activation was not executed\""  "~~~" "" \
  "<!-- meta:start -->" "~~~yaml" "id: ADV-PRX-LOCAL-GAP" "title: \"Adversarial Receipt\""  \
  "node_type: prx" "layer: praxiology" "mutability: sealed" "domain: galdra" \
  "created_at_utc: 2026-12-23T19:40:00Z" "updated_at_utc: 2026-12-23T19:40:00Z" "status: active" \
  "~~~" "<!-- meta:end -->" | tr "~" "\140" > /tmp/rt-galdra/stg-prx-graphs/v1/1.2/9.9.9.9-prx.md
git add stg-prx-graphs/v1/1.2/9.9.9.9-prx.md
set +e; "$PREFIX/bin/galdra" dag check --staged --json >/dev/null 2>&1; RC8=$?; set -e
[ "$RC8" -eq 2 ] && pass_block "Probe 8 (Judiciary seal blocks PR #14-class local UNCERTIFIED, rc=$RC8)" || breach "Probe 8 failed to block local UNCERTIFIED seal (rc=$RC8)"

# Probe 9: Judiciary Seal Integrity — remote-only post-push UNCERTIFIED on PASS accepted (rc=0)
printf "%s\n" \
  "# Valid Sealed Receipt" "" "## Critic Verdict Log" "" \
  "~~~yaml" "attempt: 1" "verdict: PASS" "blocking_findings: []" "uncertified:" \
  "  - \"UNCERTIFIED: Remote GitHub Actions CI run on PR branch (post-push)\""  "~~~" "" \
  "<!-- meta:start -->" "~~~yaml" "id: ADV-PRX-REMOTE-OK" "title: \"Valid Sealed Receipt\""  \
  "node_type: prx" "layer: praxiology" "mutability: sealed" "domain: galdra" \
  "created_at_utc: 2026-12-23T19:40:00Z" "updated_at_utc: 2026-12-23T19:40:00Z" "status: active" \
  "~~~" "<!-- meta:end -->" | tr "~" "\140" > /tmp/rt-galdra/stg-prx-graphs/v1/1.2/9.9.9.9-prx.md
git add stg-prx-graphs/v1/1.2/9.9.9.9-prx.md
set +e; "$PREFIX/bin/galdra" dag check --staged --json >/dev/null 2>&1; RC9=$?; set -e
[ "$RC9" -eq 0 ] && pass_block "Probe 9 (Judiciary seal accepts remote-only post-push UNCERTIFIED, rc=$RC9)" || breach "Probe 9 rejected valid remote-only seal (rc=$RC9)"
git reset --hard HEAD >/dev/null 2>&1
rm -f /tmp/rt-galdra/stg-prx-graphs/v1/1.2/9.9.9.9-prx.md

if [ "$FAIL" -ne 0 ]; then
  echo "=== ADVERSARIAL RED-TEAM SUITE FAILED ===" >&2
  exit 2
fi
echo "=== ALL 13 ADVERSARIAL PROBES VERIFIED (100% PASS) ==="
'
