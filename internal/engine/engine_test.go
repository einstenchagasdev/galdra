package engine

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/brontesiastudio/galdra/internal/interpreter"
)

func TestInitConvergentSetDifference(t *testing.T) {
	dir := t.TempDir()

	engPlan := &interpreter.ResolvedPlan{
		ScriptName: "eng",
		Nodes: []interpreter.ResolvedNode{
			{Name: "engagement", RelPath: "engagement", Kind: "pure_container"},
			{Name: "inf", RelPath: filepath.Join("engagement", "inf"), Kind: "vault"},
			{Name: "stg-prx", RelPath: filepath.Join("engagement", "stg-prx"), Kind: "vault"},
			{Name: "codebase", RelPath: filepath.Join("engagement", "codebase"), Kind: "vault"},
		},
	}

	res, err := Init(dir, engPlan)
	if err != nil {
		t.Fatalf("Init(eng) failed: %v", err)
	}
	if !res.OK || len(res.Created) != 4 {
		t.Fatalf("unexpected InitResult: %+v", res)
	}

	// Re-running eng must fail closed with ErrPhaseAlreadyExists.
	if _, err := Init(dir, engPlan); !errors.Is(err, ErrPhaseAlreadyExists) {
		t.Fatalf("expected ErrPhaseAlreadyExists, got %v", err)
	}

	// Leave a marker file inside engagement/codebase to verify preservation.
	marker := filepath.Join(dir, "engagement", "codebase", "README.md")
	if err := os.WriteFile(marker, []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}

	fullPlan := &interpreter.ResolvedPlan{
		ScriptName: "full",
		Nodes: append([]interpreter.ResolvedNode{
			{Name: "recognition", RelPath: "recognition", Kind: "pure_container"},
			{Name: "inf", RelPath: filepath.Join("recognition", "inf"), Kind: "vault"},
			{Name: "stg-prx", RelPath: filepath.Join("recognition", "stg-prx"), Kind: "vault"},
		}, engPlan.Nodes...),
	}

	res2, err := Init(dir, fullPlan)
	if err != nil {
		t.Fatalf("Init(full) failed: %v", err)
	}
	if len(res2.Created) != 3 {
		t.Fatalf("expected 3 created nodes, got %v", res2.Created)
	}

	if _, err := os.Stat(marker); err != nil {
		t.Fatalf("existing file was not preserved: %v", err)
	}
}
