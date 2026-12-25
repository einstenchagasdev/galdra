package guard

import (
	"bufio"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

const (
	MaxPropagationCost      = 0.70
	MaxInternalFlatPackages = 12 // ADR 0003 categorical grouping ceiling
)

// PackageMetric captures Robert C. Martin coupling & instability (I = Ce/(Ca+Ce)).
type PackageMetric struct {
	Name        string  `json:"name"`
	AfferentCa  int     `json:"afferent_ca"`
	EfferentCe  int     `json:"efferent_ce"`
	Instability float64 `json:"instability"`
}

// ModularityReport captures DSM Propagation Cost (Steward; Baldwin-Clark; MacCormack) & cycles.
type ModularityReport struct {
	ModulePath      string          `json:"module_path"`
	PackageCount    int             `json:"package_count"`
	PropagationCost float64         `json:"propagation_cost"`
	HasCycle        bool            `json:"has_cycle"`
	CyclePackages   []string        `json:"cycle_packages,omitempty"`
	Packages        []PackageMetric `json:"packages,omitempty"`
}

// AnalyzeGoModularity builds the internal/ package DSM via go/parser and Warshall closure.
func AnalyzeGoModularity(repoDir string) (*ModularityReport, error) {
	modPath := readGoModulePath(filepath.Join(repoDir, "go.mod"))
	internalDir := filepath.Join(repoDir, "internal")
	if info, err := os.Stat(internalDir); err != nil || !info.IsDir() || modPath == "" {
		return &ModularityReport{ModulePath: modPath}, nil
	}
	prefix := modPath + "/internal/"
	pkgImports := map[string]map[string]bool{}
	fset := token.NewFileSet()
	err := filepath.WalkDir(internalDir, func(path string, d fs.DirEntry, wErr error) error {
		if wErr != nil || d.IsDir() || !strings.HasSuffix(d.Name(), ".go") || strings.HasSuffix(d.Name(), "_test.go") {
			return nil
		}
		relDir, rErr := filepath.Rel(internalDir, filepath.Dir(path))
		if rErr != nil || relDir == "." || relDir == "" {
			return nil
		}
		pkg := filepath.ToSlash(relDir)
		if pkgImports[pkg] == nil {
			pkgImports[pkg] = map[string]bool{}
		}
		if f, pErr := parser.ParseFile(fset, path, nil, parser.ImportsOnly); pErr == nil {
			for _, imp := range f.Imports {
				if p := strings.Trim(imp.Path.Value, `"`); strings.HasPrefix(p, prefix) {
					pkgImports[pkg][strings.TrimPrefix(p, prefix)] = true
				}
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(pkgImports))
	for k := range pkgImports {
		names = append(names, k)
	}
	sort.Strings(names)
	n := len(names)
	if n == 0 {
		return &ModularityReport{ModulePath: modPath}, nil
	}
	idx := make(map[string]int, n)
	adj, reach := make([][]bool, n), make([][]bool, n)
	for i, name := range names {
		idx[name], adj[i], reach[i] = i, make([]bool, n), make([]bool, n)
	}
	for i, name := range names {
		for dep := range pkgImports[name] {
			if j, ok := idx[dep]; ok {
				adj[i][j], reach[i][j] = true, true
			}
		}
	}
	for k := 0; k < n; k++ {
		for i := 0; i < n; i++ {
			if !reach[i][k] {
				continue
			}
			for j := 0; j < n; j++ {
				if reach[k][j] {
					reach[i][j] = true
				}
			}
		}
	}
	rep := &ModularityReport{ModulePath: modPath, PackageCount: n, Packages: make([]PackageMetric, n)}
	ones := 0
	for i := 0; i < n; i++ {
		if reach[i][i] {
			rep.HasCycle = true
			rep.CyclePackages = append(rep.CyclePackages, names[i])
		}
		ca, ce := 0, 0
		for j := 0; j < n; j++ {
			if adj[i][j] && i != j {
				ce++
			}
			if adj[j][i] && i != j {
				ca++
			}
			if i == j || reach[i][j] {
				ones++
			}
		}
		inst := 0.0
		if ca+ce > 0 {
			inst = float64(ce) / float64(ca+ce)
		}
		rep.Packages[i] = PackageMetric{Name: names[i], AfferentCa: ca, EfferentCe: ce, Instability: inst}
	}
	rep.PropagationCost = float64(ones) / float64(n*n)
	return rep, nil
}

func readGoModulePath(goModPath string) string {
	f, err := os.Open(goModPath)
	if err != nil {
		return ""
	}
	defer f.Close()
	for sc := bufio.NewScanner(f); sc.Scan(); {
		if line := strings.TrimSpace(sc.Text()); strings.HasPrefix(line, "module ") {
			return strings.TrimSpace(strings.TrimPrefix(line, "module "))
		}
	}
	return ""
}
