package pr

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/brontesiastudio/galdra/internal/diag"
)

func runFixtureGit(t *testing.T, dir string, args ...string) string {
	t.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Env = append(os.Environ(),
		"GIT_CONFIG_GLOBAL=/dev/null",
		"GIT_CONFIG_NOSYSTEM=1",
		"LC_ALL=C",
	)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v failed: %v\n%s", args, err, string(out))
	}
	return string(out)
}

func writeFixtureFile(t *testing.T, root, rel, content string) {
	t.Helper()
	full := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", full, err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", full, err)
	}
}

func createFixtureRepo(t *testing.T) string {
	t.Helper()
	repo := t.TempDir()
	writeFixtureFile(t, repo, "README.md", "# Fixture Repo\n\nInitial content.\n")
	runFixtureGit(t, repo, "init", "-q", "-b", "main")
	runFixtureGit(t, repo, "config", "user.name", "Galdra Tester")
	runFixtureGit(t, repo, "config", "user.email", "tester@galdra.invalid")
	runFixtureGit(t, repo, "config", "commit.gpgsign", "false")
	runFixtureGit(t, repo, "config", "gpg.format", "ssh")
	runFixtureGit(t, repo, "add", "-A")
	runFixtureGit(t, repo, "commit", "-q", "-m", "chore: genesis\n\nSigned-off-by: Galdra Tester <tester@galdra.invalid>")
	return repo
}

func TestPreviewStagedPositiveAndNegative(t *testing.T) {
	t.Parallel()

	t.Run("clean_staged_with_sensitive_surfaces", func(t *testing.T) {
		t.Parallel()
		repo := createFixtureRepo(t)
		writeFixtureFile(t, repo, ".github/workflows/ci.yml", "name: CI\n")
		writeFixtureFile(t, repo, "docs/spec-graph/example.md", "# Example Spec\n")
		writeFixtureFile(t, repo, "internal/diag/extra.go", "package diag\n")
		runFixtureGit(t, repo, "add", "-A")

		rep, err := Preview(context.Background(), PreviewOptions{
			RepoDir: repo,
			Staged:  true,
			Format:  "terminal",
		})
		if err != nil {
			t.Fatalf("Preview(--staged) failed: %v", err)
		}
		if !rep.OK || !rep.DiffCheckOK || rep.Mode != "staged" {
			t.Fatalf("unexpected staged report: %+v", rep)
		}
		if rep.Signing == nil || rep.Signing.UserName != "Galdra Tester" || rep.Signing.GPGFormat != "ssh" || rep.Signing.SigningKeyConfigured {
			t.Fatalf("unexpected signing readiness: %+v", rep.Signing)
		}
		if rep.SurfaceDelta.TotalChanged != 3 || len(rep.SurfaceDelta.SensitiveFiles) != 3 {
			t.Fatalf("expected 3 sensitive files, got %+v", rep.SurfaceDelta)
		}
		out, err := Render(rep)
		if err != nil {
			t.Fatalf("Render failed: %v", err)
		}
		if !strings.Contains(out, "diff --check: PASS") || !strings.Contains(out, ".github/") {
			t.Fatalf("unexpected terminal output:\n%s", out)
		}
	})

	t.Run("staged_diff_check_trailing_whitespace_failure", func(t *testing.T) {
		t.Parallel()
		repo := createFixtureRepo(t)
		writeFixtureFile(t, repo, "README.md", "# Fixture Repo\n\nLine with trailing spaces   \n")
		runFixtureGit(t, repo, "add", "README.md")

		rep, err := Preview(context.Background(), PreviewOptions{
			RepoDir: repo,
			Staged:  true,
		})
		if err != nil {
			t.Fatalf("Preview(--staged) failed: %v", err)
		}
		if rep.OK || rep.DiffCheckOK || len(rep.DiffCheckIssues) == 0 {
			t.Fatalf("expected diff --check failure on trailing whitespace, got %+v", rep)
		}
	})
}

