package pr

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"
)

func runShortGit(t *testing.T, dir string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_NAME=galdra-test",
		"GIT_AUTHOR_EMAIL=galdra-test@example.invalid",
		"GIT_COMMITTER_NAME=galdra-test",
		"GIT_COMMITTER_EMAIL=galdra-test@example.invalid",
	)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v failed: %v\n%s", args, err, string(out))
	}
}

func writeShortFile(t *testing.T, dir, rel, content string) {
	t.Helper()
	p := filepath.Join(dir, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestBuildShortAndRenderInvariants(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	runShortGit(t, dir, "init", "-b", "main")
	runShortGit(t, dir, "config", "commit.gpgsign", "false")
	writeShortFile(t, dir, "README.md", "# Demo\n")
	runShortGit(t, dir, "add", ".")
	runShortGit(t, dir, "commit", "-m", "chore: initial baseline\n\nSigned-off-by: galdra-test <galdra-test@example.invalid>")

	runShortGit(t, dir, "checkout", "-b", "release/1.2")
	writeShortFile(t, dir, "stg-prx-graphs/v1/1.2/1.2.0.26-stg.md", `# Step 1.2.0.26 — Native PR Short

## 1. Objective

Deliver sub-5-second native PR short summaries with formal equations and unabbreviated trees.

## 2. Formal Complexity & Gate Invariants

- T_short = Theta(N) <= 5000ms and W(Delta) <= 16
- FPR = 0% across unabbreviated tree checks
`)
	writeShortFile(t, dir, "proofs/PipelineFlowFSM.lean", "theorem no_premature_alakazam : True := trivial\n")
	runShortGit(t, dir, "add", ".")
	runShortGit(t, dir, "commit", "-m", "feat(pr): add formal extractor and very long commit subject that must be truncated cleanly (1.2.0.26)\n\nSigned-off-by: galdra-test <galdra-test@example.invalid>")

	runShortGit(t, dir, "checkout", "-b", "sub/release-1.2/c/1.2.0.26-fix")
	writeShortFile(t, dir, "internal/sample.go", "package sample\nfunc Hello() int { return 1 }\n")
	runShortGit(t, dir, "add", ".")
	runShortGit(t, dir, "commit", "-m", "fix(pr): tighten compact width guard (.c) (1.2.0.26)\n\nSigned-off-by: galdra-test <galdra-test@example.invalid>")

	runShortGit(t, dir, "checkout", "release/1.2")
	runShortGit(t, dir, "merge", "--no-ff", "sub/release-1.2/c/1.2.0.26-fix", "-m", "Merge sub/release-1.2/c/1.2.0.26-fix into release/1.2")

	rep, err := BuildShort(context.Background(), ShortOptions{
		RepoDir:  dir,
		Base:     "main",
		Head:     "HEAD",
		Color:    "never",
		Offline:  true,
		PRNumber: 42,
	})
	if err != nil {
		t.Fatalf("BuildShort failed: %v", err)
	}
	if rep.ElapsedMS >= 5000 {
		t.Fatalf("ElapsedMS = %d, want < 5000", rep.ElapsedMS)
	}
	if rep.ProblemSummary == "" {
		t.Fatal("ProblemSummary must never be empty")
	}
	if len(rep.Formal.Equations) == 0 || len(rep.Formal.LeanTheorems) == 0 {
		t.Fatalf("expected non-empty Formal equations and Lean theorems, got %+v", rep.Formal)
	}
	if len(rep.DAGLines) == 0 {
		t.Fatal("expected non-empty DAGLines")
	}
	for i, line := range rep.DAGLines {
		if w := utf8.RuneCountInString(line); w > maxDAGCols {
			t.Fatalf("DAGLines[%d] width=%d exceeds %d: %q", i, w, maxDAGCols, line)
		}
	}

	expectedFiles := []ChangedFile{
		{Path: "internal/sample.go", Status: "A"},
		{Path: "proofs/PipelineFlowFSM.lean", Status: "A"},
		{Path: "stg-prx-graphs/v1/1.2/1.2.0.26-stg.md", Status: "A"},
	}
	if err := ValidateUnabbreviatedTree(rep.CompactTree, expectedFiles); err != nil {
		t.Fatalf("CompactTree failed ValidateUnabbreviatedTree: %v\n%s", err, rep.CompactTree)
	}

	out := RenderShort(rep, false)
	if strings.Contains(out, "| ---") || strings.Contains(out, "<table") {
		t.Fatalf("RenderShort leaked Markdown/HTML table:\n%s", out)
	}
	idxProblem := strings.Index(out, "Problem Solved")
	idxFormal := strings.Index(out, "Layer [FORMAL]")
	idxDAG := strings.Index(out, "Commit DAG")
	idxTree := strings.Index(out, "Unabbreviated Blast-Radius Tree")
	if !(idxProblem >= 0 && idxFormal > idxProblem && idxDAG > idxFormal && idxTree > idxDAG) {
		t.Fatalf("unexpected section order (problem=%d, formal=%d, dag=%d, tree=%d):\n%s", idxProblem, idxFormal, idxDAG, idxTree, out)
	}
}
