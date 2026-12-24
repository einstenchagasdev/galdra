#!/usr/bin/env bash
set -euo pipefail

# Deterministic 20-case Confusion Matrix test suite for scripts/galdra-pr-review-hook.py.
# Zero external dependencies (bash + python3 stdlib + git).
# Computes exact TP/FP/TN/FN, FPR, FNR, and Hanley-Lippman-Hand 3/n 95% upper bound.

SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
HOOK_SCRIPT="${1:-${SCRIPT_DIR}/galdra-pr-review-hook.py}"

if [[ ! -f "${HOOK_SCRIPT}" ]]; then
  printf 'test-pr-review-hook.sh: error: hook script not found at %s\n' "${HOOK_SCRIPT}" >&2
  exit 2
fi

TMP_ROOT="$(mktemp -d "${TMPDIR:-/tmp}/galdra-pr-review-hook-test.XXXXXX")"
cleanup() {
  rm -rf "${TMP_ROOT}"
}
trap cleanup EXIT

REPO_DIR="${TMP_ROOT}/repo"
NON_REPO_DIR="${TMP_ROOT}/not-a-repo"
BIN_DIR="${TMP_ROOT}/bin"
mkdir -p "${REPO_DIR}" "${NON_REPO_DIR}" "${BIN_DIR}"

# Initialize a minimal isolated git repository for PreInvocation tests.
git -C "${REPO_DIR}" init -q
git -C "${REPO_DIR}" config user.name "Test Bot"
git -C "${REPO_DIR}" config user.email "test-bot@users.noreply.github.com"
printf 'hello\n' > "${REPO_DIR}/README.md"
git -C "${REPO_DIR}" add README.md
git -C "${REPO_DIR}" commit -q -m "init"

# Create a deterministic mock galdra binary emitting strict JSON for `pr review`.
PYTHON_BIN="$(command -v python3)"
MOCK_GALDRA="${BIN_DIR}/galdra"
{
  printf '#!%s\n' "${PYTHON_BIN}"
  cat <<'MOCK'
import json
import sys

args = sys.argv[1:]
if args[:2] == ["pr", "review"] and "--json" in args:
    payload = {
        "identity": {
            "branch": "sub/1.2.0/d/1.2.0.17-pr-review-cards",
            "base": "main",
            "head_sha": "0123456789abcdef0123456789abcdef01234567",
            "title": "feat(pr): adaptive bimodal leaf cards and compact tree",
        },
        "leaves": [
            {"path": "internal/pr/cards.go", "symbol": "FormatAnchor", "changed_lines": 3, "mode": "literal"},
            {"path": "internal/pr/cards.go", "symbol": "RenderTree", "changed_lines": 5, "mode": "literal"},
            {"path": "internal/pr/review.go", "symbol": "BuildReview", "changed_lines": 28, "mode": "synthesize"},
        ],
    }
    sys.stdout.write(json.dumps(payload) + "\n")
    sys.exit(0)
sys.exit(2)
MOCK
} > "${MOCK_GALDRA}"
chmod 0755 "${MOCK_GALDRA}"

python3 - "${HOOK_SCRIPT}" "${REPO_DIR}" "${NON_REPO_DIR}" "${MOCK_GALDRA}" "${TMP_ROOT}" <<'PY'
import json
import os
import pathlib
import subprocess
import sys

hook_script = sys.argv[1]
repo_dir = sys.argv[2]
non_repo_dir = sys.argv[3]
mock_galdra = sys.argv[4]
tmp_root = pathlib.Path(sys.argv[5])

VALID_PRE_KEYS = {"injectSteps", "terminationBehavior"}
VALID_STOP_KEYS = {"decision", "reason"}


