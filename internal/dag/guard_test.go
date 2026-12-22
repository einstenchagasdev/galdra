package dag

import (
	"context"
	"fmt"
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

	writeFixtureFile(t, repo, "go.mod", "module github.com/brontesiastudio/galdra\n\ngo 1.27.4\n")
	writeFixtureFile(t, repo, "CHANGELOG.md", "# Changelog\n\n## [0.0.0] - 2026-01-01\n\nInitial genesis release.\n")
	writeFixtureFile(t, repo, "docs/adr-graph/0001-sealed-genesis.md", `# Sealed Genesis ADR

This architectural decision record is sealed after genesis.

<!-- meta:start -->
`+"```yaml"+`
id: adr-0001-sealed-genesis
title: Sealed Genesis ADR
node_type: adr
layer: estratografia
mutability: sealed
domain: governance
created_at_utc: "2026-01-01T00:00:00Z"
status: active
`+"```"+`
<!-- meta:end -->
`)
	writeFixtureFile(t, repo, "docs/living-notes.md", `# Living Notes

This living document may evolve in subsequent commits.

<!-- meta:start -->
`+"```yaml"+`
id: leaf-living-notes
title: Living Notes
node_type: leaf
layer: praxiology
mutability: living
domain: governance
created_at_utc: "2026-01-01T00:00:00Z"
status: active
`+"```"+`
<!-- meta:end -->
`)
	writeFixtureFile(t, repo, ".github/workflows/ci.yml", "name: Fixture CI\n\non:\n  push:\n    branches:\n      - main\n")

	runFixtureGit(t, repo, "init", "-q", "-b", "main")
	runFixtureGit(t, repo, "config", "user.name", "Galdra Forest Ranger")
	runFixtureGit(t, repo, "config", "user.email", "ranger@galdra.invalid")
	runFixtureGit(t, repo, "config", "commit.gpgsign", "false")
	runFixtureGit(t, repo, "add", "-A")
	runFixtureGit(t, repo, "commit", "-q", "-m", "chore: genesis fixture commit")
	return repo
}

