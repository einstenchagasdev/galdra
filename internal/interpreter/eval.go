// Evaluates a parsed and typechecked .galdra AST into a deterministic, budget-bounded ResolvedPlan IR.
package interpreter

import (
	"cmp"
	"fmt"
	"path/filepath"
	"slices"
	"sort"
	"strings"
)

const (
	// MaxDepth bounds maximum directory nesting depth to prevent pathological path expansion.
	MaxDepth = 16
	// MaxNodes bounds total materializable nodes to prevent Billion-Laughs DAG explosion.
	MaxNodes = 256
)

// ResolvedNode represents a concrete directory node in the compiled plan IR.
type ResolvedNode struct {
	Name      string   `json:"name"`
	RelPath   string   `json:"rel_path"`
	Kind      string   `json:"kind"` // "pure_container", "vault", or "dir"
	Requires  string   `json:"requires,omitempty"`
	Gate      string   `json:"gate,omitempty"`
	Locked    bool     `json:"locked"`
	Pipeline  []string `json:"pipeline,omitempty"`
	Skeleton  []string `json:"skeleton,omitempty"`
	FirstLeaf string   `json:"first_leaf,omitempty"`
}

// ResolvedPlan is the compiled IR emitted by EvaluateScript.
type ResolvedPlan struct {
	ScriptName string            `json:"script_name"`
	Params     map[string]string `json:"params"`
	Nodes      []ResolvedNode    `json:"nodes"`
}

// EvaluateScript binds parameters into a ScriptDecl and produces a deterministic,
// collision-free, budget-bounded ResolvedPlan IR.
func EvaluateScript(f *File, scriptName string, args map[string]string) (*ResolvedPlan, error) {
	var target *ScriptDecl
	for i := range f.Scripts {
		if f.Scripts[i].Name == scriptName {
			target = &f.Scripts[i]
			break
		}
	}
	if target == nil {
		return nil, &CompileError{
			Reason:  ErrUndefinedSymbol,
			Message: fmt.Sprintf("script %q not found", scriptName),
		}
	}

	bound := make(map[string]string, len(target.Params))
	for _, p := range target.Params {
		val, ok := args[p.Name]
		if !ok || strings.TrimSpace(val) == "" {
			return nil, &CompileError{
				Reason:  ErrMissingRequiredArg,
				Message: fmt.Sprintf("missing required argument %q for script %q", p.Name, scriptName),
				Line:    p.Line,
				Column:  p.Column,
			}
		}
		bound[p.Name] = val
	}

	plan := &ResolvedPlan{
		ScriptName: scriptName,
		Params:     bound,
	}
	seenLower := make(map[string]string)

	addNode := func(node ResolvedNode, line, col int) error {
		clean, err := normalizeAndCheckRelPath(node.RelPath, line, col)
		if err != nil {
			return err
		}
		if len(plan.Nodes) >= MaxNodes {
			return &CompileError{
				Reason:  ErrBudgetExceeded,
				Message: fmt.Sprintf("plan exceeds MaxNodes budget (%d)", MaxNodes),
				Line:    line,
				Column:  col,
			}
		}
		lower := strings.ToLower(clean)
		if prev, exists := seenLower[lower]; exists {
			return &CompileError{
				Reason:  ErrPathCollision,
				Message: fmt.Sprintf("canonical path collision between %q and %q", prev, clean),
				Line:    line,
				Column:  col,
			}
		}
		seenLower[lower] = clean
		node.RelPath = clean
		plan.Nodes = append(plan.Nodes, node)
		return nil
	}

	for _, c := range target.Containers {
		cName := interpolate(c.Name, bound)
		req := ""
		if c.Requires != nil {
			req = interpolate(c.Requires.Target, bound)
		}
		locked := c.Requires != nil && c.Gate == "human_go"
		if err := addNode(ResolvedNode{
			Name:     cName,
			RelPath:  cName,
			Kind:     "pure_container",
			Requires: req,
			Gate:     c.Gate,
			Locked:   locked,
		}, c.Line, c.Column); err != nil {
			return nil, err
		}
		for _, v := range c.Vaults {
			vName := interpolate(v.Name, bound)
			relPath := filepath.ToSlash(filepath.Join(cName, vName))
			vReq := ""
			if v.Requires != nil {
				vReq = interpolate(v.Requires.Target, bound)
			}
			vLocked := v.Requires != nil && v.Gate == "human_go"
			if err := addNode(ResolvedNode{
				Name:      vName,
				RelPath:   relPath,
				Kind:      nodeKind(v.Kind),
				Requires:  vReq,
				Gate:      v.Gate,
				Locked:    vLocked,
				Pipeline:  v.Pipeline,
				Skeleton:  v.Skeleton,
				FirstLeaf: interpolate(v.FirstLeaf, bound),
			}, v.Line, v.Column); err != nil {
				return nil, err
			}
		}
	}

	for _, v := range target.Vaults {
		vName := interpolate(v.Name, bound)
		vReq := ""
		if v.Requires != nil {
			vReq = interpolate(v.Requires.Target, bound)
		}
		vLocked := v.Requires != nil && v.Gate == "human_go"
		if err := addNode(ResolvedNode{
			Name:      vName,
			RelPath:   vName,
			Kind:      nodeKind(v.Kind),
			Requires:  vReq,
			Gate:      v.Gate,
			Locked:    vLocked,
			Pipeline:  v.Pipeline,
			Skeleton:  v.Skeleton,
			FirstLeaf: interpolate(v.FirstLeaf, bound),
		}, v.Line, v.Column); err != nil {
			return nil, err
		}
	}

	// Canonical Maxwell rigidity sort: shallow parents first, then lexicographical RelPath.
	slices.SortFunc(plan.Nodes, func(a, b ResolvedNode) int {
		da := strings.Count(a.RelPath, "/")
		db := strings.Count(b.RelPath, "/")
		if c := cmp.Compare(da, db); c != 0 {
			return c
		}
		return cmp.Compare(a.RelPath, b.RelPath)
	})

	return plan, nil
}