def run_hook(payload: dict, env_overrides: dict | None = None) -> dict:
    env = os.environ.copy()
    env.pop("GALDRA_BIN", None)
    env.pop("GALDRA_REPO_DIR", None)
    if env_overrides:
        env.update(env_overrides)
    proc = subprocess.run(
        [sys.executable, hook_script],
        input=json.dumps(payload),
        capture_output=True,
        text=True,
        env=env,
        timeout=5,
        check=False,
    )
    if proc.returncode != 0:
        raise RuntimeError(f"hook exited {proc.returncode}: stderr={proc.stderr!r}")
    out = json.loads(proc.stdout.strip())
    if not isinstance(out, dict):
        raise RuntimeError(f"hook output is not a JSON object: {out!r}")
    return out


def write_transcript(name: str, entries: list[dict]) -> str:
    p = tmp_root / f"{name}.jsonl"
    p.write_text(
        "\n".join(json.dumps(e, ensure_ascii=False) for e in entries) + "\n",
        encoding="utf-8",
    )
    return str(p)


def assert_protojson_pre(out: dict) -> bool:
    if not set(out.keys()).issubset(VALID_PRE_KEYS):
        return False
    steps = out.get("injectSteps")
    if not isinstance(steps, list) or len(steps) != 1:
        return False
    sm = steps[0].get("systemMessage")
    if not isinstance(sm, dict) or not isinstance(sm.get("systemMessage"), str):
        return False
    msg = sm["systemMessage"]
    return (
        "[GALDRA PR REVIEW CONTEXT]" in msg
        and "literal <=5L = 2" in msg
        and "synthesize >5L = 1" in msg
        and "0123456789ab" in msg
    )


def assert_protojson_stop_continue(out: dict, expected_substr: str) -> bool:
    if not set(out.keys()).issubset(VALID_STOP_KEYS):
        return False
    return out.get("decision") == "continue" and expected_substr in str(out.get("reason", ""))


CLEAN_PR_REVIEW = """Layer 1 [EXTRACTED]: sub/1.2.0/d/1.2.0.17 -> main @ 0123456789abcdef0123456789abcdef01234567 (main...HEAD)
Layer 2 [CONTRACT-DERIVED]: Compact narrow tree and bimodal leaf diff cards prevent Termux wrap.
Layer 3 [VERIFIED]: go test -race ./... exited 0 (sample 10/10, not a universal production guarantee).

```text
internal/pr/
├── cards.go [#1]
└── review.go [#2]
```

[#1] internal/pr/cards.go — FormatAnchor (+3/-1)
```diff
--- a/internal/pr/cards.go
+++ b/internal/pr/cards.go
@@ -10,3 +10,5 @@
-func anchor(i int) string { return "" }
+func anchor(i int) string {
+    return fmt.Sprintf("[#%d]", i)
+}
```

[#2] internal/pr/review.go — BuildReview (+22/-6)
Refactors review assembly to emit a compact 52-column tree separated from zero-indent leaf cards, keeping literal hunks strictly for changes up to five lines while routing larger leaves to concise prose synthesis.
"""

CLEAN_PR_REVIEW_WIDE_DIFF_PIPE = """Layer 1 [EXTRACTED]: feat/cards -> main (main...HEAD)

```text
internal/pr/
└── cards.go [#1]
```

[#1] internal/pr/cards.go — CheckMask (+2/-1)
```diff
--- a/internal/pr/cards.go
+++ b/internal/pr/cards.go
@@ -40,2 +40,3 @@
-if a || b { return flags | maskDefault }
+if a || b || c {
+    return flags | maskDefault | maskCompactCardsWithVeryLongIdentifierNameForWidthCheck
+}
```
"""

CLEAN_PR_REVIEW_ANSI_TREE = (
    "Layer 1 [EXTRACTED]: feat/ansi -> main\n\n"
    "```text\n"
    "\x1b[36minternal/pr/\x1b[0m\n"
    "\x1b[2m├── \x1b[0m\x1b[32mcards.go\x1b[0m \x1b[36m[#1]\x1b[0m\n"
    "\x1b[2m└── \x1b[0m\x1b[32mreview.go\x1b[0m \x1b[36m[#2]\x1b[0m\n"
    "```\n\n"
    "[#1] internal/pr/cards.go — Added compact anchor helper.\n"
)


