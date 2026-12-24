// Package pr implements Pull Request preview audits and annotated Blast-Radius Tree rendering.
package pr

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/brontesiastudio/galdra/internal/diag"
)

// ChangedFile records a repository-relative path, its Git change status (A, M, D, R, C, T),
// and a concise single-line purpose comment extracted deterministically from the file header.
type ChangedFile struct {
	Path         string         `json:"path"`
	Status       string         `json:"status"`
	Comment      string         `json:"comment,omitempty"`
	OldPath      string         `json:"old_path,omitempty"`
	AddedChars   int            `json:"added_chars,omitempty"`
	RemovedChars int            `json:"removed_chars,omitempty"`
	Leaves       []SemanticLeaf `json:"leaves,omitempty"`
}

// parseNameStatusZ parses NUL-delimited output from `git diff --name-status -z`.
func parseNameStatusZ(raw string) []ChangedFile {
	if raw == "" {
		return nil
	}
	tokens := strings.Split(raw, "\x00")
	var out []ChangedFile
	for i := 0; i < len(tokens); {
		tok := tokens[i]
		if tok == "" {
			i++
			continue
		}
		code := tok[:1]
		if code == "R" || code == "C" {
			if i+2 < len(tokens) {
				out = append(out, ChangedFile{Path: tokens[i+2], OldPath: tokens[i+1], Status: code})
				i += 3
				continue
			}
			break
		}
		if i+1 < len(tokens) {
			out = append(out, ChangedFile{Path: tokens[i+1], Status: code})
			i += 2
			continue
		}
		break
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].Path < out[j].Path
	})
	return out
}

// annotateChangedFiles populates concise purpose comments from repository file headers.
func annotateChangedFiles(repoDir string, files []ChangedFile) []ChangedFile {
	for i := range files {
		if files[i].Status == "D" {
			files[i].Comment = "deleted file"
			continue
		}
		if files[i].Comment != "" || repoDir == "" {
			continue
		}
		files[i].Comment = extractFileComment(filepath.Join(repoDir, filepath.FromSlash(files[i].Path)))
	}
	return files
}

func extractFileComment(fullPath string) string {
	f, err := os.Open(fullPath)
	if err != nil {
		return ""
	}
	defer f.Close()

	ext := strings.ToLower(filepath.Ext(fullPath))
	sc := bufio.NewScanner(f)
	for lineNum := 0; lineNum < 20 && sc.Scan(); lineNum++ {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			continue
		}
		switch ext {
		case ".md":
			if strings.HasPrefix(line, "# ") {
				return truncateComment(strings.TrimSpace(strings.TrimPrefix(line, "# ")))
			}
		case ".go":
			if strings.HasPrefix(line, "//") {
				c := strings.TrimSpace(strings.TrimPrefix(line, "//"))
				if c != "" {
					return truncateComment(c)
				}
			}
			if strings.HasPrefix(line, "package ") {
				return "Go source (" + line + ")"
			}
		default:
			if strings.HasPrefix(line, "#") && !strings.HasPrefix(line, "#!") {
				c := strings.TrimSpace(strings.TrimLeft(line, "#"))
				if c != "" {
					return truncateComment(c)
				}
			}
		}
	}
	return ""
}

func truncateComment(s string) string {
	const maxLen = 78
	s = strings.Join(strings.Fields(s), " ")
	if len(s) <= maxLen {
		return s
	}
	return s[:maxLen-3] + "..."
}

type treeNode struct {
	name     string
	status   string
	comment  string
	addC     int
	remC     int
	leaves   []SemanticLeaf
	isFile   bool
	children map[string]*treeNode
}

// BuildBlastRadiusTree renders a deterministic sorted ASCII directory tree showing
// every changed file annotated with its Git status badge ([A], [M], [D], [R]) and comment.
func BuildBlastRadiusTree(files []ChangedFile) string {
	if len(files) == 0 {
		return ""
	}
	root := &treeNode{name: ".", children: make(map[string]*treeNode)}
	for _, f := range files {
		clean := strings.TrimPrefix(strings.ReplaceAll(f.Path, "\\", "/"), "./")
		if clean == "" {
			continue
		}
		parts := strings.Split(clean, "/")
		cur := root
		for idx, part := range parts {
			child, ok := cur.children[part]
			if !ok {
				child = &treeNode{name: part, children: make(map[string]*treeNode)}
				cur.children[part] = child
			}
			if idx == len(parts)-1 {
				child.isFile = true
				child.status = f.Status
				child.comment = f.Comment
				child.addC, child.remC, child.leaves = f.AddedChars, f.RemovedChars, f.Leaves
			}
			cur = child
		}
	}
	var b strings.Builder
	b.WriteString(".\n")
	renderTreeChildren(&b, root, "")
	return b.String()
}