func nodeKind(k string) string {
	if k == "dir" {
		return "dir"
	}
	return "vault"
}

func normalizeAndCheckRelPath(rel string, line, col int) (string, error) {
	if strings.TrimSpace(rel) == "" || filepath.IsAbs(rel) {
		return "", &CompileError{
			Reason:  ErrInvalidTemplateArg,
			Message: fmt.Sprintf("invalid relative path %q", rel),
			Line:    line,
			Column:  col,
		}
	}
	cleaned := filepath.ToSlash(filepath.Clean(strings.ReplaceAll(rel, "\\", "/")))
	if cleaned == "." || cleaned == "" || strings.HasPrefix(cleaned, "/") {
		return "", &CompileError{
			Reason:  ErrInvalidTemplateArg,
			Message: fmt.Sprintf("invalid relative path %q", rel),
			Line:    line,
			Column:  col,
		}
	}
	segs := strings.Split(cleaned, "/")
	if len(segs) > MaxDepth {
		return "", &CompileError{
			Reason:  ErrBudgetExceeded,
			Message: fmt.Sprintf("path %q exceeds MaxDepth budget (%d)", cleaned, MaxDepth),
			Line:    line,
			Column:  col,
		}
	}
	for _, seg := range segs {
		if seg == ".." || seg == "" {
			return "", &CompileError{
				Reason:  ErrInvalidTemplateArg,
				Message: fmt.Sprintf("path traversal not allowed in %q", rel),
				Line:    line,
				Column:  col,
			}
		}
	}
	return cleaned, nil
}

func interpolate(s string, params map[string]string) string {
	if len(params) == 0 || !strings.Contains(s, "${") {
		return s
	}
	keys := make([]string, 0, len(params))
	for k := range params {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	oldnew := make([]string, 0, len(keys)*2)
	for _, k := range keys {
		oldnew = append(oldnew, "${"+k+"}", params[k])
	}
	return strings.NewReplacer(oldnew...).Replace(s)
}