func TestPreviewRangeDCOAndGitHubSummary(t *testing.T) {
	t.Parallel()
	repo := createFixtureRepo(t)

	// Commit 2: has DCO trailer, touches sensitive scripts/
	writeFixtureFile(t, repo, "scripts/helper.sh", "#!/usr/bin/env bash\necho ok\n")
	runFixtureGit(t, repo, "add", "scripts/helper.sh")
	runFixtureGit(t, repo, "commit", "-q", "-m", "feat: add helper\n\nSigned-off-by: Galdra Tester <tester@galdra.invalid>")

	// Commit 3: missing DCO trailer
	writeFixtureFile(t, repo, "cmd/galdra/note.txt", "note\n")
	runFixtureGit(t, repo, "add", "cmd/galdra/note.txt")
	runFixtureGit(t, repo, "commit", "-q", "-m", "chore: commit without dco")

	rep, err := Preview(context.Background(), PreviewOptions{
		RepoDir: repo,
		Base:    "HEAD~2",
		Head:    "HEAD",
		Format:  "github-summary",
	})
	if err != nil {
		t.Fatalf("Preview(range) failed: %v", err)
	}
	if !rep.DiffCheckOK || rep.Mode != "range" {
		t.Fatalf("unexpected range report: %+v", rep)
	}
	if len(rep.Commits) != 2 {
		t.Fatalf("expected 2 audited commits, got %d", len(rep.Commits))
	}
	if len(rep.MissingDCO) != 1 {
		t.Fatalf("expected 1 commit missing DCO, got %v", rep.MissingDCO)
	}
	if len(rep.UnsignedCommits) != 2 {
		t.Fatalf("expected 2 unsigned commits (gpgsign=false), got %v", rep.UnsignedCommits)
	}
	if len(rep.SurfaceDelta.SensitiveFiles) != 2 {
		t.Fatalf("expected 2 sensitive files (scripts/, cmd/), got %+v", rep.SurfaceDelta)
	}
	if !strings.Contains(rep.MermaidDAG, "flowchart TD") {
		t.Fatalf("expected MermaidDAG flowchart, got %q", rep.MermaidDAG)
	}

	md, err := Render(rep)
	if err != nil {
		t.Fatalf("Render(github-summary) failed: %v", err)
	}
	if !strings.Contains(md, "### Galdra PR Preview") || !strings.Contains(md, "```mermaid") {
		t.Fatalf("unexpected github-summary markdown:\n%s", md)
	}
}

func TestValidateFormatRejectsUnknown(t *testing.T) {
	t.Parallel()
	if _, err := ValidateFormat("bogus"); diag.ExitCodeOf(err) != diag.ExitContract {
		t.Fatalf("expected ExitContract for bogus format, got %v", err)
	}
}

func TestComputeBlastRadiusBudgetAndRender(t *testing.T) {
	b := BlastRadiusBudget{
		SemanticCodeFiles: 2,
		MaxSemanticFiles:  10,
		SemanticCodeLOC:   120,
		MaxSemanticLOC:    400,
		MechanicalFiles:   4,
		DocsFiles:         2,
		FormalProofFiles:  1,
		TestFiles:         2,
		Exceptions:        []string{"google_lsc_mechanical_refactor", "lean4_machine_checked_proof"},
		OK:                true,
	}

	rep := &PreviewReport{
		OK:          true,
		Mode:        "staged",
		Format:      "terminal",
		DiffCheckOK: true,
		BlastRadius: b,
	}
	term, err := Render(rep)
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}
	want := "empirical pr bounds: semantic_files=2/10 semantic_loc=120/400 mechanical=4 docs=2 proofs=1 tests=2 exceptions=google_lsc_mechanical_refactor,lean4_machine_checked_proof [PASS]"
	if !strings.Contains(term, want) {
		t.Fatalf("missing empirical bounds line in terminal render:\n%s", term)
	}

	repGH := *rep
	repGH.Format = "github-summary"
	ghOut, err := Render(&repGH)
	if err != nil {
		t.Fatalf("Render(github-summary) failed: %v", err)
	}
	if !strings.Contains(ghOut, "- **Empirical PR Bounds:** `semantic_files=2/10 semantic_loc=120/400") {
		t.Fatalf("missing empirical bounds line in github-summary render:\n%s", ghOut)
	}
}

