// Fast native PR short summary (< 5s), <= 50-col box-drawing DAG, and prose-first rendering.
package pr

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/brontesiastudio/galdra/internal/gitx"
)

const maxDAGCols = 50

// ShortOptions configures a native `galdra pr short` execution.
type ShortOptions struct {
	RepoDir, Base, Head, Color string
	IsTTY, Offline             bool
	PRNumber                   int
	PRURL                      string
}

// ShortCommit captures one commit entry in the PR range for DAG rendering.
type ShortCommit struct {
	SHA     string `json:"sha"`
	Op      string `json:"op"`
	Coord   string `json:"coord,omitempty"`
	Subject string `json:"subject"`
	IsMerge bool   `json:"is_merge,omitempty"`
}

// ShortFile exposes structured changed-file metadata in JSON alongside compact_tree.
type ShortFile struct {
	Index  int    `json:"index"`
	Path   string `json:"path"`
	Status string `json:"status"`
}

// ShortReport is the structured payload emitted by BuildShort.
type ShortReport struct {
	OK             bool          `json:"ok"`
	Command        string        `json:"command"`
	PRNumber       int           `json:"pr_number,omitempty"`
	PRURL          string        `json:"pr_url,omitempty"`
	Branch         string        `json:"branch"`
	BaseRef        string        `json:"base_ref"`
	HeadSHA        string        `json:"head_sha"`
	MergeBase      string        `json:"merge_base,omitempty"`
	Ahead          int           `json:"ahead"`
	Behind         int           `json:"behind"`
	ProblemSummary string        `json:"problem_summary"`
	ProblemSource  string        `json:"problem_source,omitempty"`
	ProblemSources []string      `json:"problem_sources,omitempty"`
	SliceSummaries []string      `json:"slice_summaries,omitempty"`
	Formal         FormalSummary `json:"formal"`
	Commits        []ShortCommit `json:"commits"`
	DAGLines       []string      `json:"dag_lines"`
	Files          []ShortFile   `json:"files,omitempty"`
	CompactTree    string        `json:"compact_tree"`
	FilesChanged   int           `json:"files_changed"`
	ElapsedMS      int64         `json:"elapsed_ms"`
}

var (
	coordTokenRe = regexp.MustCompile(`\b\d+\.\d+\.\d+(?:\.\d+)?\b`)
	mergeSubRe   = regexp.MustCompile(`^Merge\s+(?:grandchild\s+)?(?:sub/[^/\s]+/([cd])/)?([0-9.]+)-([A-Za-z0-9._-]+)`)
	convScopeRe  = regexp.MustCompile(`^(feat|fix|chore|docs|refactor|test|ci|build|perf)\([^)]+\)(!?:)\s*`)
)

