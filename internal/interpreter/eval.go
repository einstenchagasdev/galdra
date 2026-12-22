package interpreter

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"
)

// ResolvedNode represents a concrete directory node in the compiled plan IR.
type ResolvedNode struct {
	Name      string   `json:"name"`
	RelPath   string   `json:"rel_path"`
	Kind      string   `json:"kind"` // "pure_container" or "vault"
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

// EvaluateScript binds parameters into a ScriptDecl and produces a ResolvedPlan IR.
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

	for _, c := range target.Containers {
		cName := interpolate(c.Name, bound)
		if err := validateRelPath(cName, c.Line, c.Column); err != nil {
			return nil, err
		}
		req := ""
		if c.Requires != nil {
			req = interpolate(c.Requires.Target, bound)
		}
		locked := c.Requires != nil && c.Gate == "human_go"
		plan.Nodes = append(plan.Nodes, ResolvedNode{
			Name:     cName,
			RelPath:  cName,
			Kind:     "pure_container",
			Requires: req,
			Gate:     c.Gate,
			Locked:   locked,
		})
		for _, v := range c.Vaults {
			vName := interpolate(v.Name, bound)
			relPath := filepath.Join(cName, vName)
			if err := validateRelPath(relPath, v.Line, v.Column); err != nil {
				return nil, err
			}
			vReq := ""
			if v.Requires != nil {
				vReq = interpolate(v.Requires.Target, bound)
			}
			vLocked := v.Requires != nil && v.Gate == "human_go"
			plan.Nodes = append(plan.Nodes, ResolvedNode{
				Name:      vName,
				RelPath:   relPath,
				Kind:      nodeKind(v.Kind),
				Requires:  vReq,
				Gate:      v.Gate,
				Locked:    vLocked,
				Pipeline:  v.Pipeline,
				Skeleton:  v.Skeleton,
				FirstLeaf: interpolate(v.FirstLeaf, bound),
			})
		}
	}

	for _, v := range target.Vaults {
		vName := interpolate(v.Name, bound)
		if err := validateRelPath(vName, v.Line, v.Column); err != nil {
			return nil, err
		}
		vReq := ""
		if v.Requires != nil {
			vReq = interpolate(v.Requires.Target, bound)
		}
		vLocked := v.Requires != nil && v.Gate == "human_go"
		plan.Nodes = append(plan.Nodes, ResolvedNode{
			Name:      vName,
			RelPath:   vName,
			Kind:      nodeKind(v.Kind),
			Requires:  vReq,
			Gate:      v.Gate,
			Locked:    vLocked,
			Pipeline:  v.Pipeline,
			Skeleton:  v.Skeleton,
			FirstLeaf: interpolate(v.FirstLeaf, bound),
		})
	}
	return plan, nil
}

func nodeKind(k string) string {
	if k == "dir" {
		return "dir"
	}
	return "vault"
}

func validateRelPath(rel string, line, col int) error {
	cleaned := filepath.Clean(rel)
	if strings.TrimSpace(rel) == "" || cleaned == "." || filepath.IsAbs(rel) {
		return &CompileError{
			Reason:  ErrInvalidTemplateArg,
			Message: fmt.Sprintf("invalid relative path %q", rel),
			Line:    line,
			Column:  col,
		}
	}
	for _, seg := range strings.Split(filepath.ToSlash(cleaned), "/") {
		if seg == ".." {
			return &CompileError{
				Reason:  ErrInvalidTemplateArg,
				Message: fmt.Sprintf("path traversal not allowed in %q", rel),
				Line:    line,
				Column:  col,
			}
		}
	}
	return nil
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
