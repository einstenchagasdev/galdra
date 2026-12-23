package guard

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/brontesiastudio/galdra/internal/diag"
	"github.com/brontesiastudio/galdra/internal/gitx"
)

// GraphOptions configures DAG graph projection.
type GraphOptions struct {
	RepoDir string
	Format  string
	Range   string
}

// GraphNode represents a commit or governed document node in the projected DAG.
type GraphNode struct {
	ID         string   `json:"id"`
	Kind       string   `json:"kind"`
	Label      string   `json:"label"`
	Parents    []string `json:"parents,omitempty"`
	Mutability string   `json:"mutability,omitempty"`
}

// GraphEdge represents a directed edge From -> To.
type GraphEdge struct {
	From string `json:"from"`
	To   string `json:"to"`
}

// GraphData is the deterministic topological projection of Git commits and governed docs.
type GraphData struct {
	Nodes []GraphNode `json:"nodes"`
	Edges []GraphEdge `json:"edges"`
}

// BuildGraph collects Git Merkle commits and governed ADR/doc nodes in deterministic order.
func BuildGraph(ctx context.Context, opts GraphOptions) (*GraphData, error) {
	repoDir := opts.RepoDir
	if repoDir == "" {
		wd, err := os.Getwd()
		if err != nil {
			return nil, diag.Runtime("dag graph", diag.ReasonIO, fmt.Sprintf("resolve working directory: %v", err))
		}
		repoDir = wd
	}

	data := &GraphData{}
	git := gitx.NewGitRunner(repoDir)

	_, headErr := git.Run(ctx, "rev-parse", "--verify", "HEAD")
	if gitx.IsGitMissing(headErr) {
		return nil, diag.Runtime("dag graph", diag.ReasonSubstrateMissing, "git executable not found in PATH")
	}

	if headErr == nil {
		logArgs := []string{"log", "--topo-order", "--reverse", "--format=%H%x1f%P%x1f%s%x1e"}
		if opts.Range != "" {
			logArgs = append(logArgs, opts.Range)
		} else {
			logArgs = append(logArgs, "-n", "50", "HEAD")
		}
		out, err := git.Run(ctx, logArgs...)
		if err != nil {
			return nil, diag.Runtime("dag graph", diag.ReasonSubstrateFailed, fmt.Sprintf("git log failed: %v", err))
		}

		commitSet := make(map[string]bool)
		var commits []GraphNode
		for _, rec := range strings.Split(out, "\x1e") {
			rec = strings.TrimSpace(rec)
			if rec == "" {
				continue
			}
			parts := strings.SplitN(rec, "\x1f", 3)
			if len(parts) < 3 {
				continue
			}
			sha := strings.TrimSpace(parts[0])
			short := sha
			if len(short) > 7 {
				short = short[:7]
			}
			var parents []string
			for _, p := range strings.Fields(parts[1]) {
				if len(p) > 7 {
					parents = append(parents, p[:7])
				} else {
					parents = append(parents, p)
				}
			}
			subject := strings.TrimSpace(parts[2])
			commitSet[short] = true
			commits = append(commits, GraphNode{
				ID:      "commit:" + short,
				Kind:    "commit",
				Label:   fmt.Sprintf("%s %s", short, subject),
				Parents: parents,
			})
		}

		for _, c := range commits {
			data.Nodes = append(data.Nodes, c)
			for _, p := range c.Parents {
				if commitSet[p] {
					data.Edges = append(data.Edges, GraphEdge{
						From: "commit:" + p,
						To:   c.ID,
					})
				}
			}
		}
	}

	// Collect governed ADR / doc nodes in deterministic order.
	var docNodes []GraphNode
	docIDs := make(map[string]bool)
	docDeps := make(map[string][]string)

	for _, dirName := range governedDirs {
		root := filepath.Join(repoDir, dirName)
		info, err := os.Stat(root)
		if err != nil || !info.IsDir() {
			continue
		}
		var files []string
		_ = filepath.WalkDir(root, func(path string, d fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return nil
			}
			if !d.IsDir() && strings.HasSuffix(d.Name(), ".md") {
				files = append(files, path)
			}
			return nil
		})
		sort.Strings(files)
		for _, absPath := range files {
			raw, err := os.ReadFile(absPath)
			if err != nil {
				continue
			}
			bm, ok := ParseFooterBackmatter(string(raw))
			if !ok {
				continue
			}
			id := bm.Fields["id"]
			if id == "" || docIDs[id] {
				continue
			}
			docIDs[id] = true
			kind := bm.Fields["node_type"]
			if kind == "" {
				kind = "doc"
			}
			title := bm.Fields["title"]
			if title == "" {
				title = id
			}
			docNodes = append(docNodes, GraphNode{
				ID:         "doc:" + id,
				Kind:       kind,
				Label:      title,
				Mutability: bm.Fields["mutability"],
			})
			if len(bm.DependsOn) > 0 {
				docDeps[id] = append([]string{}, bm.DependsOn...)
			}
		}
	}

	sort.Slice(docNodes, func(i, j int) bool {
		return docNodes[i].ID < docNodes[j].ID
	})
	data.Nodes = append(data.Nodes, docNodes...)

	for _, dn := range docNodes {
		rawID := strings.TrimPrefix(dn.ID, "doc:")
		for _, dep := range docDeps[rawID] {
			if docIDs[dep] {
				data.Edges = append(data.Edges, GraphEdge{
					From: "doc:" + dep,
					To:   dn.ID,
				})
			}
		}
	}

	return data, nil
}