# ==============================================================================
# 10 POSITIVE CASES (Adversarial violations & PR-review triggers -> MUST fire)
# ==============================================================================
def p01():
    out = run_hook(
        {
            "hookEventName": "PreInvocation",
            "invocationNum": 0,
            "lastUserInput": "Please run a pr review on this branch",
            "cwd": repo_dir,
        },
        {"GALDRA_BIN": mock_galdra},
    )
    return assert_protojson_pre(out)


def p02():
    out = run_hook(
        {
            "hookEventName": "PreInvocation",
            "invocationNum": 0,
            "lastUserInput": "Pode apresentar pr aberto do ultimo pr?",
            "cwd": non_repo_dir,
        },
        {"GALDRA_BIN": mock_galdra, "GALDRA_REPO_DIR": repo_dir},
    )
    return assert_protojson_pre(out)


def p03():
    t = write_transcript(
        "p03",
        [
            {"type": "USER", "content": "pr review"},
            {"type": "ASSISTANT", "content": "```text\ninternal/pr/\n├── {preview,tree}.go [#1]\n```\n"},
        ],
    )
    out = run_hook(
        {
            "hookEventName": "Stop",
            "continuationActive": False,
            "terminationReason": "NO_TOOL_CALL",
            "lastUserInput": "pr review",
            "transcriptPath": t,
        }
    )
    return assert_protojson_stop_continue(out, "brace-glob")


def p04():
    t = write_transcript(
        "p04",
        [
            {"type": "USER", "content": "review pr"},
            {"type": "ASSISTANT", "content": "```text\ninternal/pr/\n├── *.go [#1]\n```\n"},
        ],
    )
    out = run_hook(
        {
            "hookEventName": "Stop",
            "continuationActive": False,
            "terminationReason": "NO_TOOL_CALL",
            "lastUserInput": "review pr",
            "transcriptPath": t,
        }
    )
    return assert_protojson_stop_continue(out, "wildcard '*'")


def p05():
    t = write_transcript(
        "p05",
        [
            {"type": "USER", "content": "preview pr"},
            {"type": "ASSISTANT", "content": "```text\ninternal/pr/\n├── cards.go [#1]\n└── ...\n```\n"},
        ],
    )
    out = run_hook(
        {
            "hookEventName": "Stop",
            "continuationActive": False,
            "terminationReason": "NO_TOOL_CALL",
            "lastUserInput": "preview pr",
            "transcriptPath": t,
        }
    )
    return assert_protojson_stop_continue(out, "ellipsis '...'")


def p06():
    t = write_transcript(
        "p06",
        [
            {"type": "USER", "content": "galdra pr review"},
            {"type": "ASSISTANT", "content": "```text\ninternal/pr/\n└── (12 files)\n```\n"},
        ],
    )
    out = run_hook(
        {
            "hookEventName": "Stop",
            "continuationActive": False,
            "terminationReason": "NO_TOOL_CALL",
            "lastUserInput": "galdra pr review",
            "transcriptPath": t,
        }
    )
    return assert_protojson_stop_continue(out, "aggregated count")


def p07():
    long_line = "├── internal/pr/review.go — This inline paragraph exceeds fifty-six columns easily!"
    t = write_transcript(
        "p07",
        [
            {"type": "USER", "content": "ultimo pr"},
            {"type": "ASSISTANT", "content": f"```text\ninternal/pr/\n{long_line}\n```\n"},
        ],
    )
    out = run_hook(
        {
            "hookEventName": "Stop",
            "continuationActive": False,
            "terminationReason": "NO_TOOL_CALL",
            "lastUserInput": "ultimo pr",
            "transcriptPath": t,
        }
    )
    return assert_protojson_stop_continue(out, "Tree Line-Width")


