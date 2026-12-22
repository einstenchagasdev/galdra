package interpreter

import (
	"fmt"
	"strings"
)

// Typecheck performs pure in-memory static verification (0 disk I/O) on a File AST.
func Typecheck(f *File) error {
	seenScripts := make(map[string]bool, len(f.Scripts))
	for _, sc := range f.Scripts {
		if seenScripts[sc.Name] {
			return &CompileError{
				Reason:  ErrInvalidTemplateArg,
				Message: fmt.Sprintf("duplicate script %q", sc.Name),
				Line:    sc.Line,
				Column:  sc.Column,
			}
		}
		seenScripts[sc.Name] = true
		if err := checkScript(sc); err != nil {
			return err
		}
	}
	if err := checkScope(f.Containers, f.Vaults, nil); err != nil {
		return err
	}
	return nil
}

func checkScript(sc ScriptDecl) error {
	params := make(map[string]bool, len(sc.Params))
	for _, p := range sc.Params {
		if p.Type != "string" {
			return &CompileError{
				Reason:  ErrInvalidTemplateArg,
				Message: fmt.Sprintf("unsupported parameter type %q for %q (only string is supported in v0.1)", p.Type, p.Name),
				Line:    p.Line,
				Column:  p.Column,
			}
		}
		if params[p.Name] {
			return &CompileError{
				Reason:  ErrInvalidTemplateArg,
				Message: fmt.Sprintf("duplicate script parameter %q", p.Name),
				Line:    p.Line,
				Column:  p.Column,
			}
		}
		params[p.Name] = true
	}
	return checkScope(sc.Containers, sc.Vaults, params)
}

func checkScope(containers []ContainerDecl, vaults []VaultDecl, params map[string]bool) error {
	scopeSymbols := make(map[string]bool, len(containers)+len(vaults))
	definedContainers := make(map[string]ContainerDecl, len(containers))
	for _, c := range containers {
		if definedContainers[c.Name].Name != "" || scopeSymbols[c.Name] {
			return &CompileError{
				Reason:  ErrInvalidTemplateArg,
				Message: fmt.Sprintf("duplicate container %q", c.Name),
				Line:    c.Line,
				Column:  c.Column,
			}
		}
		definedContainers[c.Name] = c
		scopeSymbols[c.Name] = true
		for _, v := range c.Vaults {
			scopeSymbols[v.Name] = true
		}
	}
	for _, v := range vaults {
		scopeSymbols[v.Name] = true
	}

	for _, c := range containers {
		if err := checkInterpolation(c.Name, params, c.Line, c.Column); err != nil {
			return err
		}
		if c.Requires != nil {
			if err := checkInterpolation(c.Requires.Target, params, c.Requires.Line, c.Requires.Column); err != nil {
				return err
			}
			// Cross-graph inf-graph-* / inf-graphs-* references are valid external predecessors.
			if !scopeSymbols[c.Requires.Target] && !strings.HasPrefix(c.Requires.Target, "inf-graph-") && !strings.HasPrefix(c.Requires.Target, "inf-graphs-") {
				return &CompileError{
					Reason:  ErrUndefinedSymbol,
					Message: fmt.Sprintf("undefined container dependency %q", c.Requires.Target),
					Line:    c.Requires.Line,
					Column:  c.Requires.Column,
				}
			}
		}
		if err := checkVaults(c.Vaults, params); err != nil {
			return err
		}
	}

	// 3-color DFS cycle detection across pure_container requires edges.
	const (
		unvisited = 0
		visiting  = 1
		visited   = 2
	)
	cState := make(map[string]int, len(containers))
	var dfsContainer func(name string) error
	dfsContainer = func(name string) error {
		cState[name] = visiting
		c, ok := definedContainers[name]
		if ok && c.Requires != nil {
			next := c.Requires.Target
			if cState[next] == visiting {
				return &CompileError{
					Reason:  ErrCycleDetected,
					Message: fmt.Sprintf("container dependency cycle detected involving %q -> %q", name, next),
					Line:    c.Requires.Line,
					Column:  c.Requires.Column,
				}
			}
			if cState[next] == unvisited {
				if err := dfsContainer(next); err != nil {
					return err
				}
			}
		}
		cState[name] = visited
		return nil
	}
	for _, c := range containers {
		if cState[c.Name] == unvisited {
			if err := dfsContainer(c.Name); err != nil {
				return err
			}
		}
	}

	return checkVaults(vaults, params)
}