func TestGuardAdversarialSuite(t *testing.T) {
	t.Parallel()

	t.Run("case1_clean_root_commit", func(t *testing.T) {
		t.Parallel()
		repo := createFixtureRepo(t)
		rep, err := Check(context.Background(), CheckOptions{RepoDir: repo})
		if err != nil {
			t.Fatalf("Check failed: %v", err)
		}
		if !rep.OK || len(rep.Violations) != 0 {
			t.Fatalf("expected OK with 0 violations, got %+v", rep)
		}
	})

	t.Run("case2_retroactive_sealed_mutation", func(t *testing.T) {
		t.Parallel()
		repo := createFixtureRepo(t)
		writeFixtureFile(t, repo, "docs/adr-graph/0001-sealed-genesis.md", `# Sealed Genesis ADR

Unauthorized retroactive edit line.

<!-- meta:start -->
`+"```yaml"+`
id: adr-0001-sealed-genesis
title: Sealed Genesis ADR
node_type: adr
layer: estratografia
mutability: sealed
domain: governance
created_at_utc: "2026-01-01T00:00:00Z"
status: active
`+"```"+`
<!-- meta:end -->
`)
		runFixtureGit(t, repo, "add", "docs/adr-graph/0001-sealed-genesis.md")
		runFixtureGit(t, repo, "commit", "-q", "-m", "test: retroactive mutation of sealed ADR")

		rep, err := Check(context.Background(), CheckOptions{RepoDir: repo})
		if err != nil {
			t.Fatalf("Check failed: %v", err)
		}
		if rep.OK || len(rep.Violations) == 0 {
			t.Fatalf("expected immutability violation, got %+v", rep)
		}
		if rep.Violations[0].Reason != diag.ReasonDAGImmutability {
			t.Fatalf("got reason %q, want %q", rep.Violations[0].Reason, diag.ReasonDAGImmutability)
		}
	})

	t.Run("case3_retroactive_sealed_deletion", func(t *testing.T) {
		t.Parallel()
		repo := createFixtureRepo(t)
		runFixtureGit(t, repo, "rm", "-q", "docs/adr-graph/0001-sealed-genesis.md")
		runFixtureGit(t, repo, "commit", "-q", "-m", "test: retroactive deletion of sealed ADR")

		rep, err := Check(context.Background(), CheckOptions{RepoDir: repo})
		if err != nil {
			t.Fatalf("Check failed: %v", err)
		}
		if rep.OK || len(rep.Violations) == 0 {
			t.Fatalf("expected immutability violation on deletion, got %+v", rep)
		}
		if rep.Violations[0].Reason != diag.ReasonDAGImmutability {
			t.Fatalf("got reason %q, want %q", rep.Violations[0].Reason, diag.ReasonDAGImmutability)
		}
	})

	t.Run("case4_four_part_semver_leak", func(t *testing.T) {
		t.Parallel()
		repo := createFixtureRepo(t)
		writeFixtureFile(t, repo, "CHANGELOG.md", "# Changelog\n\n## [0.1.0.1] - 2026-01-02\n\nForbidden four-part version leak.\n")
		runFixtureGit(t, repo, "add", "CHANGELOG.md")
		runFixtureGit(t, repo, "commit", "-q", "-m", "test: leak 4-part SemVer")

		rep, err := Check(context.Background(), CheckOptions{RepoDir: repo})
		if err != nil {
			t.Fatalf("Check failed: %v", err)
		}
		if rep.OK || len(rep.Violations) == 0 {
			t.Fatalf("expected 4-part SemVer violation, got %+v", rep)
		}
		if rep.Violations[0].Rule != "dag.four_part_semver" || rep.Violations[0].Reason != diag.ReasonDAGAncestry {
			t.Fatalf("got rule=%q reason=%q, want dag.four_part_semver / %q", rep.Violations[0].Rule, rep.Violations[0].Reason, diag.ReasonDAGAncestry)
		}
	})

	t.Run("case5_living_file_update", func(t *testing.T) {
		t.Parallel()
		repo := createFixtureRepo(t)
		writeFixtureFile(t, repo, "docs/living-notes.md", `# Living Notes

Appended legitimate living update.

<!-- meta:start -->
`+"```yaml"+`
id: leaf-living-notes
title: Living Notes
node_type: leaf
layer: praxiology
mutability: living
domain: governance
created_at_utc: "2026-01-01T00:00:00Z"
status: active
`+"```"+`
<!-- meta:end -->
`)
		runFixtureGit(t, repo, "add", "docs/living-notes.md")
		runFixtureGit(t, repo, "commit", "-q", "-m", "test: legitimate living update")

		rep, err := Check(context.Background(), CheckOptions{RepoDir: repo})
		if err != nil {
			t.Fatalf("Check failed: %v", err)
		}
		if !rep.OK || len(rep.Violations) != 0 {
			t.Fatalf("expected OK for living update, got %+v", rep)
		}
	})

	t.Run("staged_sealed_mutation_rejected", func(t *testing.T) {
		t.Parallel()
		repo := createFixtureRepo(t)
		writeFixtureFile(t, repo, "docs/adr-graph/0001-sealed-genesis.md", "# Sealed Genesis ADR\n\nStaged mutation.\n")
		runFixtureGit(t, repo, "add", "docs/adr-graph/0001-sealed-genesis.md")

		rep, err := Check(context.Background(), CheckOptions{RepoDir: repo, Staged: true})
		if err != nil {
			t.Fatalf("Check(--staged) failed: %v", err)
		}
		if rep.OK || len(rep.Violations) == 0 {
			t.Fatalf("expected staged immutability violation, got %+v", rep)
		}
		if rep.Mode != "staged" || rep.Violations[0].Reason != diag.ReasonDAGImmutability {
			t.Fatalf("unexpected staged report: %+v", rep)
		}
	})

	t.Run("critic_verdict_log_append_only", func(t *testing.T) {
		t.Parallel()
		repo := createFixtureRepo(t)
		prxPath := "docs/wave1-prx.md"
		writeFixtureFile(t, repo, prxPath, `# Wave 1 PRX

## Critic Verdict Log

- 2026-01-01: PASS initial audit

<!-- meta:start -->
`+"```yaml"+`
id: prx-wave1
title: Wave 1 PRX
node_type: prx
layer: praxiology
mutability: living
domain: governance
created_at_utc: "2026-01-01T00:00:00Z"
status: active
`+"```"+`
<!-- meta:end -->
`)
		runFixtureGit(t, repo, "add", prxPath)
		runFixtureGit(t, repo, "commit", "-q", "-m", "docs: add wave1 prx")

		// Legitimate append
		writeFixtureFile(t, repo, prxPath, `# Wave 1 PRX

## Critic Verdict Log

- 2026-01-01: PASS initial audit
- 2026-01-02: PASS follow-up audit

<!-- meta:start -->
`+"```yaml"+`
id: prx-wave1
title: Wave 1 PRX
node_type: prx
layer: praxiology
mutability: living
domain: governance
created_at_utc: "2026-01-01T00:00:00Z"
status: active
`+"```"+`
<!-- meta:end -->
`)
		runFixtureGit(t, repo, "add", prxPath)
		repOK, err := Check(context.Background(), CheckOptions{RepoDir: repo, Staged: true})
		if err != nil {
			t.Fatalf("Check append failed: %v", err)
		}
		if !repOK.OK {
			t.Fatalf("expected append-only Critic Verdict Log to pass, got %+v", repOK)
		}

		// Non-append-only rewrite of existing entry
		writeFixtureFile(t, repo, prxPath, `# Wave 1 PRX

## Critic Verdict Log

- 2026-01-01: REWRITTEN entry

<!-- meta:start -->
`+"```yaml"+`
id: prx-wave1
title: Wave 1 PRX
node_type: prx
layer: praxiology
mutability: living
domain: governance
created_at_utc: "2026-01-01T00:00:00Z"
status: active
`+"```"+`
<!-- meta:end -->
`)
		runFixtureGit(t, repo, "add", prxPath)
		repFail, err := Check(context.Background(), CheckOptions{RepoDir: repo, Staged: true})
		if err != nil {
			t.Fatalf("Check rewrite failed: %v", err)
		}
		if repFail.OK || len(repFail.Violations) == 0 {
			t.Fatalf("expected non-append-only Critic Verdict Log violation, got %+v", repFail)
		}
		if repFail.Violations[0].Rule != "dag.critic_verdict_append_only" {
			t.Fatalf("got rule %q, want dag.critic_verdict_append_only", repFail.Violations[0].Rule)
		}
	})

	t.Run("release_branch_missing_main_hotfix_ancestry", func(t *testing.T) {
		t.Parallel()
		repo := createFixtureRepo(t)
		runFixtureGit(t, repo, "checkout", "-q", "-b", "release/v1.0")
		runFixtureGit(t, repo, "checkout", "-q", "main")
		writeFixtureFile(t, repo, "docs/living-notes.md", "# Living Notes\n\nHotfix on main.\n")
		runFixtureGit(t, repo, "add", "docs/living-notes.md")
		runFixtureGit(t, repo, "commit", "-q", "-m", "fix: hotfix on main")
		runFixtureGit(t, repo, "checkout", "-q", "release/v1.0")

		rep, err := Check(context.Background(), CheckOptions{RepoDir: repo})
		if err != nil {
			t.Fatalf("Check failed: %v", err)
		}
		if rep.OK || len(rep.Violations) == 0 {
			t.Fatalf("expected ancestry violation on release/v1.0, got %+v", rep)
		}
		if rep.Violations[0].Reason != diag.ReasonDAGAncestry {
			t.Fatalf("got reason %q, want %q", rep.Violations[0].Reason, diag.ReasonDAGAncestry)
		}
	})

	t.Run("stage_tag_leak_in_workflow", func(t *testing.T) {
		t.Parallel()
		repo := createFixtureRepo(t)
		writeFixtureFile(t, repo, ".github/workflows/ci.yml", "name: CI\non:\n  push:\n    tags:\n      - 'stage/*'\n")
		rep, err := Check(context.Background(), CheckOptions{RepoDir: repo})
		if err != nil {
			t.Fatalf("Check failed: %v", err)
		}
		if rep.OK || len(rep.Violations) == 0 {
			t.Fatalf("expected stage/* leak violation, got %+v", rep)
		}
		if rep.Violations[0].Rule != "dag.stage_leak" || rep.Violations[0].Reason != diag.ReasonDAGAncestry {
			t.Fatalf("got rule=%q reason=%q, want dag.stage_leak / %q", rep.Violations[0].Rule, rep.Violations[0].Reason, diag.ReasonDAGAncestry)
		}
	})

	t.Run("non_markdown_script_with_sealed_heredoc_ignored", func(t *testing.T) {
		t.Parallel()
		repo := createFixtureRepo(t)
		scriptPath := "scripts/fixture-helper.sh"
		writeFixtureFile(t, repo, scriptPath, "#!/usr/bin/env bash\ncat <<'EOF'\n<!-- meta:start -->\n```yaml\nmutability: sealed\n```\n<!-- meta:end -->\nEOF\n")
		runFixtureGit(t, repo, "add", scriptPath)
		runFixtureGit(t, repo, "commit", "-q", "-m", "test: add fixture script with sealed heredoc")

		// Mutate the .sh script: must pass (only *.md is subject to Backmatter immutability)
		writeFixtureFile(t, repo, scriptPath, "#!/usr/bin/env bash\n# updated comment\ncat <<'EOF'\n<!-- meta:start -->\n```yaml\nmutability: sealed\n```\n<!-- meta:end -->\nEOF\n")
		rep, err := Check(context.Background(), CheckOptions{RepoDir: repo})
		if err != nil {
			t.Fatalf("Check failed: %v", err)
		}
		if !rep.OK {
			t.Fatalf("expected editing .sh file with sealed heredoc to pass, got %+v", rep)
		}
	})

	t.Run("pure_rename_r100_on_sealed_artifact_allowed", func(t *testing.T) {
		t.Parallel()
		repo := createFixtureRepo(t)
		if err := os.MkdirAll(filepath.Join(repo, "docs", "adr-relocated"), 0o755); err != nil {
			t.Fatalf("mkdir target dir: %v", err)
		}
		runFixtureGit(t, repo, "mv", "docs/adr-graph/0001-sealed-genesis.md", "docs/adr-relocated/0001-sealed-genesis.md")

		// Verify staged/working-tree pure rename (R100) passes
		repStaged, err := Check(context.Background(), CheckOptions{RepoDir: repo})
		if err != nil {
			t.Fatalf("Check (staged R100) failed: %v", err)
		}
		if !repStaged.OK || len(repStaged.Violations) != 0 {
			t.Fatalf("expected pure R100 rename to pass before commit, got %+v", repStaged)
		}

		// Verify committed pure rename (R100) passes
		runFixtureGit(t, repo, "commit", "-q", "-m", "refactor: pure topology relocation of sealed ADR")
		repCommit, err := Check(context.Background(), CheckOptions{RepoDir: repo})
		if err != nil {
			t.Fatalf("Check (committed R100) failed: %v", err)
		}
		if !repCommit.OK || len(repCommit.Violations) != 0 {
			t.Fatalf("expected pure R100 rename to pass after commit, got %+v", repCommit)
		}
	})

	t.Run("rename_with_edit_under_r100_on_sealed_artifact_rejected", func(t *testing.T) {
		t.Parallel()
		repo := createFixtureRepo(t)
		if err := os.MkdirAll(filepath.Join(repo, "docs", "adr-relocated"), 0o755); err != nil {
			t.Fatalf("mkdir target dir: %v", err)
		}
		runFixtureGit(t, repo, "mv", "docs/adr-graph/0001-sealed-genesis.md", "docs/adr-relocated/0001-sealed-genesis.md")
		writeFixtureFile(t, repo, "docs/adr-relocated/0001-sealed-genesis.md", `# Sealed Genesis ADR

This architectural decision record was edited during relocation.

<!-- meta:start -->
`+"```yaml"+`
id: adr-0001-sealed-genesis
title: Sealed Genesis ADR
node_type: adr
layer: estratografia
mutability: sealed
domain: governance
created_at_utc: "2026-01-01T00:00:00Z"
status: active
`+"```"+`
<!-- meta:end -->
`)
		runFixtureGit(t, repo, "add", "docs/adr-relocated/0001-sealed-genesis.md")
		runFixtureGit(t, repo, "commit", "-q", "-m", "test: rename and mutate sealed ADR")

		rep, err := Check(context.Background(), CheckOptions{RepoDir: repo})
		if err != nil {
			t.Fatalf("Check failed: %v", err)
		}
		if rep.OK || len(rep.Violations) == 0 {
			t.Fatalf("expected immutability violation on R<100 rename+edit, got %+v", rep)
		}
		if rep.Violations[0].Reason != diag.ReasonDAGImmutability {
			t.Fatalf("got reason %q, want %q", rep.Violations[0].Reason, diag.ReasonDAGImmutability)
		}
		if strings.Contains(rep.Violations[0].Message, "R100") {
			t.Fatalf("expected R<100 status in violation message, got %q", rep.Violations[0].Message)
		}
	})
}

