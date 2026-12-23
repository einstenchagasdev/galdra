package guard

import (
	"os"
	"path/filepath"
	"testing"
)

func TestAnalyzeGoModularityOnGaldraRepo(t *testing.T) {
	rep, err := AnalyzeGoModularity(filepath.Join("..", ".."))
	if err != nil {
		t.Fatalf("AnalyzeGoModularity error = %v", err)
	}
	if rep.HasCycle {
		t.Fatalf("unexpected package dependency cycle in galdra internal/: %v", rep.CyclePackages)
	}
	if rep.PackageCount < 8 {
		t.Fatalf("expected >= 8 internal packages, got %d", rep.PackageCount)
	}
	minPC := 1.0 / float64(rep.PackageCount)
	if rep.PropagationCost < minPC-1e-9 || rep.PropagationCost > MaxPropagationCost {
		t.Fatalf("PropagationCost = %.4f out of expected bounds [%.4f, %.2f]", rep.PropagationCost, minPC, MaxPropagationCost)
	}
	foundGitx := false
	foundGuard := false
	for _, pm := range rep.Packages {
		if pm.Name == "gitx" {
			foundGitx = true
			if pm.EfferentCe > 1 || pm.AfferentCa < 2 {
				t.Fatalf("expected gitx to be a stable leaf (Ce<=1, Ca>=2), got %+v", pm)
			}
		}
		if pm.Name == "guard" {
			foundGuard = true
		}
		if pm.Name == "dag" {
			t.Fatalf("legacy ambiguous internal/dag package must no longer exist")
		}
	}
	if !foundGitx || !foundGuard {
		t.Fatalf("missing Parnas-split packages gitx=%v guard=%v", foundGitx, foundGuard)
	}
}

func TestAnalyzeGoModularityDetectsCycle(t *testing.T) {
	dir := t.TempDir()
	write := func(rel, body string) {
		t.Helper()
		full := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("go.mod", "module example.com/cyc\n\ngo 1.27\n")
	write("internal/alpha/a.go", "package alpha\nimport _ \"example.com/cyc/internal/beta\"\n")
	write("internal/beta/b.go", "package beta\nimport _ \"example.com/cyc/internal/alpha\"\n")

	rep, err := AnalyzeGoModularity(dir)
	if err != nil {
		t.Fatalf("AnalyzeGoModularity(cycle) error = %v", err)
	}
	if !rep.HasCycle || len(rep.CyclePackages) != 2 {
		t.Fatalf("expected cycle across [alpha beta], got HasCycle=%v pkgs=%v", rep.HasCycle, rep.CyclePackages)
	}
	if rep.PropagationCost < 0.99 {
		t.Fatalf("expected PropagationCost=1.0 for 2-node cycle, got %.4f", rep.PropagationCost)
	}
}
