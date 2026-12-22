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
	files := []ChangedFile{
		{Status: "A", Path: "stg-prx-graphs/v1/1.2/1.2.0.4-stg.md"},
		{Status: "A", Path: "stg-prx-graphs/v1/1.2/1.2.0.4-prx.md"},
		{Status: "M", Path: "internal/pr/preview.go"},
		{Status: "M", Path: "internal/pr/preview_test.go"},
	}
	b := computeBlastRadiusBudget(files)
	if b.Score != 6 || b.MaxScore != 16 || b.Added != 2 || b.Other != 2 || !b.OK {
		t.Fatalf("unexpected budget: %+v", b)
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
	if !strings.Contains(term, "blast-radius budget: W(Delta)=6/16 (A=2*2 + M/D/R=2*1) [PASS]") {
		t.Fatalf("missing weighted budget line in terminal render:\n%s", term)
	}

	repGH := *rep
	repGH.Format = "github-summary"
	ghOut, err := Render(&repGH)
	if err != nil {
		t.Fatalf("Render(github-summary) failed: %v", err)
	}
	if !strings.Contains(ghOut, "- **Blast-Radius Budget:** `W(Delta)=6/16` (`A=2*2 + M/D/R=2*1`) — PASS") {
		t.Fatalf("missing weighted budget line in github-summary render:\n%s", ghOut)
	}

	overflow := make([]ChangedFile, 9)
	for i := range overflow {
		overflow[i] = ChangedFile{Status: "A", Path: "pkg/new.go"}
	}
	ob := computeBlastRadiusBudget(overflow)
	if ob.Score != 18 || ob.OK {
		t.Fatalf("expected 9 [A] files to overflow (score 18, ok=false), got %+v", ob)
	}
}