func TestValidateMarkdownTreeAndGraphProjection(t *testing.T) {
	t.Parallel()
	repo := createFixtureRepo(t)

	subRep, err := ValidateMarkdownTree(repo)
	if err != nil {
		t.Fatalf("ValidateMarkdownTree failed: %v", err)
	}
	if len(subRep.Violations) != 0 || subRep.GovernedCount != 2 || subRep.UniqueIDs != 2 {
		t.Fatalf("unexpected substrate report: %+v", subRep)
	}

	graphData, err := BuildGraph(context.Background(), GraphOptions{RepoDir: repo})
	if err != nil {
		t.Fatalf("BuildGraph failed: %v", err)
	}
	if len(graphData.Nodes) < 3 {
		t.Fatalf("expected >= 3 graph nodes (1 commit + 2 docs), got %d", len(graphData.Nodes))
	}

	for _, format := range []string{"ansi", "mermaid", "d2"} {
		out, err := RenderGraph(graphData, format)
		if err != nil {
			t.Fatalf("RenderGraph(%s) failed: %v", format, err)
		}
		if !strings.Contains(out, "Sealed Genesis ADR") {
			t.Fatalf("RenderGraph(%s) missing ADR node: %s", format, out)
		}
	}

	if _, err := RenderGraph(graphData, "bogus"); diag.ExitCodeOf(err) != diag.ExitContract {
		t.Fatalf("expected ExitContract for invalid format, got %v", err)
	}
}

