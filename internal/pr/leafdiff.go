// Semantic leaf diffing for Go AST declarations and Markdown sections.
package pr

import (
	"bytes"
	"context"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"path/filepath"
	"sort"
	"strings"

	"github.com/brontesiastudio/galdra/internal/gitx"
)

// SemanticLeaf describes a single changed Go declaration or Markdown section.
type SemanticLeaf struct {
	Kind         string `json:"kind"`
	Name         string `json:"name"`
	Status       string `json:"status"`
	AddedChars   int    `json:"added_chars"`
	RemovedChars int    `json:"removed_chars"`
}

func enrichChangedFiles(ctx context.Context, git *gitx.GitRunner, baseRef, headRef string, staged bool, files []ChangedFile) []ChangedFile {
	for i := range files {
		cf := &files[i]
		basePath, ref := cf.Path, headRef+":"+cf.Path
		if cf.OldPath != "" {
			basePath = cf.OldPath
		}
		if staged {
			ref = ":" + cf.Path
		}
		var baseSrc, headSrc string
		if cf.Status != "A" && baseRef != "" {
			baseSrc, _ = git.Run(ctx, "show", baseRef+":"+basePath)
		}
		if cf.Status != "D" {
			headSrc, _ = git.Run(ctx, "show", ref)
		}
		cf.AddedChars, cf.RemovedChars = charDelta(baseSrc, headSrc)
		cf.Leaves = DiffSemanticLeaves(cf.Path, baseSrc, headSrc)
	}
	return files
}

// DiffSemanticLeaves extracts deterministic semantic leaves for .go and .md files.
func DiffSemanticLeaves(path, baseSrc, headSrc string) []SemanticLeaf {
	var oldMap, newMap map[string]string
	switch strings.ToLower(filepath.Ext(path)) {
	case ".go":
		oldMap, newMap = extractGoLeaves(baseSrc), extractGoLeaves(headSrc)
	case ".md":
		oldMap, newMap = extractMarkdownLeaves(baseSrc), extractMarkdownLeaves(headSrc)
	default:
		return nil
	}
	var leaves []SemanticLeaf
	emit := func(k, st, o, n string) {
		kind, name, _ := strings.Cut(k, "\x00")
		add, rem := charDelta(o, n)
		leaves = append(leaves, SemanticLeaf{Kind: kind, Name: name, Status: st, AddedChars: add, RemovedChars: rem})
	}
	for k, n := range newMap {
		if o, ok := oldMap[k]; !ok {
			emit(k, "+", "", n)
		} else if o != n {
			emit(k, "~", o, n)
		}
	}
	for k, o := range oldMap {
		if _, ok := newMap[k]; !ok {
			emit(k, "-", o, "")
		}
	}
	sort.Slice(leaves, func(i, j int) bool {
		return leaves[i].Kind < leaves[j].Kind || (leaves[i].Kind == leaves[j].Kind && leaves[i].Name < leaves[j].Name)
	})
	return leaves
}

func extractGoLeaves(src string) map[string]string {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "", src, 0)
	if err != nil {
		return nil
	}
	out := make(map[string]string)
	put := func(kind, name string, node any) {
		var buf bytes.Buffer
		if format.Node(&buf, token.NewFileSet(), node) != nil {
			return
		}
		key := kind + "\x00" + name
		for idx := 2; out[key] != ""; idx++ {
			key = fmt.Sprintf("%s\x00%s#%d", kind, name, idx)
		}
		out[key] = normalizeLines(buf.String())
	}
	for _, decl := range file.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			name := d.Name.Name
			if d.Recv != nil && len(d.Recv.List) > 0 {
				var rb bytes.Buffer
				if format.Node(&rb, fset, d.Recv.List[0].Type) == nil {
					name = fmt.Sprintf("(%s).%s", strings.TrimSpace(rb.String()), name)
				}
			}
			put("func", name, d)
		case *ast.GenDecl:
			if d.Tok != token.TYPE && d.Tok != token.VAR && d.Tok != token.CONST {
				continue
			}
			kind := strings.ToLower(d.Tok.String())
			for _, spec := range d.Specs {
				if ts, ok := spec.(*ast.TypeSpec); ok {
					put(kind, ts.Name.Name, &ast.GenDecl{Tok: d.Tok, Specs: []ast.Spec{ts}})
				} else if vs, ok := spec.(*ast.ValueSpec); ok {
					names := make([]string, len(vs.Names))
					for i, id := range vs.Names {
						names[i] = id.Name
					}
					put(kind, strings.Join(names, ","), &ast.GenDecl{Tok: d.Tok, Specs: []ast.Spec{vs}})
				}
			}
		}
	}
	return out
}

func extractMarkdownLeaves(src string) map[string]string {
	if strings.TrimSpace(src) == "" {
		return nil
	}
	out := make(map[string]string)
	kind, name, inFence := "section", "preamble", false
	var cur []string
	flush := func() {
		if body := normalizeLines(strings.Join(cur, "\n")); body != "" {
			out[kind+"\x00"+name] = body
		}
		cur = cur[:0]
	}
	for _, raw := range strings.Split(strings.ReplaceAll(src, "\r\n", "\n"), "\n") {
		trim := strings.TrimSpace(raw)
		if strings.HasPrefix(trim, "```") || strings.HasPrefix(trim, "~~~") {
			inFence = !inFence
		}
		if !inFence && strings.HasPrefix(trim, "<!-- meta:start -->") {
			flush()
			kind, name = "meta", "meta"
		} else if !inFence && (strings.HasPrefix(trim, "## ") || strings.HasPrefix(trim, "### ")) {
			flush()
			kind, name = "section", strings.TrimSpace(strings.TrimLeft(trim, "#"))
		}
		cur = append(cur, raw)
	}
	flush()
	return out
}

func normalizeLines(s string) string {
	var lines []string
	for _, l := range strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n") {
		if t := strings.TrimRight(l, " \t"); strings.TrimSpace(t) != "" {
			lines = append(lines, t)
		}
	}
	return strings.Join(lines, "\n")
}

func charDelta(a, b string) (added, removed int) {
	if a == b {
		return 0, 0
	}
	al, bl := splitNonEmptyLines(a), splitNonEmptyLines(b)
	for len(al) > 0 && len(bl) > 0 && al[0] == bl[0] {
		al, bl = al[1:], bl[1:]
	}
	for len(al) > 0 && len(bl) > 0 && al[len(al)-1] == bl[len(bl)-1] {
		al, bl = al[:len(al)-1], bl[:len(bl)-1]
	}
	counts := make(map[string]int, len(al))
	for _, l := range al {
		counts[l]++
	}
	for _, l := range bl {
		if counts[l] > 0 {
			counts[l]--
		} else {
			added += len(l)
		}
	}
	for l, n := range counts {
		removed += n * len(l)
	}
	if added == 0 && removed == 0 {
		added, removed = len(strings.Join(bl, "")), len(strings.Join(al, ""))
	}
	return added, removed
}