func checkVaults(vaults []VaultDecl, params map[string]bool) error {
	defined := make(map[string]VaultDecl, len(vaults))
	for _, v := range vaults {
		if _, dup := defined[v.Name]; dup {
			return &CompileError{
				Reason:  ErrInvalidTemplateArg,
				Message: fmt.Sprintf("duplicate node %q", v.Name),
				Line:    v.Line,
				Column:  v.Column,
			}
		}
		if err := checkInterpolation(v.Name, params, v.Line, v.Column); err != nil {
			return err
		}
		if err := checkInterpolation(v.FirstLeaf, params, v.Line, v.Column); err != nil {
			return err
		}
		defined[v.Name] = v
		if err := checkPipelineAcyclic(v.Pipeline, v.Line, v.Column); err != nil {
			return err
		}
	}

	// Verify all requires targets exist in scope.
	for _, v := range vaults {
		if v.Requires != nil {
			if err := checkInterpolation(v.Requires.Target, params, v.Requires.Line, v.Requires.Column); err != nil {
				return err
			}
			if _, ok := defined[v.Requires.Target]; !ok && !strings.HasPrefix(v.Requires.Target, "inf-graph-") && !strings.HasPrefix(v.Requires.Target, "inf-graphs-") {
				return &CompileError{
					Reason:  ErrUndefinedSymbol,
					Message: fmt.Sprintf("undefined vault dependency %q", v.Requires.Target),
					Line:    v.Requires.Line,
					Column:  v.Requires.Column,
				}
			}
		}
	}

	// 3-color DFS cycle detection across vault requires edges.
	const (
		unvisited = 0
		visiting  = 1
		visited   = 2
	)
	state := make(map[string]int, len(vaults))
	var dfs func(name string, reqLine, reqCol int) error
	dfs = func(name string, reqLine, reqCol int) error {
		state[name] = visiting
		v, ok := defined[name]
		if ok && v.Requires != nil {
			next := v.Requires.Target
			if state[next] == visiting {
				return &CompileError{
					Reason:  ErrCycleDetected,
					Message: fmt.Sprintf("dependency cycle detected involving %q -> %q", name, next),
					Line:    v.Requires.Line,
					Column:  v.Requires.Column,
				}
			}
			if state[next] == unvisited {
				if err := dfs(next, v.Requires.Line, v.Requires.Column); err != nil {
					return err
				}
			}
		}
		state[name] = visited
		return nil
	}

	for _, v := range vaults {
		if state[v.Name] == unvisited {
			if err := dfs(v.Name, v.Line, v.Column); err != nil {
				return err
			}
		}
	}
	return nil
}

func checkPipelineAcyclic(stages []string, line, col int) error {
	seen := make(map[string]bool, len(stages))
	for _, s := range stages {
		if seen[s] {
			return &CompileError{
				Reason:  ErrCycleDetected,
				Message: fmt.Sprintf("pipeline cycle detected at stage %q", s),
				Line:    line,
				Column:  col,
			}
		}
		seen[s] = true
	}
	return nil
}

func checkInterpolation(s string, params map[string]bool, line, col int) error {
	for i := 0; i < len(s); i++ {
		if s[i] == '$' && i+1 < len(s) && s[i+1] == '{' {
			end := strings.IndexByte(s[i+2:], '}')
			if end == -1 {
				return &CompileError{
					Reason:  ErrSyntaxInvalid,
					Message: fmt.Sprintf("unterminated interpolation in %q", s),
					Line:    line,
					Column:  col,
				}
			}
			paramName := s[i+2 : i+2+end]
			if params == nil || !params[paramName] {
				return &CompileError{
					Reason:  ErrUndefinedSymbol,
					Message: fmt.Sprintf("undefined template parameter %q in interpolation", paramName),
					Line:    line,
					Column:  col,
				}
			}
			i += 2 + end
		}
	}
	return nil
}
