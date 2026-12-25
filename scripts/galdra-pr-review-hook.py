#!/usr/bin/env python3
"""Antigravity (agy) Galdra PR Review PreInvocation & Stop Guard Hook (Python 3 stdlib)."""
import json
import os
import pathlib
import re
import shutil
import subprocess
import sys

CONTEXT_TAG = "[GALDRA PR REVIEW CONTEXT]"
TREE_HARD_MAX_COLS = 56
DIFF_MAX_CHANGED_LINES = 8
GALDRA_TIMEOUT_SEC = 3

PR_REVIEW_INTENT_RE = re.compile(
    r"(?i)(?:\bgaldra\s+pr\s+(?:review|preview)\b|\bpr\s+(?:review|preview|aberto)\b"
    r"|\b(?:review|preview)\s+(?:the\s+|this\s+|last\s+|latest\s+)?pr\b"
    r"|\b(?:ultimo|[úu]ltimo|apresentar|revisar|mostrar|mostre)\s+(?:o\s+)?pr\b|\brevis[aã]o\s+(?:de|do)\s+pr\b)"
)
ANSI_ESCAPE_RE = re.compile(r"\x1b\[[0-9;]*[A-Za-z]")
TREE_LINE_RE = re.compile(r"(?:├─|├──|└─|└──)")
COMPACT_BARE_LEAF_RE = re.compile(r"^[│ ]*(?:├─|└─) [^\s#()]+(?:\s+\[[AMDR]\])?(?:\s+\[#\d+\])?$")
BRACE_GLOB_RE = re.compile(r"\{[^}\s]+,[^}\s]+\}")
SINGLE_WILDCARD_RE = re.compile(r"(?<!\*)\*(?!\*)")
ELLIPSIS_RE = re.compile(r"(?:\.\.\.|…)")
GIT_RANGE_RE = re.compile(r"[A-Za-z0-9_./-]+\.\.\.[A-Za-z0-9_./-]+")
AGG_COUNT_RE = re.compile(r"\(\s*\d+\s+(?:more\s+)?(?:files?|items?|entries|others?|arquivos?)\s*\)", re.IGNORECASE)
MD_TABLE_SEP_RE = re.compile(r"^\s*\|?\s*:?-{3,}:?\s*(?:\|\s*:?-{3,}:?\s*)+\|?\s*$")
MD_PIPE_ROW_RE = re.compile(r"^\s*\|.+\|\s*$")
HTML_TABLE_RE = re.compile(r"<table\b", re.IGNORECASE)
SYNTHESIS_PLACEHOLDER_RE = re.compile(r"\[SYNTHESIS\s+REQUIRED[^\]]*\]", re.IGNORECASE)
FENCE_OPEN_RE = re.compile(r"^\s*(`{3,}|~{3,})\s*([A-Za-z0-9_-]*)\s*$")


def resolve_primary_home() -> pathlib.Path:
    home = pathlib.Path.home()
    if ".agy-profiles" in home.parts:
        idx = home.parts.index(".agy-profiles")
        if idx > 0:
            return pathlib.Path(*home.parts[:idx])
    return home


def resolve_galdra_bin() -> str:
    env_bin = os.environ.get("GALDRA_BIN", "").strip()
    if env_bin:
        return env_bin if os.path.isfile(env_bin) and os.access(env_bin, os.X_OK) else ""
    which_bin = shutil.which("galdra")
    if which_bin:
        return which_bin
    for base in (pathlib.Path.home(), resolve_primary_home()):
        cand = base / ".local" / "bin" / "galdra"
        if cand.is_file() and os.access(cand, os.X_OK):
            return str(cand)
    return ""


def resolve_repo_dir(payload: dict) -> str:
    cands = [os.environ.get("GALDRA_REPO_DIR", "").strip(), str(payload.get("cwd", "")).strip()]
    ws = payload.get("workspacePaths")
    if isinstance(ws, list):
        cands.extend(s.strip() for s in ws if isinstance(s, str))
    for cand in (c for c in cands if c and os.path.isdir(c)):
        try:
            p = subprocess.run(
                ["git", "-C", cand, "rev-parse", "--is-inside-work-tree"],
                capture_output=True,
                text=True,
                timeout=1.5,
                check=False,
            )
            if p.returncode == 0 and p.stdout.strip() == "true":
                return cand
        except Exception:
            continue
    return ""


