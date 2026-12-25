// Semantic leaf diffing for Go AST declarations, Markdown sections, and fallback text hunks.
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

	"github.com/brontesiastudio/galdra/internal/diag"
	"github.com/brontesiastudio/galdra/internal/gitx"
)

// DefaultLeafLiteralMax is the changed-line ceiling for verbatim literal leaf diffs.
const DefaultLeafLiteralMax = 5

// SemanticLeaf describes a single changed Go declaration, Markdown section, or fallback hunk.
type SemanticLeaf struct {
	Kind         string   `json:"kind"`
	Name         string   `json:"name"`
	Status       string   `json:"status"`
	AddedChars   int      `json:"added_chars"`
	RemovedChars int      `json:"removed_chars"`
	AddedLines   int      `json:"added_lines"`
	RemovedLines int      `json:"removed_lines"`
	ChangedLines int      `json:"changed_lines"`
	RenderMode   string   `json:"render_mode,omitempty"`
	LiteralDiff  []string `json:"literal_diff,omitempty"`
	SummaryHint  string   `json:"summary_hint,omitempty"`
}

// ValidateLeafMode checks whether leafMode is supported (all or code-and-modified).
func ValidateLeafMode(mode string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "", "all":
		return "all", nil
	case "code-and-modified":
		return "code-and-modified", nil
	default:
		return "", diag.Contract("pr", diag.ReasonInvalidFlag, fmt.Sprintf("unsupported leaf-mode %q (expected all or code-and-modified)", mode)).
			WithHint("Pass --leaf-mode=all or --leaf-mode=code-and-modified.")
	}
}

func enrichChangedFiles(ctx context.Context, git *gitx.GitRunner, baseRef, headRef string, staged bool, files []ChangedFile, leafMode string, literalMax int) []ChangedFile {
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
		if shouldExtractLeaves(cf.Path, cf.Status, leafMode) {
			if literalMax == DefaultLeafLiteralMax {
				cf.Leaves = DiffSemanticLeaves(cf.Path, baseSrc, headSrc)
			} else {
				cf.Leaves = DiffSemanticLeavesWithOptions(cf.Path, baseSrc, headSrc, literalMax)
			}
		}
	}
	return files
}

func shouldExtractLeaves(path, status, leafMode string) bool {
	if leafMode != "code-and-modified" || ClassifyArtifactKind(path) != ArtifactDoc {
		return true
	}
	return status != "A" && status != "D"
}

// DiffSemanticLeaves extracts deterministic semantic leaves using DefaultLeafLiteralMax.
func DiffSemanticLeaves(path, baseSrc, headSrc string) []SemanticLeaf {
	return DiffSemanticLeavesWithOptions(path, baseSrc, headSrc, DefaultLeafLiteralMax)
}

// DiffSemanticLeavesWithOptions extracts semantic leaves for .go, .md, and fallback text files.
type leafBody struct {
	canon  string
	pretty string
}

func wrapPlainLeaves(m map[string]string) map[string]leafBody {
	if m == nil {
		return nil
	}
	out := make(map[string]leafBody, len(m))
	for k, v := range m {
		out[k] = leafBody{canon: v, pretty: v}
	}
	return out
}

func DiffSemanticLeavesWithOptions(path, baseSrc, headSrc string, literalMax int) []SemanticLeaf {
	if literalMax <= 0 {
		literalMax = DefaultLeafLiteralMax
	}
	var oldMap, newMap map[string]leafBody
	switch strings.ToLower(filepath.Ext(path)) {
	case ".go":
		oldMap, newMap = extractGoLeaves(baseSrc), extractGoLeaves(headSrc)
	case ".md":
		oldMap, newMap = wrapPlainLeaves(extractMarkdownLeaves(baseSrc)), wrapPlainLeaves(extractMarkdownLeaves(headSrc))
	default:
		oldMap, newMap = wrapPlainLeaves(extractFallbackHunk(path, baseSrc)), wrapPlainLeaves(extractFallbackHunk(path, headSrc))
	}
	var leaves []SemanticLeaf
	emit := func(k, st string, o, n leafBody) {
		kind, name, _ := strings.Cut(k, "\x00")
		addC, remC := charDelta(o.canon, n.canon)
		addL, remL, entries := computeLineDiff(o.pretty, n.pretty)
		changedL := addL + remL
		lf := SemanticLeaf{
			Kind: kind, Name: name, Status: st,
			AddedChars: addC, RemovedChars: remC,
			AddedLines: addL, RemovedLines: remL, ChangedLines: changedL,
		}
		maxLine := 0
		for _, e := range entries {
			if len(e.text) > maxLine {
				maxLine = len(e.text)
			}
		}
		if changedL <= literalMax && len(entries) > 0 && maxLine <= 240 {
			lf.RenderMode = "literal"
			lf.LiteralDiff = dedentDiffLines(entries)
		} else {
			lf.RenderMode = "synthesize"
			body := n.pretty
			if body == "" {
				body = o.pretty
			}
			lf.SummaryHint = extractSummaryHint(kind, name, body)
		}
		leaves = append(leaves, lf)
	}
	for k, n := range newMap {
		if o, ok := oldMap[k]; !ok {
			emit(k, "+", leafBody{}, n)
		} else if o.canon != n.canon {
			emit(k, "~", o, n)
		}
	}
	for k, o := range oldMap {
		if _, ok := newMap[k]; !ok {
			emit(k, "-", o, leafBody{})
		}
	}
	sort.Slice(leaves, func(i, j int) bool {
		return leaves[i].Kind < leaves[j].Kind || (leaves[i].Kind == leaves[j].Kind && leaves[i].Name < leaves[j].Name)
	})
	return leaves
}