func TestCheckBlastRadiusHardCap(t *testing.T) {
	dir := t.TempDir()
	mustGit := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=Tester",
			"GIT_AUTHOR_EMAIL=tester@example.com",
			"GIT_COMMITTER_NAME=Tester",
			"GIT_COMMITTER_EMAIL=tester@example.com",
		)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v failed: %v\n%s", args, err, string(out))
		}
	}

	mustGit("init", "-b", "main")
	writeTestFile := func(name, content string) {
		t.Helper()
		full := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	// Seed 17 existing tracked files in base commit so we can test pure [M] edits.
	for i := 1; i <= 17; i++ {
		writeTestFile(fmt.Sprintf("existing/e%02d.txt", i), "base\n")
	}
	mustGit("add", "existing/")
	mustGit("commit", "-m", "base")

	// 1. Pure [M] positive boundary: 14 modified files (score 14 <= 16) MUST pass.
	for i := 1; i <= 14; i++ {
		writeTestFile(fmt.Sprintf("existing/e%02d.txt", i), "modified\n")
	}
	mustGit("add", "existing/")
	repModOK, err := Check(context.Background(), CheckOptions{RepoDir: dir, Staged: true})
	if err != nil {
		t.Fatalf("Check(staged, 14 M) error = %v", err)
	}
	if !repModOK.OK {
		t.Fatalf("expected 14 [M] files (score 14 <= 16) to pass, got: %+v", repModOK.Violations)
	}

	// 2. Pure [M] negative boundary: 17 modified files (score 17 > 16) MUST fail closed.
	for i := 15; i <= 17; i++ {
		writeTestFile(fmt.Sprintf("existing/e%02d.txt", i), "modified\n")
	}
	mustGit("add", "existing/")
	repModFail, err := Check(context.Background(), CheckOptions{RepoDir: dir, Staged: true})
	if err != nil {
		t.Fatalf("Check(staged, 17 M) error = %v", err)
	}
	if repModFail.OK {
		t.Fatalf("expected 17 [M] files (score 17 > 16) to fail closed")
	}

	// Reset index to test pure [A] boundaries.
	mustGit("reset", "--hard", "HEAD")

	// 3. Pure [A] positive boundary: 8 added files (score 8*2 = 16 <= 16) MUST pass.
	for i := 1; i <= 8; i++ {
		writeTestFile(fmt.Sprintf("pkg/a%02d.txt", i), "new\n")
	}
	mustGit("add", "pkg/")
	repAddOK, err := Check(context.Background(), CheckOptions{RepoDir: dir, Staged: true})
	if err != nil {
		t.Fatalf("Check(staged, 8 A) error = %v", err)
	}
	if !repAddOK.OK {
		t.Fatalf("expected 8 [A] files (score 16 <= 16) to pass, got: %+v", repAddOK.Violations)
	}

	// 4. Pure [A] negative boundary: 9 added files (score 9*2 = 18 > 16) MUST fail closed.
	writeTestFile("pkg/a09.txt", "overflow\n")
	mustGit("add", "pkg/a09.txt")
	repAddFail, err := Check(context.Background(), CheckOptions{RepoDir: dir, Staged: true})
	if err != nil {
		t.Fatalf("Check(staged, 9 A) error = %v", err)
	}
	if repAddFail.OK {
		t.Fatalf("expected 9 [A] files (score 18 > 16) to fail closed")
	}
	found := false
	for _, v := range repAddFail.Violations {
		if v.Rule == "dag.blast_radius_exceeded" && v.Reason == diag.ReasonBlastRadiusExceeded {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("missing dag.blast_radius_exceeded violation: %+v", repAddFail.Violations)
	}

	// 5. Negative range check: committed 9 [A] diff against HEAD~1 MUST fail closed.
	mustGit("commit", "-m", "overflow")
	repRange, err := Check(context.Background(), CheckOptions{RepoDir: dir, Base: "HEAD~1", Head: "HEAD"})
	if err != nil {
		t.Fatalf("Check(range, 9 A) error = %v", err)
	}
	if repRange.OK {
		t.Fatalf("expected 9 [A] range (score 18 > 16) to fail closed")
	}
}

func TestCheckOPSECPrivateFileBlocked(t *testing.T) {
	dir := t.TempDir()
	mustGit := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=Tester",
			"GIT_AUTHOR_EMAIL=tester@example.com",
			"GIT_COMMITTER_NAME=Tester",
			"GIT_COMMITTER_EMAIL=tester@example.com",
		)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v failed: %v\n%s", args, err, string(out))
		}
	}

	mustGit("init", "-b", "main")
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("# Base\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	mustGit("add", "README.md")
	mustGit("commit", "-m", "base")

	for _, name := range []string{"PENDENCES.md", "notes.local.md", "roadmap.private.md"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("# Private\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		mustGit("add", "-f", name)
		rep, err := Check(context.Background(), CheckOptions{RepoDir: dir, Staged: true})
		if err != nil {
			t.Fatalf("Check(%s) error = %v", name, err)
		}
		if rep.OK {
			t.Fatalf("expected private OPSEC file %q to fail closed, got OK=true", name)
		}
		found := false
		for _, v := range rep.Violations {
			if v.Rule == "dag.opsec_private_file" && v.Reason == diag.ReasonOPSECLeak {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("missing dag.opsec_private_file violation for %q: %+v", name, rep.Violations)
		}
		mustGit("reset", "--hard", "HEAD")
	}
}