def classify_leaves(data: dict) -> tuple[int, int]:
    root = data.get("preview") if isinstance(data.get("preview"), dict) else data
    summary = root.get("leaf_summary") or root.get("summary") or data.get("leaf_summary") or {}
    if isinstance(summary, dict) and isinstance(summary.get("literal_count"), int) and isinstance(summary.get("synthesize_count"), int):
        return (summary["literal_count"], summary["synthesize_count"])
    leaves = root.get("leaves")
    if not isinstance(leaves, list):
        leaves = []
        for fobj in (root.get("changed_files") or root.get("files") or []):
            if isinstance(fobj, dict):
                leaves.extend(fobj["leaves"] if isinstance(fobj.get("leaves"), list) else [fobj])
    lit = syn = 0
    for lf in (x for x in leaves if isinstance(x, dict)):
        mode = str(lf.get("mode") or lf.get("render_mode") or "").lower()
        if mode == "literal":
            lit += 1
        elif mode in ("synthesize", "synthesis", "prose") or lf.get("synthesis_required") is True:
            syn += 1
        elif lf.get("literal_diff") is not None:
            lit += 1
        else:
            chg = lf.get("changed_lines")
            if not isinstance(chg, int):
                a, r = lf.get("lines_added", 0), lf.get("lines_removed", 0)
                chg = (a if isinstance(a, int) else 0) + (r if isinstance(r, int) else 0)
            lit, syn = (lit + 1, syn) if chg <= 5 else (lit, syn + 1)
    return (lit, syn)


def format_pr_context(data: dict) -> str:
    root = data.get("preview") if isinstance(data.get("preview"), dict) else data
    ident = root.get("identity") if isinstance(root.get("identity"), dict) else root
    branch = str(ident.get("branch") or ident.get("head_ref") or "HEAD")
    base = str(ident.get("base") or ident.get("base_ref") or "main")
    sha = str(ident.get("head_sha") or ident.get("commit_sha") or ident.get("sha") or "")
    title = str(ident.get("title") or ident.get("subject") or "(untitled)").strip()
    if len(title) > 96:
        title = title[:93] + "..."
    lit, syn = classify_leaves(data)
    return (
        f"{CONTEXT_TAG}\nIdentity: {branch} -> {base} @ {sha[:12] if sha else 'unknown'} | Title: {title}\n"
        f"Leaf classification ({lit + syn} leaves): literal <=5L = {lit}, synthesize >5L = {syn}\n"
        "Command: galdra pr review --layout=cards --leaf-literal-max=5\n"
        "Contract: Emit 3-Layer Epistemic Card ([EXTRACTED]/[CONTRACT-DERIVED]/[VERIFIED]), "
        "unabbreviated <=52-col tree with [#n] anchors, zero-indent leaf cards "
        "(literal <=5L ```diff vs 1-paragraph prose for >5L, replacing any [SYNTHESIS REQUIRED]), and zero Markdown tables."
    )


def handle_pre_invocation(payload: dict) -> dict:
    if int(payload.get("invocationNum", 0)) != 0 or not PR_REVIEW_INTENT_RE.search(str(payload.get("lastUserInput", ""))):
        return {}
    repo_dir, galdra_bin = resolve_repo_dir(payload), resolve_galdra_bin()
    if not repo_dir or not galdra_bin:
        return {}
    try:
        proc = subprocess.run(
            [galdra_bin, "pr", "review", "--layout=cards", "--leaf-literal-max=5", "--json"],
            cwd=repo_dir,
            capture_output=True,
            text=True,
            timeout=GALDRA_TIMEOUT_SEC,
            check=False,
        )
        if proc.returncode != 0 or not proc.stdout.strip():
            return {}
        data = json.loads(proc.stdout.strip())
        if not isinstance(data, dict):
            return {}
    except Exception:
        return {}
    return {"injectSteps": [{"systemMessage": {"systemMessage": format_pr_context(data)}}]}


def extract_text(val) -> str:
    if isinstance(val, str):
        return val
    if isinstance(val, list):
        return "\n".join(x if isinstance(x, str) else str(x.get("text") or x.get("content") or "") for x in val if isinstance(x, (str, dict)))
    if isinstance(val, dict):
        for k in ("text", "content", "response", "message", "systemMessage"):
            if isinstance(val.get(k), str):
                return val[k]
    return ""


def parse_current_turn_transcript(transcript_path_str: str) -> tuple[bool, str]:
    if not transcript_path_str:
        return (False, "")
    p = pathlib.Path(transcript_path_str).expanduser()
    cands = [x for x in (p, p.with_name("transcript_full.jsonl")) if x.is_file()]
    for path in dict.fromkeys(cands):
        try:
            entries = [json.loads(l) for l in path.read_text(encoding="utf-8", errors="ignore").splitlines() if l.strip()]
            entries = [e for e in entries if isinstance(e, dict)]
        except Exception:
            continue
        if not entries:
            continue
        last_user = max(
            (i for i, e in enumerate(entries) if str(e.get("type") or e.get("role") or "").upper() in ("USER", "USER_INPUT", "USER_MESSAGE")),
            default=0,
        )
        pr_active, last_asst = False, ""
        for e in entries[last_user:]:
            raw = json.dumps(e, ensure_ascii=False)
            if ("read_file" in raw and ("pr-review/SKILL.md" in raw or "delivery-pr-review/SKILL.md" in raw)) or CONTEXT_TAG in raw or "galdra pr review" in raw:
                pr_active = True
            if str(e.get("type") or e.get("role") or "").upper() in (
                "ASSISTANT", "MODEL", "AGENT_RESPONSE", "PLANNER_RESPONSE", "CORTEX_STEP_TYPE_PLANNER_RESPONSE",
            ):
                txt = extract_text(e.get("content")) or extract_text(e.get("text")) or extract_text(e.get("response")) or extract_text(e.get("message"))
                if txt.strip():
                    last_asst = txt
        if last_asst or pr_active:
            return (pr_active, last_asst)
    return (False, "")