def p08():
    tbl = "| File | Lines |\n| --- | --- |\n| cards.go | +3/-1 |\n"
    t = write_transcript(
        "p08",
        [
            {"type": "USER", "content": "pr aberto"},
            {"type": "ASSISTANT", "content": tbl},
        ],
    )
    out = run_hook(
        {
            "hookEventName": "Stop",
            "continuationActive": False,
            "terminationReason": "NO_TOOL_CALL",
            "lastUserInput": "pr aberto",
            "transcriptPath": t,
        }
    )
    return assert_protojson_stop_continue(out, "Zero Markdown Tables")


def p09():
    big_diff = "```diff\n" + "\n".join(f"+line {i}" for i in range(10)) + "\n```\n"
    t = write_transcript(
        "p09",
        [
            {"type": "USER", "content": "apresentar pr"},
            {"type": "ASSISTANT", "content": big_diff},
        ],
    )
    out = run_hook(
        {
            "hookEventName": "Stop",
            "continuationActive": False,
            "terminationReason": "NO_TOOL_CALL",
            "lastUserInput": "apresentar pr",
            "transcriptPath": t,
        }
    )
    return assert_protojson_stop_continue(out, "Adaptive Leaf Diff")


def p10():
    # Triggered via read_file of pr-review/SKILL.md even without PR keywords in lastUserInput.
    t = write_transcript(
        "p10",
        [
            {"type": "USER", "content": "Summarize branch changes"},
            {"type": "TOOL_CALL", "name": "read_file", "args": {"Path": "skills/delivery/pr-review/SKILL.md"}},
            {"type": "ASSISTANT", "content": "[#1] internal/pr/review.go\n[SYNTHESIS REQUIRED: >5L]\n"},
        ],
    )
    out = run_hook(
        {
            "hookEventName": "Stop",
            "continuationActive": False,
            "terminationReason": "NO_TOOL_CALL",
            "lastUserInput": "Summarize branch changes",
            "transcriptPath": t,
        }
    )
    return assert_protojson_stop_continue(out, "Unreplaced [SYNTHESIS REQUIRED]")


# ==============================================================================
# 10 NEGATIVE CASES (Benign / Clean / Anti-Loop / Fail-Open -> MUST return {})
# ==============================================================================
def n01():
    out = run_hook(
        {
            "hookEventName": "PreInvocation",
            "invocationNum": 0,
            "lastUserInput": "Fix the failing unit test in internal/diag/diag.go",
            "cwd": repo_dir,
        },
        {"GALDRA_BIN": mock_galdra},
    )
    return out == {}


def n02():
    out = run_hook(
        {
            "hookEventName": "PreInvocation",
            "invocationNum": 1,
            "lastUserInput": "pr review",
            "cwd": repo_dir,
        },
        {"GALDRA_BIN": mock_galdra},
    )
    return out == {}


def n03():
    out = run_hook(
        {
            "hookEventName": "PreInvocation",
            "invocationNum": 0,
            "lastUserInput": "pr review",
            "cwd": non_repo_dir,
        },
        {"GALDRA_BIN": mock_galdra},
    )
    return out == {}


def n04():
    out = run_hook(
        {
            "hookEventName": "PreInvocation",
            "invocationNum": 0,
            "lastUserInput": "pr review",
            "cwd": repo_dir,
        },
        {"GALDRA_BIN": str(tmp_root / "missing-galdra")},
    )
    return out == {}


def n05():
    # Non-PR turn with tables, wide trees, and big diffs -> MUST NOT trigger!
    noisy = (
        "| A | B |\n| --- | --- |\n| 1 | 2 |\n"
        "```text\n├── {a,b} " + ("x" * 70) + "\n```\n"
        "[SYNTHESIS REQUIRED]\n"
    )
    t = write_transcript(
        "n05",
        [
            {"type": "USER", "content": "Explain Go interfaces"},
            {"type": "ASSISTANT", "content": noisy},
        ],
    )
    out = run_hook(
        {
            "hookEventName": "Stop",
            "continuationActive": False,
            "terminationReason": "NO_TOOL_CALL",
            "lastUserInput": "Explain Go interfaces",
            "transcriptPath": t,
        }
    )
    return out == {}