func renderTreeChildren(b *strings.Builder, node *treeNode, prefix string) {
	if len(node.children) == 0 {
		return
	}
	names := make([]string, 0, len(node.children))
	for k := range node.children {
		names = append(names, k)
	}
	sort.Slice(names, func(i, j int) bool {
		ci, cj := node.children[names[i]], node.children[names[j]]
		di, dj := len(ci.children) > 0 && !ci.isFile, len(cj.children) > 0 && !cj.isFile
		if di != dj {
			return di
		}
		return names[i] < names[j]
	})

	for idx, name := range names {
		child := node.children[name]
		last := idx == len(names)-1
		connector := "├── "
		nextPrefix := prefix + "│   "
		if last {
			connector = "└── "
			nextPrefix = prefix + "    "
		}
		if len(child.children) > 0 && !child.isFile {
			fmt.Fprintf(b, "%s%s%s/\n", prefix, connector, child.name)
			renderTreeChildren(b, child, nextPrefix)
		} else {
			badge, delta := child.status, ""
			if badge == "" {
				badge = "M"
			}
			if child.addC > 0 || child.remC > 0 {
				delta = fmt.Sprintf(" (+%dc / -%dc)", child.addC, child.remC)
			}
			if child.comment != "" {
				fmt.Fprintf(b, "%s%s%s [%s]%s  # %s\n", prefix, connector, child.name, badge, delta, child.comment)
			} else {
				fmt.Fprintf(b, "%s%s%s [%s]%s\n", prefix, connector, child.name, badge, delta)
			}
			for li, lf := range child.leaves {
				lConn := "├── "
				if li == len(child.leaves)-1 {
					lConn = "└── "
				}
				label := lf.Kind + " " + lf.Name
				if lf.Kind == "meta" {
					label = "meta"
				}
				fmt.Fprintf(b, "%s%s%s %s (+%dc / -%dc)\n", nextPrefix, lConn, lf.Status, label, lf.AddedChars, lf.RemovedChars)
			}
		}
	}
}

var (
	treeBraceGlobRe = regexp.MustCompile(`\{[^}]*,[^}]*\}`)
	treeWildcardRe  = regexp.MustCompile(`(^|[\s/])\*([./[:alnum:]_-]|$)|[./[:alnum:]_-]\*`)
	treeEllipsisRe  = regexp.MustCompile(`(├──|└──|[\s-])\.\.\.|\.\.\.\s*$`)
	treeAggCountRe  = regexp.MustCompile(`(?i)\([0-9]+\s+(files?|arquivos?|more|itens?)\)|\betc\.`)
	treePtrRecvRe   = regexp.MustCompile(`\(\*[A-Za-z0-9_]+\)`)
	treeCommentRe   = regexp.MustCompile(`\s{2,}#.*$`)
)

// CountOperations partitions changed files into pure additions ([A]) vs modifications ([M/D/R/C]).
func CountOperations(files []ChangedFile) (additions, modifications int) {
	for _, f := range files {
		if strings.HasPrefix(f.Status, "A") {
			additions++
		} else {
			modifications++
		}
	}
	return additions, modifications
}

// ValidateUnabbreviatedTree verifies that an ASCII Blast-Radius Tree contains zero
// brace-glob, wildcard, ellipsis, or count-aggregation abbreviations and includes
// every expected file verbatim.
func ValidateUnabbreviatedTree(tree string, expected []ChangedFile) error {
	for i, raw := range strings.Split(strings.ReplaceAll(tree, "\r\n", "\n"), "\n") {
		if !strings.Contains(raw, "├──") && !strings.Contains(raw, "└──") {
			continue
		}
		check := treePtrRecvRe.ReplaceAllString(treeCommentRe.ReplaceAllString(raw, ""), "(PTR)")
		if treeBraceGlobRe.MatchString(check) || treeWildcardRe.MatchString(check) || treeEllipsisRe.MatchString(check) || treeAggCountRe.MatchString(check) {
			return diag.Contract("pr tree", diag.ReasonTreeAbbreviated, fmt.Sprintf("line %d abbreviates blast-radius tree: %s", i+1, strings.TrimSpace(raw)))
		}
	}
	for _, f := range expected {
		base := filepath.Base(filepath.FromSlash(f.Path))
		if base != "" && !strings.Contains(tree, base) {
			return diag.Contract("pr tree", diag.ReasonTreeAbbreviated, fmt.Sprintf("blast-radius tree omits changed file %q", f.Path))
		}
	}
	return nil
}