def audit_pr_review_response(text: str) -> list[str]:
    violations, lines = [], text.splitlines()
    in_fence, marker, lang, cur, outside, fenced = False, "", "", [], [], []
    for line in lines:
        if not in_fence:
            m = FENCE_OPEN_RE.match(line)
            if m:
                in_fence, marker, lang, cur = True, m.group(1)[0], m.group(2).lower(), []
            else:
                outside.append(line)
        else:
            st = line.strip()
            if st and set(st) == {marker} and len(st) >= 3:
                fenced.append((lang, cur))
                in_fence = False
            else:
                cur.append(line)
    if in_fence and cur:
        fenced.append((lang, cur))

    abbrev = []
    for raw in lines:
        vis = ANSI_ESCAPE_RE.sub("", raw)
        if not TREE_LINE_RE.search(vis):
            continue
        cleaned = GIT_RANGE_RE.sub("", vis)
        for rx, lbl in ((BRACE_GLOB_RE, "brace-glob"), (SINGLE_WILDCARD_RE, "wildcard '*'"), (ELLIPSIS_RE, "ellipsis '...'"), (AGG_COUNT_RE, "aggregated count")):
            if rx.search(cleaned):
                abbrev.append(f"{lbl} in '{vis.strip()}'")
                break
    if abbrev:
        violations.append("Invariant (a) Zero Tree Abbreviation violated: " + "; ".join(abbrev[:3]))

    over_cnt = max_w = 0
    for _, blk in fenced:
        if any(TREE_LINE_RE.search(ANSI_ESCAPE_RE.sub("", l)) for l in blk):
            for l in blk:
                vis = ANSI_ESCAPE_RE.sub("", l).rstrip()
                w = len(vis)
                if w > TREE_HARD_MAX_COLS and not COMPACT_BARE_LEAF_RE.match(vis):
                    over_cnt, max_w = over_cnt + 1, max(max_w, w)
    if over_cnt:
        violations.append(f"Invariant (b) Tree Line-Width violated: {over_cnt} line(s) exceed {TREE_HARD_MAX_COLS} cols (max={max_w}).")

    pipes = 0
    for l in outside:
        if HTML_TABLE_RE.search(l) or MD_TABLE_SEP_RE.match(l):
            violations.append("Invariant (c) Zero Markdown Tables violated: use prose, trees, or zero-indent cards.")
            break
        pipes = pipes + 1 if MD_PIPE_ROW_RE.match(l) else 0
        if pipes >= 2:
            violations.append("Invariant (c) Zero Markdown Tables violated: use prose, trees, or zero-indent cards.")
            break

    if SYNTHESIS_PLACEHOLDER_RE.search(text):
        violations.append("Invariant (d) Unreplaced [SYNTHESIS REQUIRED] placeholder detected.")
    oversized = [
        sum(1 for l in blk if (l.startswith("+") or l.startswith("-")) and not l.startswith(("+++ ", "--- ")) and l not in ("+++", "---"))
        for lg, blk in fenced
        if lg == "diff"
    ]
    if any(n > DIFF_MAX_CHANGED_LINES for n in oversized):
        violations.append(f"Invariant (d) Adaptive Leaf Diff violated: fenced diff has {max(oversized)} changed lines (cap {DIFF_MAX_CHANGED_LINES}).")
    return violations


def handle_stop(payload: dict) -> dict:
    if payload.get("continuationActive") is True:
        return {}
    tr = str(payload.get("terminationReason", "NO_TOOL_CALL"))
    if tr and tr != "NO_TOOL_CALL":
        return {}
    intent = bool(PR_REVIEW_INTENT_RE.search(str(payload.get("lastUserInput", ""))))
    active, last_asst = parse_current_turn_transcript(str(payload.get("transcriptPath", "")))
    if (not intent and not active) or not last_asst.strip():
        return {}
    v = audit_pr_review_response(last_asst)
    return {"decision": "continue", "reason": "[GALDRA PR REVIEW GUARD] Fix presentation invariant(s):\n- " + "\n- ".join(v)} if v else {}


def main() -> int:
    try:
        raw = sys.stdin.read()
        payload = json.loads(raw) if raw.strip() else {}
    except json.JSONDecodeError:
        sys.stdout.write("{}\n")
        return 0
    ev = str(payload.get("hookEventName", ""))
    out = handle_pre_invocation(payload) if ev == "PreInvocation" else (handle_stop(payload) if ev == "Stop" else {})
    sys.stdout.write(json.dumps(out, ensure_ascii=False) + "\n")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