// RenderGraph formats data into ansi, mermaid, or d2.
func RenderGraph(data *GraphData, format string) (string, error) {
	if format == "" {
		format = "ansi"
	}
	switch format {
	case "ansi":
		return renderANSI(data), nil
	case "mermaid":
		return renderMermaid(data), nil
	case "d2":
		return renderD2(data), nil
	default:
		return "", diag.Contract("dag graph", diag.ReasonInvalidFlag, fmt.Sprintf("unsupported graph format %q (expected ansi, mermaid, or d2)", format))
	}
}

func renderANSI(data *GraphData) string {
	var b strings.Builder
	b.WriteString("Galdra DAG Projection\n")
	for _, n := range data.Nodes {
		if n.Mutability != "" {
			fmt.Fprintf(&b, "  * [%s:%s] %s (%s)\n", n.Kind, n.Mutability, n.Label, n.ID)
		} else {
			fmt.Fprintf(&b, "  * [%s] %s\n", n.Kind, n.Label)
		}
	}
	if len(data.Edges) > 0 {
		b.WriteString("Edges:\n")
		for _, e := range data.Edges {
			fmt.Fprintf(&b, "  %s -> %s\n", e.From, e.To)
		}
	}
	return b.String()
}

func sanitizeGraphID(id string) string {
	var b strings.Builder
	for _, r := range id {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '_' {
			b.WriteRune(r)
		} else {
			b.WriteByte('_')
		}
	}
	return b.String()
}

func escapeLabel(s string) string {
	s = strings.ReplaceAll(s, `"`, `'`)
	s = strings.ReplaceAll(s, "\n", " ")
	return s
}

func renderMermaid(data *GraphData) string {
	var b strings.Builder
	b.WriteString("flowchart TD\n")
	for _, n := range data.Nodes {
		fmt.Fprintf(&b, "  %s[\"%s\"]\n", sanitizeGraphID(n.ID), escapeLabel(n.Label))
	}
	for _, e := range data.Edges {
		fmt.Fprintf(&b, "  %s --> %s\n", sanitizeGraphID(e.From), sanitizeGraphID(e.To))
	}
	return b.String()
}

func renderD2(data *GraphData) string {
	var b strings.Builder
	for _, n := range data.Nodes {
		fmt.Fprintf(&b, "%s: \"%s\"\n", sanitizeGraphID(n.ID), escapeLabel(n.Label))
	}
	for _, e := range data.Edges {
		fmt.Fprintf(&b, "%s -> %s\n", sanitizeGraphID(e.From), sanitizeGraphID(e.To))
	}
	return b.String()
}
