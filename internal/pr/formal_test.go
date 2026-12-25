package pr

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestExtractFormalSummaryAndFormat(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()

	contractRel := "stg-prx-graphs/v1/1.2/1.2.0.26-stg.md"
	contractPath := filepath.Join(dir, filepath.FromSlash(contractRel))
	if err := os.MkdirAll(filepath.Dir(contractPath), 0o755); err != nil {
		t.Fatal(err)
	}
	contractBody := `# Step 1.2.0.26 — Formal Fixture

## 1. Objective

Non-formal narrative mentioning O(1) should be ignored outside formal sections.

## 2. Formal Complexity & Invariant Gates

- T_short = Theta(N) with N <= 500 and W(Delta) <= 16
- T_short = Theta(N) with N <= 500 and W(Delta) <= 16
- FPR = 0% and FNR <= 0.01 across confusion matrix
- Very long formal equation with >= 1 bound ` + strings.Repeat("x", 160) + `
`
	if err := os.WriteFile(contractPath, []byte(contractBody), 0o644); err != nil {
		t.Fatal(err)
	}

	proofsDir := filepath.Join(dir, "proofs")
	if err := os.MkdirAll(proofsDir, 0o755); err != nil {
		t.Fatal(err)
	}
	leanA := "theorem z_last : True := trivial\ntheorem no_premature_alakazam : True := trivial\n"
	leanB := "theorem a_first : True := trivial\n"
	if err := os.WriteFile(filepath.Join(proofsDir, "PipelineFlowFSM.lean"), []byte(leanA), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(proofsDir, "AInvariant.lean"), []byte(leanB), 0o644); err != nil {
		t.Fatal(err)
	}

	got := ExtractFormalSummary(dir, contractRel)
	if got.SourceContract != contractRel {
		t.Fatalf("SourceContract = %q, want %q", got.SourceContract, contractRel)
	}
	if len(got.Equations) != 3 {
		t.Fatalf("expected 3 unique equations (ignoring non-formal section & dup), got %d: %#v", len(got.Equations), got.Equations)
	}
	for _, eq := range got.Equations {
		if utf8.RuneCountInString(eq) > 140 {
			t.Fatalf("equation exceeded 140 chars: %q", eq)
		}
	}

	wantTheorems := []string{
		"AInvariant.lean:a_first",
		"PipelineFlowFSM.lean:no_premature_alakazam",
		"PipelineFlowFSM.lean:z_last",
	}
	if strings.Join(got.LeanTheorems, ",") != strings.Join(wantTheorems, ",") {
		t.Fatalf("LeanTheorems = %#v, want %#v", got.LeanTheorems, wantTheorems)
	}

	md := FormatFormalBlock(got, true)
	if !strings.Contains(md, "#### Layer [FORMAL]") || !strings.Contains(md, "`PipelineFlowFSM.lean` (2):") || !strings.Contains(md, "`no_premature_alakazam`") {
		t.Fatalf("unexpected markdown formal block:\n%s", md)
	}
	plain := FormatFormalBlock(got, false)
	if !strings.Contains(plain, "[formal]") || !strings.Contains(plain, "[formal | lean]") {
		t.Fatalf("unexpected plain formal block:\n%s", plain)
	}
}

func TestExtractFormalSummaryEmptyRepo(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	got := ExtractFormalSummary(dir, "")
	if len(got.Equations) != 0 || len(got.LeanTheorems) != 0 {
		t.Fatalf("expected empty FormalSummary on empty repo, got %+v", got)
	}
	if FormatFormalBlock(got, true) != "" || FormatFormalBlock(got, false) != "" {
		t.Fatal("expected empty FormatFormalBlock when both slices are empty")
	}
}
