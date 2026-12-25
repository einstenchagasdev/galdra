// Package hook implements the native Go Antigravity hook kernel, security
// surface synchronization, and Gaia-inspired programmatic hook verification.
package hook

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/brontesiastudio/galdra/internal/pr"
)

const ContextTag = "[GALDRA PR REVIEW CONTEXT]"

var (
	prIntentRe     = regexp.MustCompile(`(?i)(?:\bgaldra\s+pr\s+(?:review|preview|short)\b|\bpr\s+(?:review|preview|short|aberto)\b|\b(?:short\s+review|review|preview|short)\s+(?:(?:the|this|last|latest|open|opened|current|active)\s+)*pr\b|\b(?:ultimo|[úu]ltimo|apresentar|revisar|mostrar|mostre)\s+(?:o\s+)?pr\b|\brevis[aã]o\s+(?:de|do)\s+pr\b)`)
	ansiRe         = regexp.MustCompile(`\x1b\[[0-9;]*[A-Za-z]`)
	treeRe         = regexp.MustCompile(`(?:├─|├──|└─|└──)`)
	compactBareRe  = regexp.MustCompile(`^[│\s]*(?:├─|└─)\s+[A-Za-z0-9_./-]+(?:\s+\[[AMDR]\])?(?:\s+\[#\d+\])?$`)
	dagRe          = regexp.MustCompile(`^\s*(?:\*\s|\|\s*o\s|◆\s)`)
	abbrevRe       = regexp.MustCompile(`(?i)\{[^}\s]+,[^}\s]+\}|\.\.\.|…|\(\s*\d+\s+(?:more\s+)?(?:files?|items?|entries|others?|arquivos?)\s*\)`)
	gitRangeRe     = regexp.MustCompile(`[A-Za-z0-9_./-]+\.\.\.?[A-Za-z0-9_./-]+`)
	tableRe        = regexp.MustCompile(`(?i)<table\b|^\s*\|?\s*:?-{3,}:?\s*(?:\|\s*:?-{3,}:?\s*)+\|?\s*$`)
	pipeRowRe      = regexp.MustCompile(`^\s*\|.+\|\s*$`)
	synthRe        = regexp.MustCompile(`(?i)\[SYNTHESIS\s+REQUIRED[^\]]*\]`)
	fenceRe        = regexp.MustCompile("^\\s*(`{3,}|~{3,})\\s*([A-Za-z0-9_-]*)\\s*$")
	branchIDRe     = regexp.MustCompile(`(?:\bPR\s*#\d+\b|->|\brelease/[A-Za-z0-9._/-]+|\bmain\b|\b[0-9a-f]{7,40}\b)`)
	commitSubjRe   = regexp.MustCompile(`(?i)^(?:feat|fix|chore|docs|refactor|test|ci|build|perf|style|revert)(?:\([^)]+\))?!?:`)
	codeFileRe     = regexp.MustCompile(`\b[A-Za-z0-9_./-]+\.(?:go|lean|sh)\b`)
	formalRe       = regexp.MustCompile(`(?:\[FORMAL\]|\bTheta\(|Θ\(|\bO\(|\btheorem\b|\bLean\b|\bFPR\b|\bFNR\b|<=|>=)`)
	proseStripRe   = regexp.MustCompile("(?:" + `\[([^\]]+)\]\([^)]+\)` + `|https?://\S+|` + "`[^`]+`)")
	shortPreviewFn = func(ctx context.Context, dir string) (map[string]any, error) {
		rep, err := pr.BuildShort(ctx, pr.ShortOptions{RepoDir: dir, Offline: true})
		if err != nil {
			return nil, err
		}
		raw, _ := json.Marshal(rep)
		var out map[string]any
		return out, json.Unmarshal(raw, &out)
	}
)