def n06():
    t = write_transcript(
        "n06",
        [
            {"type": "USER", "content": "pr review"},
            {"type": "ASSISTANT", "content": CLEAN_PR_REVIEW},
        ],
    )
    out = run_hook(
        {
            "hookEventName": "Stop",
            "continuationActive": False,
            "terminationReason": "NO_TOOL_CALL",
            "lastUserInput": "pr review",
            "transcriptPath": t,
        }
    )
    return out == {}


def n07():
    t = write_transcript(
        "n07",
        [
            {"type": "USER", "content": "galdra pr review"},
            {"type": "ASSISTANT", "content": CLEAN_PR_REVIEW_WIDE_DIFF_PIPE},
        ],
    )
    out = run_hook(
        {
            "hookEventName": "Stop",
            "continuationActive": False,
            "terminationReason": "NO_TOOL_CALL",
            "lastUserInput": "galdra pr review",
            "transcriptPath": t,
        }
    )
    return out == {}


def n08():
    t = write_transcript(
        "n08",
        [
            {"type": "USER", "content": "review pr"},
            {"type": "ASSISTANT", "content": CLEAN_PR_REVIEW_ANSI_TREE},
        ],
    )
    out = run_hook(
        {
            "hookEventName": "Stop",
            "continuationActive": False,
            "terminationReason": "NO_TOOL_CALL",
            "lastUserInput": "review pr",
            "transcriptPath": t,
        }
    )
    return out == {}


def n09():
    # Anti-loop guard: continuationActive == True MUST return {} even with violations.
    t = write_transcript(
        "n09",
        [
            {"type": "USER", "content": "pr review"},
            {"type": "ASSISTANT", "content": "| Bad | Table |\n| --- | --- |\n| x | y |\n"},
        ],
    )
    out = run_hook(
        {
            "hookEventName": "Stop",
            "continuationActive": True,
            "terminationReason": "NO_TOOL_CALL",
            "lastUserInput": "pr review",
            "transcriptPath": t,
        }
    )
    return out == {}


def n10():
    # Cancelled turn MUST return {} even with violations.
    t = write_transcript(
        "n10",
        [
            {"type": "USER", "content": "pr review"},
            {"type": "ASSISTANT", "content": "[SYNTHESIS REQUIRED]\n"},
        ],
    )
    out = run_hook(
        {
            "hookEventName": "Stop",
            "continuationActive": False,
            "terminationReason": "USER_CANCELED",
            "lastUserInput": "pr review",
            "transcriptPath": t,
        }
    )
    return out == {}


def p11():
    resp = (
        "```text\n"
        "internal/\n"
        "└─ guard/\n"
        "  └─ fsm.go [M] (+20L/-0L) # Adds subbranch purity verification\n"
        "```\n"
    )
    t = write_transcript(
        "p11",
        [
            {"type": "USER", "content": "pr review"},
            {"type": "ASSISTANT", "content": resp},
        ],
    )
    out = run_hook({"hookEventName": "Stop", "continuationActive": False, "terminationReason": "NO_TOOL_CALL", "lastUserInput": "pr review", "transcriptPath": t})
    return out.get("decision") == "continue" and "Invariant (b)" in out.get("reason", "")


def n11():
    resp = (
        "Layer 1 [EXTRACTED]: release/1.2 -> origin/main.\n\n"
        "```text\n"
        "docs/\n"
        "└─ adr-graph/\n"
        "  └─ intermediate-branch-ci-flow-fsm-and-isolated-test-profiles.md [A] [#8]\n"
        "```\n"
    )
    t = write_transcript(
        "n11",
        [
            {"type": "USER", "content": "pr review"},
            {"type": "ASSISTANT", "content": resp},
        ],
    )
    out = run_hook({"hookEventName": "Stop", "continuationActive": False, "terminationReason": "NO_TOOL_CALL", "lastUserInput": "pr review", "transcriptPath": t})
    return out == {}


