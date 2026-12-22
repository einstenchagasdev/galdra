package pr

import (
	"fmt"
	"sort"
	"strings"
)

// ChangedFile records a repository-relative path and its Git change status (A, M, D, R, C, T).
type ChangedFile struct {
	Path   string `json:"path"`
	Status string `json:"status"`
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
			// Rename/Copy emits: <status>\0<old-path>\0<new-path>\0
			if i+2 < len(tokens) {
				out = append(out, ChangedFile{Path: tokens[i+2], Status: code})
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

type treeNode struct {
	name     string
	status   string
	isFile   bool
	children map[string]*treeNode
}

// BuildBlastRadiusTree renders a deterministic sorted ASCII directory tree showing
// every changed file annotated with its Git status badge ([A], [M], [D], [R]).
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
			return di // directories first, then files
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
			badge := child.status
			if badge == "" {
				badge = "M"
			}
			fmt.Fprintf(b, "%s%s%s [%s]\n", prefix, connector, child.name, badge)
		}
	}
}
