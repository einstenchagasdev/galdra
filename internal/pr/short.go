// Fast native PR short summary (< 5s), <= 50-col box-drawing DAG, and prose-first rendering.
package pr

import (
	"context"
	"fmt"
	"regexp"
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
	Formal         FormalSummary `json:"formal"`
	Commits        []ShortCommit `json:"commits"`
	DAGLines       []string      `json:"dag_lines"`
	CompactTree    string        `json:"compact_tree"`
	FilesChanged   int           `json:"files_changed"`
	ElapsedMS      int64         `json:"elapsed_ms"`
}

var coordTokenRe = regexp.MustCompile(`\b\d+\.\d+\.\d+(?:\.\d+)?\b`)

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
	prob, probSrc := prev.ProblemSummary, prev.ProblemSource
	if strings.TrimSpace(prob) == "" {
		prob, probSrc = prev.Title, "commit:"+shortSHA(prev.HeadSHA)
		if len(commits) > 0 && commits[0].Subject != "" {
			prob, probSrc = commits[0].Subject, "commit:"+commits[0].SHA
		} else if prob == "" {
			prob, probSrc = fmt.Sprintf("Inspects %d changed file(s) on %s relative to %s.", len(prev.ChangedFiles), prev.Branch, baseRef), "fallback:range"
		}
	}
	return &ShortReport{
		OK: prev.OK, Command: "pr short", PRNumber: opts.PRNumber, PRURL: opts.PRURL,
		Branch: prev.Branch, BaseRef: baseRef, HeadSHA: prev.HeadSHA, MergeBase: prev.MergeBase,
		Ahead: prev.Ahead, Behind: prev.Behind, ProblemSummary: prob, ProblemSource: probSrc,
		Formal: prev.Formal, Commits: commits, DAGLines: dagLines,
		CompactTree: prev.CompactTree, FilesChanged: len(prev.ChangedFiles), ElapsedMS: time.Since(start).Milliseconds(),
	}, nil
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
		lines = append(lines, trimToCols(fmt.Sprintf("%s%s [%s] %s", pfx, c.SHA, tag, c.Subject), maxDAGCols))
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

// RenderShort renders a prose-first PR briefing followed by <=50-col DAG and unabbreviated tree.
func RenderShort(r *ShortReport, colorEnabled bool) string {
	if r == nil {
		return ""
	}
	var b strings.Builder
	num := ""
	if r.PRNumber > 0 {
		num = fmt.Sprintf(" #%d", r.PRNumber)
	}
	b.WriteString(colorize(colorEnabled, ansiBrightCyn, fmt.Sprintf("### Galdra PR%s Short (\x60%s\x60 -> \x60%s\x60)", num, r.Branch, r.BaseRef)) + "\n\n")
	if r.PRURL != "" {
		b.WriteString("- **PR:** " + r.PRURL + "\n")
	}
	fmt.Fprintf(&b, "- **Head / Merge-Base:** \x60%s\x60 / \x60%s\x60 (+%d/-%d, %d files, %dms)\n- **Problem Solved (%s):** %s\n%s",
		shortSHA(r.HeadSHA), shortSHA(r.MergeBase), r.Ahead, r.Behind, r.FilesChanged, r.ElapsedMS, r.ProblemSource, r.ProblemSummary, FormatFormalBlock(r.Formal, true))
	if len(r.DAGLines) > 0 {
		b.WriteString("\n#### Commit DAG (\x60<= 50\x60 cols)\n\n\x60\x60\x60text\n" + strings.Join(r.DAGLines, "\n") + "\n\x60\x60\x60\n")
	}
	if ct := strings.TrimRight(r.CompactTree, "\n"); strings.TrimSpace(ct) != "" {
		b.WriteString("\n#### Unabbreviated Blast-Radius Tree\n\n\x60\x60\x60text\n" + ct + "\n\x60\x60\x60\n")
	}
	return b.String()
}

func trimToCols(s string, maxCols int) string {
	if maxCols <= 0 || utf8.RuneCountInString(s) <= maxCols {
		return s
	}
	r := []rune(s)
	if maxCols <= 3 {
		return string(r[:maxCols])
	}
	return strings.TrimRight(string(r[:maxCols-3]), " ") + "..."
}