// HandlePreInvocation debounces on invocationNum == 0, runs pr.BuildShort in-process
// when repoDir != "", and emits strict camelCase protojson injectSteps.
func HandlePreInvocation(stdin []byte, repoDir, galdraBin string) ([]byte, error) {
	var p, data map[string]any
	if json.Unmarshal(bytes.TrimSpace(stdin), &p) != nil || !prIntentRe.MatchString(pickStr(p, "", "lastUserInput")) {
		return []byte("{}\n"), nil
	}
	if num, _ := p["invocationNum"].(float64); num != 0 {
		return []byte("{}\n"), nil
	}
	cands := resolveHookRepoDirs(p, repoDir)
	ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
	defer cancel()
	for _, dir := range cands {
		if d, err := shortPreviewFn(ctx, dir); err == nil && len(d) > 0 {
			data = d
			break
		}
	}
	if len(data) == 0 && galdraBin != "" {
		if out, err := exec.CommandContext(ctx, galdraBin, "pr", "short", "--offline", "--json").Output(); err == nil {
			_ = json.Unmarshal(bytes.TrimSpace(out), &data)
		}
	}
	if len(data) == 0 {
		return []byte("{}\n"), nil
	}
	msg := fmt.Sprintf("%s\nIdentity: %s -> %s @ %.12s | Title: %s\nProblem: %s\n"+
		"Formal: .go/.lean/.sh changes require [FORMAL] equations/theorems/bounds.\n"+
		"Invariants: (a) zero tree abbrev; (b) tree<=56 (bare 2-space leaf exempt), DAG<=52; (c) zero tables; (d) no [SYNTHESIS REQUIRED], <=8 diff lines; (e) Anti-PM-Blind branch/PR ID + >=35-char prose before tree/DAG; (f) [FORMAL] bounds.",
		ContextTag, pickStr(data, "HEAD", "branch", "head_ref"), pickStr(data, "main", "base", "base_ref"),
		pickStr(data, "unknown", "head_sha", "commit_sha", "sha"), pickStr(data, "(untitled)", "title", "subject"), pickStr(data, "Explain resolved problem before tree/DAG.", "problem_summary", "summary"))
	out, err := json.Marshal(map[string]any{"injectSteps": []map[string]any{{"systemMessage": map[string]string{"systemMessage": msg}}}})
	return append(out, '\n'), err
}

func resolveHookRepoDirs(p map[string]any, fallback string) []string {
	var raw []string
	if v := strings.TrimSpace(os.Getenv("GALDRA_REPO_DIR")); v != "" {
		raw = append(raw, v)
	}
	if v := pickStr(p, "", "cwd"); v != "" {
		raw = append(raw, v)
	}
	if ws, ok := p["workspacePaths"].([]any); ok {
		for _, item := range ws {
			if s, ok := item.(string); ok && strings.TrimSpace(s) != "" {
				raw = append(raw, strings.TrimSpace(s))
			}
		}
	}
	if v := strings.TrimSpace(fallback); v != "" {
		raw = append(raw, v)
	}
	seen, gitDirs, otherDirs := map[string]bool{}, []string{}, []string{}
	for _, d := range raw {
		if seen[d] {
			continue
		}
		seen[d] = true
		st, err := os.Stat(d)
		if err != nil || !st.IsDir() {
			continue
		}
		if _, gErr := os.Stat(filepath.Join(d, ".git")); gErr == nil {
			gitDirs = append(gitDirs, d)
		} else {
			otherDirs = append(otherDirs, d)
		}
	}
	return append(gitDirs, otherDirs...)
}

func pickStr(m map[string]any, fallback string, keys ...string) string {
	sub, _ := m["identity"].(map[string]any)
	for _, src := range []map[string]any{m, sub} {
		for _, k := range keys {
			if v, ok := src[k].(string); ok && strings.TrimSpace(v) != "" {
				return strings.TrimSpace(v)
			}
		}
	}
	return fallback
}