// BuildShort builds a complete short PR briefing in one Preview pass plus one git log call.
func BuildShort(ctx context.Context, opts ShortOptions) (*ShortReport, error) {
	start := time.Now()
	prev, err := Preview(ctx, PreviewOptions{
		RepoDir: opts.RepoDir, Base: opts.Base, Head: opts.Head,
		Layout: "cards", LeafMode: "code-and-modified", Color: opts.Color, IsTTY: opts.IsTTY,
	})
	if err != nil {
		return nil, err
	}
	baseRef, headRef := prev.BaseRef, prev.HeadRef
	if headRef == "" {
		headRef = "HEAD"
	}
	commits, dagLines := loadShortCommitsAndDAG(ctx, gitx.NewGitRunner(opts.RepoDir), baseRef, headRef)
	files := make([]ShortFile, 0, len(prev.ChangedFiles))
	var stgPaths, prLeanFiles []string
	for i, cf := range prev.ChangedFiles {
		files = append(files, ShortFile{Index: i + 1, Path: cf.Path, Status: cf.Status})
		if strings.HasPrefix(cf.Path, "stg-prx-graphs/") && strings.HasSuffix(cf.Path, "-stg.md") {
			stgPaths = append(stgPaths, cf.Path)
		}
		if strings.HasPrefix(cf.Path, "proofs/") && strings.HasSuffix(strings.ToLower(cf.Path), ".lean") {
			prLeanFiles = append(prLeanFiles, cf.Path)
		}
	}
	slices.SortFunc(stgPaths, compareCoordStrings)

	prob, probSrc := prev.ProblemSummary, prev.ProblemSource
	var sliceSummaries []string
	if len(stgPaths) > 1 {
		for _, sp := range stgPaths {
			coord := coordTokenRe.FindString(sp)
			title := readH1Title(filepath.Join(opts.RepoDir, filepath.FromSlash(sp)))
			if title == "" {
				title = filepath.Base(sp)
			}
			sliceSummaries = append(sliceSummaries, fmt.Sprintf("%s: %s", coord, title))
		}
		firstC, lastC := coordTokenRe.FindString(stgPaths[0]), coordTokenRe.FindString(stgPaths[len(stgPaths)-1])
		probSrc = fmt.Sprintf("contracts:%s..%s (%d slices)", firstC, lastC, len(stgPaths))
		prob = fmt.Sprintf("Accumulates %d verified slices (%s..%s) across %d changed files on %s prior to sovereign promotion to %s.",
			len(stgPaths), firstC, lastC, len(prev.ChangedFiles), prev.Branch, baseRef)
	} else if strings.TrimSpace(prob) == "" {
		prob, probSrc = prev.Title, "commit:"+shortSHA(prev.HeadSHA)
		if len(commits) > 0 && commits[0].Subject != "" {
			prob, probSrc = commits[0].Subject, "commit:"+commits[0].SHA
		} else if prob == "" {
			prob, probSrc = fmt.Sprintf("Inspects %d changed file(s) on %s relative to %s.", len(prev.ChangedFiles), prev.Branch, baseRef), "fallback:range"
		}
	}
	formal := prev.Formal
	formal.PRLeanFiles = prLeanFiles
	if len(stgPaths) > 1 && len(formal.Equations) == 0 {
		formal.Equations = extractEquationsFromContracts(opts.RepoDir, stgPaths)
	}
	return &ShortReport{
		OK: prev.OK, Command: "pr short", PRNumber: opts.PRNumber, PRURL: opts.PRURL,
		Branch: prev.Branch, BaseRef: baseRef, HeadSHA: prev.HeadSHA, MergeBase: prev.MergeBase,
		Ahead: prev.Ahead, Behind: prev.Behind, ProblemSummary: prob, ProblemSource: probSrc,
		ProblemSources: stgPaths, SliceSummaries: sliceSummaries, Formal: formal,
		Commits: commits, DAGLines: dagLines, Files: files,
		CompactTree: prev.CompactTree, FilesChanged: len(prev.ChangedFiles), ElapsedMS: time.Since(start).Milliseconds(),
	}, nil
}

func readH1Title(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	for _, line := range splitNonEmptyLines(string(data)) {
		if strings.HasPrefix(line, "# ") {
			title := strings.TrimSpace(strings.TrimPrefix(line, "# "))
			if idx := strings.Index(title, "—"); idx >= 0 {
				return strings.TrimSpace(title[idx+len("—"):])
			}
			return title
		}
	}
	return ""
}

func compactDAGSubject(subj string, isMerge bool) string {
	if isMerge {
		if m := mergeSubRe.FindStringSubmatch(subj); len(m) == 4 {
			if m[1] != "" {
				return fmt.Sprintf("merge .%s %s", m[1], m[3])
			}
			return "merge " + m[3]
		}
		return strings.TrimPrefix(subj, "Merge grandchild ")
	}
	return convScopeRe.ReplaceAllString(subj, "$1$2 ")
}