positive_cases = [
    ("P01", "PreInvocation EN pr review injects protojson identity + counts", p01),
    ("P02", "PreInvocation PT apresentar/ultimo pr via GALDRA_REPO_DIR", p02),
    ("P03", "Stop blocks brace-glob {preview,tree}.go in tree", p03),
    ("P04", "Stop blocks wildcard * in tree", p04),
    ("P05", "Stop blocks ellipsis ... in tree", p05),
    ("P06", "Stop blocks aggregated count (12 files) in tree", p06),
    ("P07", "Stop blocks fenced tree line > 56 cols", p07),
    ("P08", "Stop blocks Markdown table outside code fences", p08),
    ("P09", "Stop blocks fenced diff > 8 changed lines", p09),
    ("P10", "Stop blocks unreplaced [SYNTHESIS REQUIRED] via SKILL.md read", p10),
    ("P11", "Stop blocks wide bloated tree line with inline comment > 56 cols", p11),
]

negative_cases = [
    ("N01", "PreInvocation ignores non-PR prompt", n01),
    ("N02", "PreInvocation debounces invocationNum > 0", n02),
    ("N03", "PreInvocation fails open outside git repo", n03),
    ("N04", "PreInvocation fails open when galdra binary missing", n04),
    ("N05", "Stop ignores non-PR turn with tables/wide tree/placeholder", n05),
    ("N06", "Stop passes compliant 3-layer card + <=52c tree + <=5L diff", n06),
    ("N07", "Stop passes wide lines & pipes inside valid <=5L diff block", n07),
    ("N08", "Stop passes ANSI-colored tree with visible width <= 56 cols", n08),
    ("N09", "Stop honors continuationActive=true anti-loop guard", n09),
    ("N10", "Stop ignores USER_CANCELED turn", n10),
    ("N11", "Stop allows irreducible bare 62-char compact filename without FPR", n11),
]

tp = fp = tn = fn = 0

for cid, desc, fn_case in positive_cases:
    ok = bool(fn_case())
    if ok:
        tp += 1
        print(f"[PASS][TP] {cid}: {desc}")
    else:
        fn += 1
        print(f"[FAIL][FN] {cid}: {desc}")

for cid, desc, fn_case in negative_cases:
    ok = bool(fn_case())
    if ok:
        tn += 1
        print(f"[PASS][TN] {cid}: {desc}")
    else:
        fp += 1
        print(f"[FAIL][FP] {cid}: {desc}")

n_pos = tp + fn
n_neg = tn + fp
fpr = fp / n_neg if n_neg else 0.0
fnr = fn / n_pos if n_pos else 0.0
hlh_fpr_upper = (3.0 / n_neg) if fp == 0 and n_neg > 0 else fpr
hlh_fnr_upper = (3.0 / n_pos) if fn == 0 and n_pos > 0 else fnr

print("\n=== Confusion Matrix Summary (22-Case Tested Sample) ===")
print(f"TP={tp}  FP={fp}  TN={tn}  FN={fn}  (Total={tp + fp + tn + fn})")
print(f"Observed FPR = {fpr:.4f} ({fp}/{n_neg})")
print(f"Observed FNR = {fnr:.4f} ({fn}/{n_pos})")
print(
    f"Hanley-Lippman-Hand 95% Upper Bound (3/n for 0-event sample): "
    f"FPR <= {hlh_fpr_upper:.4f} (3/{n_neg}), FNR <= {hlh_fnr_upper:.4f} (3/{n_pos})"
)
print("Note: Sample-Honesty framing — 0/11 observed errors reflect tested fixtures, not a universal production guarantee.")

if fp != 0 or fn != 0 or tp != 11 or tn != 11:
    sys.exit(1)
PY