func TestPreviewReleaseBranchPerCommitBoundsParity(t *testing.T) {
	t.Parallel()
	repo := createFixtureRepo(t)
	writeLarge := func(name string, n int) {
		var b strings.Builder
		b.WriteString("package p\nfunc F" + name + "() int {\n\tx := 0\n")
		for i := 0; i < n; i++ {
			b.WriteString("\tx++\n")
		}
		b.WriteString("\treturn x\n}\n")
		writeFixtureFile(t, repo, "pkg/"+name+".go", b.String())
	}
	runFixtureGit(t, repo, "checkout", "-q", "-b", "feat/overflow")
	writeLarge("a", 250)
	runFixtureGit(t, repo, "add", "pkg/a.go")
	runFixtureGit(t, repo, "commit", "-q", "-m", "feat: a\n\nSigned-off-by: T <t@example.invalid>")
	writeLarge("b", 250)
	runFixtureGit(t, repo, "add", "pkg/b.go")
	runFixtureGit(t, repo, "commit", "-q", "-m", "feat: b\n\nSigned-off-by: T <t@example.invalid>")

	repFeat, err := Preview(context.Background(), PreviewOptions{RepoDir: repo, Base: "main", Head: "HEAD", Format: "terminal"})
	if err != nil {
		t.Fatalf("Preview(feat) err: %v", err)
	}
	if repFeat.OK || repFeat.BlastRadius.OK {
		t.Fatalf("expected feat/overflow 500 SLOC cumulative range to fail Preview, got OK=true")
	}

	runFixtureGit(t, repo, "checkout", "-q", "-b", "release/1.2", "feat/overflow")
	repRel, err := Preview(context.Background(), PreviewOptions{RepoDir: repo, Base: "main", Head: "HEAD", Format: "terminal"})
	if err != nil {
		t.Fatalf("Preview(release) err: %v", err)
	}
	if !repRel.OK || !repRel.BlastRadius.OK {
		t.Fatalf("expected release/1.2 with bounded 250-SLOC commits to pass Preview, got %+v", repRel.BlastRadius)
	}
}

func TestPreviewSemVerContractOrderAndMergeDCO(t *testing.T) {
	t.Parallel()
	repo := createFixtureRepo(t)
	runFixtureGit(t, repo, "checkout", "-q", "-b", "release/1.2")

	stg9 := "# Step 1.2.0.9\n\n## 1. Objective\n\nOlder nine contract objective.\n"
	stg14 := "# Step 1.2.0.14\n\n## 1. Objective\n\nNewer fourteen contract objective.\n"
	writeFixtureFile(t, repo, "stg-prx-graphs/v1/1.2/1.2.0.9-stg.md", stg9)
	runFixtureGit(t, repo, "add", "stg-prx-graphs/v1/1.2/1.2.0.9-stg.md")
	runFixtureGit(t, repo, "commit", "-q", "-m", "feat: step 9\n\nSigned-off-by: T <t@example.invalid>")

	runFixtureGit(t, repo, "checkout", "-q", "-b", "sub/release-1.2/c/1.2.0.14-fix")
	writeFixtureFile(t, repo, "stg-prx-graphs/v1/1.2/1.2.0.14-stg.md", stg14)
	runFixtureGit(t, repo, "add", "stg-prx-graphs/v1/1.2/1.2.0.14-stg.md")
	runFixtureGit(t, repo, "commit", "-q", "-m", "fix: step 14\n\nSigned-off-by: T <t@example.invalid>")

	runFixtureGit(t, repo, "checkout", "-q", "release/1.2")
	runFixtureGit(t, repo, "merge", "-q", "--no-ff", "sub/release-1.2/c/1.2.0.14-fix", "-m", "Merge grandchild sub/release-1.2/c/1.2.0.14-fix into release/1.2")

	rep, err := Preview(context.Background(), PreviewOptions{RepoDir: repo, Base: "main", Head: "HEAD", Format: "terminal"})
	if err != nil {
		t.Fatalf("Preview failed: %v", err)
	}
	if rep.ContractRef != "stg-prx-graphs/v1/1.2/1.2.0.14-stg.md" {
		t.Fatalf("expected highest SemVer contract 1.2.0.14-stg.md over lexicographical 1.2.0.9-stg.md, got %q", rep.ContractRef)
	}
	if rep.ProblemSummary != "Newer fourteen contract objective." {
		t.Fatalf("unexpected ProblemSummary: %q", rep.ProblemSummary)
	}
	if len(rep.MissingDCO) != 0 {
		t.Fatalf("expected merge commit not to trigger false MissingDCO, got %v", rep.MissingDCO)
	}
	foundMerge := false
	for _, c := range rep.Commits {
		if c.IsMerge {
			foundMerge = true
		}
	}
	if !foundMerge {
		t.Fatalf("expected CommitAudit.IsMerge=true for --no-ff merge commit")
	}
}