func loadShortCommitsAndDAG(ctx context.Context, git *gitx.GitRunner, baseRef, headRef string) ([]ShortCommit, []string) {
	spec := headRef
	if baseRef != "" && baseRef != headRef {
		spec = baseRef + ".." + headRef
	}
	out, _ := git.Run(ctx, "log", "--format=%h%x1f%P%x1f%s", spec)
	var commits []ShortCommit
	for _, line := range splitNonEmptyLines(out) {
		p := strings.SplitN(line, "\x1f", 3)
		if len(p) < 3 {
			continue
		}
		isMerge, subj := len(strings.Fields(strings.TrimSpace(p[1]))) > 1, strings.TrimSpace(p[2])
		op, low := "commit", strings.ToLower(subj)
		switch {
		case isMerge:
			op = "merge"
		case strings.HasPrefix(low, "fix") || strings.Contains(low, "(.c)") || strings.Contains(low, "patch"):
			op = ".c"
		case strings.HasPrefix(low, "feat") || strings.Contains(low, "(.d)"):
			op = ".d"
		}
		commits = append(commits, ShortCommit{SHA: strings.TrimSpace(p[0]), Op: op, Coord: coordTokenRe.FindString(subj), Subject: subj, IsMerge: isMerge})
	}
	if len(commits) == 0 {
		return nil, []string{trimToCols("◆ (no commits ahead of "+baseRef+")", maxDAGCols)}
	}
	lines, inBranch := make([]string, 0, len(commits)+2), false
	for i, c := range commits {
		tag, pfx := c.Op, "* "
		if c.Coord != "" {
			tag = c.Coord
		}
		if i == 0 {
			pfx = "◆ "
		} else if c.IsMerge && inBranch {
			lines = append(lines, `|/`)
		} else if !c.IsMerge && inBranch {
			pfx = "| o "
		}
		label := compactDAGSubject(c.Subject, c.IsMerge)
		lines = append(lines, trimToCols(fmt.Sprintf("%s%s [%s] %s", pfx, c.SHA, tag, label), maxDAGCols))
		if c.IsMerge {
			lines, inBranch = append(lines, `|\`), true
		}
	}
	if inBranch {
		lines = append(lines, `|/`)
	}
	if baseRef != "" {
		lines = append(lines, trimToCols("o base:"+baseRef, maxDAGCols))
	}
	return commits, lines
}

// RenderShort renders a prose-first 52-col-safe PR briefing followed by <=50-col DAG and unabbreviated tree.
func RenderShort(r *ShortReport, colorEnabled bool) string {
	if r == nil {
		return ""
	}
	var b strings.Builder
	num := ""
	if r.PRNumber > 0 {
		num = fmt.Sprintf(" #%d", r.PRNumber)
	}
	b.WriteString(colorize(colorEnabled, ansiBrightCyn, fmt.Sprintf("### Galdra PR%s Short (`%s` -> `%s`)", num, r.Branch, r.BaseRef)) + "\n\n")
	if r.PRURL != "" {
		b.WriteString("- **PR:** " + r.PRURL + "\n")
	}
	fmt.Fprintf(&b, "- **Head:** `%s` -> **Base:** `%s`\n- **Scope:** %d ahead / %d behind, %d files (%dms)\n- **Problem Solved (%s):** %s\n",
		shortSHA7(r.HeadSHA), shortSHA7(r.MergeBase), r.Ahead, r.Behind, r.FilesChanged, r.ElapsedMS, r.ProblemSource, r.ProblemSummary)
	for _, s := range r.SliceSummaries {
		b.WriteString("  - " + s + "\n")
	}
	b.WriteString(FormatFormalBlock(r.Formal, true))
	if len(r.DAGLines) > 0 {
		b.WriteString("\n#### Commit DAG (`<= 50` cols)\n\n```text\n" + strings.Join(r.DAGLines, "\n") + "\n```\n")
	}
	if ct := strings.TrimRight(r.CompactTree, "\n"); strings.TrimSpace(ct) != "" {
		b.WriteString("\n#### Unabbreviated Blast-Radius Tree\n\n```text\n" + ct + "\n```\n\n_Use `galdra pr review` for `[#N]` leaf diffs._\n")
	}
	return b.String()
}

func shortSHA7(sha string) string {
	if len(sha) > 7 {
		return sha[:7]
	}
	return sha
}

func compareCoordStrings(a, b string) int {
	pa, pb := parseCoordTuple(coordTokenRe.FindString(a)), parseCoordTuple(coordTokenRe.FindString(b))
	for i := 0; i < len(pa) && i < len(pb); i++ {
		if pa[i] != pb[i] {
			return pa[i] - pb[i]
		}
	}
	return strings.Compare(a, b)
}

func parseCoordTuple(s string) [4]int {
	var out [4]int
	for i, part := range strings.Split(s, ".") {
		if i >= 4 {
			break
		}
		out[i], _ = strconv.Atoi(part)
	}
	return out
}

func trimToCols(s string, maxCols int) string {
	if maxCols <= 0 || utf8.RuneCountInString(s) <= maxCols {
		return s
	}
	r := []rune(s)
	if maxCols <= 2 {
		return string(r[:maxCols])
	}
	return strings.TrimRight(string(r[:maxCols-1]), " -:") + "~"
}