func extractFallbackHunk(path, src string) map[string]string {
	if strings.ContainsRune(src, '\x00') {
		return nil
	}
	norm := normalizeLines(src)
	if norm == "" {
		return nil
	}
	name := filepath.Base(filepath.FromSlash(path))
	if name == "" || name == "." {
		name = "hunk"
	}
	return map[string]string{"hunk\x00" + name: norm}
}

func extractGoLeaves(src string) map[string]leafBody {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "", src, 0)
	if err != nil {
		return nil
	}
	out := make(map[string]leafBody)
	put := func(kind, name string, node any) {
		var cbuf, pbuf bytes.Buffer
		if format.Node(&cbuf, token.NewFileSet(), node) != nil {
			return
		}
		pretty := normalizeLines(cbuf.String())
		if format.Node(&pbuf, fset, node) == nil {
			pretty = normalizeLines(pbuf.String())
		}
		key := kind + "\x00" + name
		for idx := 2; out[key].canon != ""; idx++ {
			key = fmt.Sprintf("%s\x00%s#%d", kind, name, idx)
		}
		out[key] = leafBody{canon: normalizeLines(cbuf.String()), pretty: pretty}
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

type diffLine struct {
	sign byte
	text string
}

func splitRawLines(s string) []string {
	if s == "" {
		return nil
	}
	return strings.Split(s, "\n")
}

func computeLineDiff(oldText, newText string) (added, removed int, entries []diffLine) {
	ol, nl := splitRawLines(oldText), splitRawLines(newText)
	for len(ol) > 0 && len(nl) > 0 && ol[0] == nl[0] {
		ol, nl = ol[1:], nl[1:]
	}
	for len(ol) > 0 && len(nl) > 0 && ol[len(ol)-1] == nl[len(nl)-1] {
		ol, nl = ol[:len(ol)-1], nl[:len(nl)-1]
	}
	m, n := len(ol), len(nl)
	if m*n > 4096 {
		return n, m, nil
	}
	stride := n + 1
	dp := make([]int, (m+1)*stride)
	for i := m - 1; i >= 0; i-- {
		for j := n - 1; j >= 0; j-- {
			if ol[i] == nl[j] {
				dp[i*stride+j] = dp[(i+1)*stride+j+1] + 1
			} else if dp[(i+1)*stride+j] >= dp[i*stride+j+1] {
				dp[i*stride+j] = dp[(i+1)*stride+j]
			} else {
				dp[i*stride+j] = dp[i*stride+j+1]
			}
		}
	}
	i, j := 0, 0
	for i < m && j < n {
		if ol[i] == nl[j] {
			i++
			j++
		} else if dp[(i+1)*stride+j] >= dp[i*stride+j+1] {
			entries, removed, i = append(entries, diffLine{'-', ol[i]}), removed+1, i+1
		} else {
			entries, added, j = append(entries, diffLine{'+', nl[j]}), added+1, j+1
		}
	}
	for ; i < m; i++ {
		entries, removed = append(entries, diffLine{'-', ol[i]}), removed+1
	}
	for ; j < n; j++ {
		entries, added = append(entries, diffLine{'+', nl[j]}), added+1
	}
	return added, removed, entries
}

func dedentDiffLines(entries []diffLine) []string {
	if len(entries) == 0 {
		return nil
	}
	leadingWS := func(s string) string {
		i := 0
		for i < len(s) && (s[i] == ' ' || s[i] == '\t') {
			i++
		}
		return s[:i]
	}
	prefix := leadingWS(entries[0].text)
	for _, e := range entries[1:] {
		ws := leadingWS(e.text)
		k := 0
		for k < len(prefix) && k < len(ws) && prefix[k] == ws[k] {
			k++
		}
		prefix = prefix[:k]
		if prefix == "" {
			break
		}
	}
	out := make([]string, len(entries))
	for i, e := range entries {
		out[i] = fmt.Sprintf("%c %s", e.sign, strings.TrimPrefix(e.text, prefix))
	}
	return out
}

func extractSummaryHint(kind, name, body string) string {
	for _, line := range splitRawLines(body) {
		if t := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(line), "{")); t != "" {
			return truncateComment(t)
		}
	}
	return kind + " " + name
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