// AuditPRReviewResponse enforces all 6 Galdra PR presentation invariants (a)-(f).
func AuditPRReviewResponse(text string) []string {
	var v, outside, cur []string
	inFence, marker, lang, openIdx := false, byte(0), "", 0
	abbrevHit, tableHit, treeOver, dagOver, pipes, maxDiff, firstVis := false, false, 0, 0, 0, 0, -1
	flush := func() {
		hasTree, hasDAG, chg, tO, dO := false, false, 0, 0, 0
		for _, l := range cur {
			vis := strings.TrimRight(ansiRe.ReplaceAllString(l, ""), " \t\r")
			w := utf8.RuneCountInString(vis)
			hasTree, hasDAG = hasTree || treeRe.MatchString(vis), hasDAG || dagRe.MatchString(vis)
			if w > 56 && !compactBareRe.MatchString(vis) {
				tO++
			}
			if dagRe.MatchString(vis) && w > 52 {
				dO++
			}
			if lang == "diff" && (strings.HasPrefix(l, "+") || strings.HasPrefix(l, "-")) && !strings.HasPrefix(l, "+++ ") && !strings.HasPrefix(l, "--- ") && l != "+++" && l != "---" {
				chg++
			}
		}
		if (hasTree || hasDAG) && firstVis < 0 {
			firstVis = openIdx
		}
		if hasTree {
			treeOver += tO
		}
		if hasDAG {
			dagOver += dO
		}
		maxDiff = max(maxDiff, chg)
	}
	for _, l := range strings.Split(text, "\n") {
		if vis := ansiRe.ReplaceAllString(l, ""); treeRe.MatchString(vis) {
			cl := gitRangeRe.ReplaceAllString(vis, "")
			abbrevHit = abbrevHit || abbrevRe.MatchString(cl) || strings.Contains(strings.ReplaceAll(cl, "**", ""), "*")
		}
		if !inFence {
			if m := fenceRe.FindStringSubmatch(l); m != nil {
				inFence, marker, lang, cur, openIdx, pipes = true, m[1][0], strings.ToLower(m[2]), nil, len(outside), 0
			} else {
				outside = append(outside, l)
				isPipe := pipeRowRe.MatchString(l)
				tableHit = tableHit || tableRe.MatchString(l) || (isPipe && pipes >= 1)
				pipes = map[bool]int{true: pipes + 1}[isPipe]
			}
		} else if tr := strings.TrimSpace(l); len(tr) >= 3 && strings.Count(tr, string(marker)) == len(tr) {
			flush()
			inFence = false
		} else {
			cur = append(cur, l)
		}
	}
	if inFence && len(cur) > 0 {
		flush()
	}
	add := func(bad bool, msg string) {
		if bad {
			v = append(v, msg)
		}
	}
	add(abbrevHit, "Invariant (a) Zero Tree Abbreviation violated.")
	add(treeOver > 0 || dagOver > 0, fmt.Sprintf("Invariant (b) Width violated (tree=%d, dag=%d).", treeOver, dagOver))
	add(tableHit, "Invariant (c) Zero Markdown Tables violated.")
	add(synthRe.MatchString(text) || maxDiff > 8, fmt.Sprintf("Invariant (d) Adaptive Leaf Diff violated (changed=%d).", maxDiff))
	if firstVis >= 0 {
		hasProse := false
		for _, raw := range outside[:firstVis] {
			if s := strings.TrimSpace(raw); s != "" && !strings.HasPrefix(s, "#") && !commitSubjRe.MatchString(s) {
				s = strings.TrimSpace(strings.TrimLeft(proseStripRe.ReplaceAllString(s, "$1"), "-*•> "))
				hasProse = hasProse || (utf8.RuneCountInString(s) >= 35 && len(strings.Fields(s)) >= 5)
			}
		}
		add(!branchIDRe.MatchString(strings.Join(outside[:firstVis], "\n")) || !hasProse, "Invariant (e) Anti-PM-Blind violated.")
	}
	add(codeFileRe.MatchString(text) && !formalRe.MatchString(text), "Invariant (f) [FORMAL] Guard violated.")
	return v
}

// HandleStop audits the current-turn assistant response on NO_TOOL_CALL stops.
func HandleStop(stdin []byte) ([]byte, error) {
	var p map[string]any
	if json.Unmarshal(bytes.TrimSpace(stdin), &p) != nil || p["continuationActive"] == true {
		return []byte("{}\n"), nil
	}
	if tr := pickStr(p, "", "terminationReason"); tr != "" && tr != "NO_TOOL_CALL" {
		return []byte("{}\n"), nil
	}
	tp, active, lastAsst := pickStr(p, "", "transcriptPath"), false, ""
	for _, path := range []string{tp, filepath.Join(filepath.Dir(tp), "transcript_full.jsonl")} {
		data, err := os.ReadFile(path)
		if tp == "" || err != nil {
			continue
		}
		for _, l := range strings.Split(string(data), "\n") {
			var e map[string]any
			if json.Unmarshal([]byte(strings.TrimSpace(l)), &e) != nil {
				continue
			}
			r := strings.ToUpper(pickStr(e, "", "type", "role"))
			if r == "USER" || r == "USER_INPUT" || r == "USER_MESSAGE" {
				active, lastAsst = false, ""
			}
			active = active || strings.Contains(l, ContextTag) || strings.Contains(l, "galdra pr review") || strings.Contains(l, "pr-review/SKILL.md")
			if r != "" && strings.Contains("ASSISTANT|MODEL|AGENT_RESPONSE|PLANNER_RESPONSE|CORTEX_STEP_TYPE_PLANNER_RESPONSE", r) {
				lastAsst = pickStr(e, lastAsst, "content", "text", "response", "message")
			}
		}
		if active || lastAsst != "" {
			break
		}
	}
	if (!prIntentRe.MatchString(pickStr(p, "", "lastUserInput")) && !active) || lastAsst == "" {
		return []byte("{}\n"), nil
	}
	if v := AuditPRReviewResponse(lastAsst); len(v) > 0 {
		out, err := json.Marshal(map[string]string{"decision": "continue", "reason": "[GALDRA PR REVIEW GUARD] Fix:\n- " + strings.Join(v, "\n- ")})
		return append(out, '\n'), err
	}
	return []byte("{}\n"), nil
}
