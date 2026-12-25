package guard

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/brontesiastudio/galdra/internal/diag"
	"github.com/brontesiastudio/galdra/internal/gitx"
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

func TestCheckEmpiricalPRBoundsAndLSCExceptions(t *testing.T) {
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
	writeTestFile := func(rel, content string) {
		t.Helper()
		full := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	mustGit("init", "-b", "main")
	writeTestFile("go.mod", "module example.com/test\n\ngo 1.27\n")
	for i := 1; i <= 12; i++ {
		writeTestFile(fmt.Sprintf("internal/c%02d/c.go", i),
			"package c\n\nimport \"example.com/test/internal/dag\"\n\nfunc F() { dag.Ping() }\n")
	}
	mustGit("add", ".")
	mustGit("commit", "-m", "base")

	// 1. SmartBear single-file 420-LOC monolith MUST fail closed (closes old W=1/16 blind spot).
	var mono strings.Builder
	mono.WriteString("package mono\n\nfunc Huge(x int) int {\n")
	for i := 0; i < 418; i++ {
		mono.WriteString("\tx++\n")
	}
	mono.WriteString("\treturn x\n}\n")
	writeTestFile("internal/mono/huge.go", mono.String())
	mustGit("add", "internal/mono/huge.go")
	repMono, err := Check(context.Background(), CheckOptions{RepoDir: dir, Staged: true})
	if err != nil {
		t.Fatalf("Check(monolith) error = %v", err)
	}
	if repMono.OK {
		t.Fatalf("expected 420-LOC single-file monolith to fail closed under SmartBear <= 400 LOC bound")
	}
	mustGit("reset", "--hard", "HEAD")

	// 2. Google Sadowski file-sprawl overflow: 11 semantic production code files MUST fail closed.
	for i := 1; i <= 11; i++ {
		writeTestFile(fmt.Sprintf("internal/s%02d/s.go", i), "package s\n\nfunc S() int { return 1 }\n")
	}
	mustGit("add", "internal/")
	repSprawl, err := Check(context.Background(), CheckOptions{RepoDir: dir, Staged: true})
	if err != nil {
		t.Fatalf("Check(11 semantic files) error = %v", err)
	}
	if repSprawl.OK {
		t.Fatalf("expected 11 semantic code files (> 10 Google bound) to fail closed")
	}
	mustGit("reset", "--hard", "HEAD")

	// 3. Google LSC mechanical refactor exception: 12 caller files rewriting ONLY import + qualifier MUST pass.
	for i := 1; i <= 12; i++ {
		writeTestFile(fmt.Sprintf("internal/c%02d/c.go", i),
			"package c\n\nimport \"example.com/test/internal/guard\"\n\nfunc F() { guard.Ping() }\n")
	}
	mustGit("add", "internal/")
	repLSC, err := Check(context.Background(), CheckOptions{RepoDir: dir, Staged: true})
	if err != nil {
		t.Fatalf("Check(12 mechanical LSC) error = %v", err)
	}
	if !repLSC.OK {
		t.Fatalf("expected 12-file pure mechanical LSC refactor to pass, got: %+v", repLSC.Violations)
	}
	bounds, err := EvaluatePRBounds(context.Background(), gitx.NewGitRunner(dir), "--cached", "HEAD")
	if err != nil {
		t.Fatalf("EvaluatePRBounds error = %v", err)
	}
	if bounds.MechanicalFiles != 12 || bounds.SemanticCodeFiles != 0 || len(bounds.Exceptions) == 0 || bounds.Exceptions[0] != ExceptionMechanicalLSC {
		t.Fatalf("unexpected LSC bounds report: %+v", bounds)
	}
}

func TestCheckCriticSealIntegrity(t *testing.T) {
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
	writePRX := func(rel, body string) {
		t.Helper()
		full := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	mustGit("init", "-b", "main")
	writePRX("README.md", "# Base\n")
	mustGit("add", "README.md")
	mustGit("commit", "-m", "base")

	// Case 1: Reproduces PR #14 exact escape — sealed receipt with PASS + local UNCERTIFIED MUST fail closed.
	localLeak := "# Receipt\n\n## Critic Verdict Log\n\n```yaml\nattempt: 1\nverdict: PASS\nblocking_findings: []\nuncertified:\n  - \"UNCERTIFIED: Live Antigravity harness activation was not executed\"\n```\n\n<!-- meta:start -->\n```yaml\nid: TEST-PRX-1\ntitle: \"Receipt\"\nnode_type: prx\nlayer: praxiology\nmutability: sealed\nstatus: active\n```\n<!-- meta:end -->\n"
	writePRX("stg-prx-graphs/v1/1.2/1.2.0.5-prx.md", localLeak)
	mustGit("add", "stg-prx-graphs/v1/1.2/1.2.0.5-prx.md")
	rep1, err := Check(context.Background(), CheckOptions{RepoDir: dir, Staged: true})
	if err != nil {
		t.Fatalf("Check(local uncertified) error = %v", err)
	}
	if rep1.OK {
		t.Fatalf("expected sealed -prx.md with local UNCERTIFIED to fail closed")
	}
	foundSeal := false
	for _, v := range rep1.Violations {
		if v.Rule == "guard.critic_seal_integrity" && v.Reason == diag.ReasonCriticSealInvalid {
			foundSeal = true
		}
	}
	if !foundSeal {
		t.Fatalf("expected guard.critic_seal_integrity violation, got %+v", rep1.Violations)
	}
	mustGit("reset", "--hard", "HEAD")

	// Case 2: Sealed receipt with terminal FAIL_IMPL MUST fail closed.
	failImpl := "# Receipt\n\n## Critic Verdict Log\n\n```yaml\nattempt: 1\nverdict: FAIL_IMPL\nblocking_findings:\n  - \"missing test\"\n```\n\n<!-- meta:start -->\n```yaml\nid: TEST-PRX-2\ntitle: \"Receipt\"\nnode_type: prx\nlayer: praxiology\nmutability: sealed\nstatus: active\n```\n<!-- meta:end -->\n"
	writePRX("stg-prx-graphs/v1/1.2/1.2.0.6-prx.md", failImpl)
	mustGit("add", "stg-prx-graphs/v1/1.2/1.2.0.6-prx.md")
	rep2, err := Check(context.Background(), CheckOptions{RepoDir: dir, Staged: true})
	if err != nil {
		t.Fatalf("Check(FAIL_IMPL) error = %v", err)
	}
	if rep2.OK {
		t.Fatalf("expected sealed -prx.md with FAIL_IMPL to fail closed")
	}
	mustGit("reset", "--hard", "HEAD")

	// Case 3: Multi-attempt closed-loop bounce-back (attempt 1 FAIL_IMPL -> attempt 2 PASS, remote-only UNCERTIFIED) MUST pass.
	validClosedLoop := "# Receipt\n\n## Critic Verdict Log\n\n```yaml\n- attempt: 1\n  verdict: FAIL_IMPL\n  blocking_findings:\n    - \"missing live tmux test\"\n  uncertified:\n    - \"UNCERTIFIED: live harness activation\"\n- attempt: 2\n  verdict: PASS\n  blocking_findings: []\n  uncertified:\n    - \"UNCERTIFIED: Remote GitHub Actions CI run on PR branch (post-push)\"\n```\n\n<!-- meta:start -->\n```yaml\nid: TEST-PRX-3\ntitle: \"Receipt\"\nnode_type: prx\nlayer: praxiology\nmutability: sealed\nstatus: active\n```\n<!-- meta:end -->\n"
	frozenStg := "# Step 1.2.0.6\n\n<!-- meta:start -->\n```yaml\nid: TEST-STG-3\ntitle: \"Step 1.2.0.6\"\nnode_type: stg\nlayer: estratografia\nmutability: frozen\nstatus: active\n```\n<!-- meta:end -->\n"
	writePRX("stg-prx-graphs/v1/1.2/1.2.0.6-stg.md", frozenStg)
	writePRX("stg-prx-graphs/v1/1.2/1.2.0.6-prx.md", validClosedLoop)
	mustGit("add", "stg-prx-graphs/v1/1.2/1.2.0.6-stg.md", "stg-prx-graphs/v1/1.2/1.2.0.6-prx.md")
	rep3, err := Check(context.Background(), CheckOptions{RepoDir: dir, Staged: true})
	if err != nil {
		t.Fatalf("Check(valid bounce-back) error = %v", err)
	}
	if !rep3.OK {
		t.Fatalf("expected valid closed-loop bounce-back PASS with remote-only UNCERTIFIED to pass, got %+v", rep3.Violations)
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

	for _, name := range []string{"PENDENCES.md", "security-surfaces.md", "notes.local.md", "roadmap.private.md"} {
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

func TestCriticSealIntegrityFPRAndFNRMatrix(t *testing.T) {
	// True Negatives: legitimate post-push remote CI notes MUST be allowed (target FPR = 0/10).
	// Grounded in Google Tricorder (Sadowski et al., CACM 2018: <10% effective FPR) and
	// Hanley & Lippman-Hand (JAMA 1983, Rule of Three 3/n).
	legitimateRemoteNotes := []string{
		"Remote GitHub Actions CI harness run pending push",
		"Remote GitHub Actions CI workflow (not run locally prior to push)",
		"Remote SLSA provenance attestation remains UNCERTIFIED: remote_ci_pending until push",
		"Post-push GitHub Actions release matrix and harness integration check pending",
		"Upstream CI Linux/macOS runner verification deferred until post-push PR creation",
		"Remote CI test harness execution pending merge to main",
		"GitHub Actions security workflow cannot run locally and is pending push",
		"Post-push SLSA provenance and remote harness attestation pending",
		"Remote GitHub Actions multi-OS matrix pending post-push trigger",
		"Upstream CI harness benchmark suite deferred until after push",
	}

	// True Positives: forbidden local basal gaps MUST be blocked (target FNR = 0/10).
	forbiddenLocalGaps := []string{
		"Live host harness invocation of engagement-stg-legislative was not executed",
		"Pre-authoring receipt not yet written before Critic audit",
		"Remote CI pending; local Docker adversarial probe not included in this run",
		"Remote GitHub Actions pending, and live harness activation was skipped locally",
		"Local unit tests and go test -race were not executed",
		"Remote CI pending; local harness verification skipped",
		"Local build and smoke check were not executed before seal",
		"Remote GitHub Actions pending; host harness runtime probe untested locally",
		"Docker clean-room suite not run in docker before sealing",
		"Live tmux behavioral verification deferred for later PR",
		"Remote CI pending; Local unit tests and go test -race were not executed",
		"Remote GitHub Actions pending; local lint/smoke check skipped",
	}

	var falsePositives []string
	for _, note := range legitimateRemoteNotes {
		if !isAllowedRemoteUncertified(note) {
			falsePositives = append(falsePositives, note)
		}
	}
	var falseNegatives []string
	for _, gap := range forbiddenLocalGaps {
		if isAllowedRemoteUncertified(gap) {
			falseNegatives = append(falseNegatives, gap)
		}
	}

	if len(falsePositives) > 0 || len(falseNegatives) > 0 {
		t.Fatalf("Neyman-Pearson confusion matrix breach: FPR=%d/%d (%q) FNR=%d/%d (%q)",
			len(falsePositives), len(legitimateRemoteNotes), falsePositives,
			len(falseNegatives), len(forbiddenLocalGaps), falseNegatives)
	}
}

func TestReleaseBranchPerCommitBoundsVsFeatureRangeBounds(t *testing.T) {
	dir := t.TempDir()
	gitExec := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, string(out))
		}
	}
	writeGo := func(name string, lines int) {
		t.Helper()
		var b strings.Builder
		b.WriteString("package p\nfunc F" + name + "() int {\n\tx := 0\n")
		for i := 0; i < lines; i++ {
			b.WriteString("\tx++\n")
		}
		b.WriteString("\treturn x\n}\n")
		if err := os.MkdirAll(filepath.Join(dir, "pkg"), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "pkg", name+".go"), []byte(b.String()), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	gitExec("init", "-b", "main")
	gitExec("config", "user.name", "test")
	gitExec("config", "user.email", "test@users.noreply.github.com")
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("# Base\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitExec("add", "README.md")
	gitExec("-c", "commit.gpgsign=false", "commit", "-m", "base")

	// Feature branch accumulating 2x250 SLOC = 500 SLOC MUST fail closed against main
	gitExec("checkout", "-b", "feat/smuggle")
	writeGo("a", 250)
	gitExec("add", "pkg/a.go")
	gitExec("-c", "commit.gpgsign=false", "commit", "-m", "c1")
	writeGo("b", 250)
	gitExec("add", "pkg/b.go")
	gitExec("-c", "commit.gpgsign=false", "commit", "-m", "c2")
	repFeat, err := Check(context.Background(), CheckOptions{RepoDir: dir, Base: "main", Head: "HEAD"})
	if err != nil {
		t.Fatal(err)
	}
	if repFeat.OK {
		t.Fatalf("expected feat/smuggle 500 SLOC cumulative range to fail closed")
	}

	// Release accumulation branch with 2x250 SLOC commits MUST pass per-commit bounds
	gitExec("checkout", "-b", "release/1.2", "feat/smuggle")
	repRel, err := Check(context.Background(), CheckOptions{RepoDir: dir, Base: "main", Head: "HEAD"})
	if err != nil {
		t.Fatal(err)
	}
	if !repRel.OK {
		t.Fatalf("expected release/1.2 with bounded 250-SLOC commits to pass, got %+v", repRel.Violations)
	}

	// Release branch with ONE 420-SLOC commit MUST still fail closed
	writeGo("huge", 420)
	gitExec("add", "pkg/huge.go")
	gitExec("-c", "commit.gpgsign=false", "commit", "-m", "huge")
	repRelHuge, err := Check(context.Background(), CheckOptions{RepoDir: dir, Base: "main", Head: "HEAD"})
	if err != nil {
		t.Fatal(err)
	}
	if repRelHuge.OK {
		t.Fatalf("expected release/1.2 containing a 420-SLOC commit to fail closed")
	}
}

func TestIsReleaseBranchRefEnvPrecedence(t *testing.T) {
	dir := t.TempDir()
	gitExec := func(args ...string) string {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("git %v failed: %v\n%s", args, err, string(out))
		}
		return strings.TrimSpace(string(out))
	}
	gitExec("init", "-b", "main")
	gitExec("config", "user.name", "test")
	gitExec("config", "user.email", "test@users.noreply.github.com")
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("# Base\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitExec("add", "README.md")
	gitExec("-c", "commit.gpgsign=false", "commit", "-m", "base")
	gitExec("checkout", "-b", "feat/smuggle")
	sha := gitExec("rev-parse", "HEAD")

	g := gitx.NewGitRunner(dir)
	ctx := context.Background()

	// Attached feat/* MUST NOT be overridden by outer GITHUB_HEAD_REF=release/1.2.
	t.Setenv("GITHUB_HEAD_REF", "release/1.2")
	if isReleaseBranchRef(ctx, g, "HEAD") {
		t.Fatalf("attached feat/smuggle must not be classified as release branch via GITHUB_HEAD_REF")
	}
	if isReleaseBranchRef(ctx, g, "feat/smuggle") {
		t.Fatalf("explicit feat/smuggle ref must not be classified as release branch via GITHUB_HEAD_REF")
	}
	if !isReleaseBranchRef(ctx, g, "release/1.2") {
		t.Fatalf("explicit release/1.2 ref must be classified as release branch")
	}

	// Detached HEAD (GitHub Actions pull_request checkout) MUST fall back to GITHUB_HEAD_REF.
	gitExec("checkout", "--detach", sha)
	if !isReleaseBranchRef(ctx, g, "HEAD") {
		t.Fatalf("detached HEAD with GITHUB_HEAD_REF=release/1.2 must be classified as release branch")
	}
	t.Setenv("GITHUB_HEAD_REF", "feat/smuggle")
	if isReleaseBranchRef(ctx, g, "HEAD") {
		t.Fatalf("detached HEAD with GITHUB_HEAD_REF=feat/smuggle must not be classified as release branch")
	}
	t.Setenv("GITHUB_HEAD_REF", "")
	if isReleaseBranchRef(ctx, g, "HEAD") {
		t.Fatalf("detached HEAD with empty GITHUB_HEAD_REF must not be classified as release branch")
	}
}

func TestMonotonicFileSizeRatchet(t *testing.T) {
	dir := createFixtureRepo(t)
	runFixtureGit(t, dir, "checkout", "-b", "release/2.0")

	makeGo := func(lines int) string {
		var b strings.Builder
		b.WriteString("package sample\n\nfunc f() int {\n\tx := 0\n")
		for i := 0; i < lines; i++ {
			b.WriteString("\tx++\n")
		}
		b.WriteString("\treturn x\n}\n")
		return b.String()
	}

	// Commit a grandfathered 420-SLOC file initially (bypassing hooks via direct git commit in temp fixture).
	writeFixtureFile(t, dir, "legacy.go", makeGo(420))
	runFixtureGit(t, dir, "add", "legacy.go")
	runFixtureGit(t, dir, "commit", "-m", "init legacy")

	// Case 1: Growing grandfathered >400 SLOC file MUST be blocked.
	writeFixtureFile(t, dir, "legacy.go", makeGo(425))
	runFixtureGit(t, dir, "add", "legacy.go")
	repGrow, err := Check(context.Background(), CheckOptions{RepoDir: dir, Staged: true})
	if err != nil {
		t.Fatalf("Check grow failed: %v", err)
	}
	foundRatchet := false
	for _, v := range repGrow.Violations {
		if v.Rule == "guard.monotonic_file_ratchet" {
			foundRatchet = true
		}
	}
	if !foundRatchet {
		t.Fatalf("expected guard.monotonic_file_ratchet on growing monolith, got %+v", repGrow.Violations)
	}

	// Case 2: Shrinking grandfathered >400 SLOC file MUST pass ratchet.
	writeFixtureFile(t, dir, "legacy.go", makeGo(410))
	runFixtureGit(t, dir, "add", "legacy.go")
	repShrink, err := Check(context.Background(), CheckOptions{RepoDir: dir, Staged: true})
	if err != nil {
		t.Fatalf("Check shrink failed: %v", err)
	}
	for _, v := range repShrink.Violations {
		if v.Rule == "guard.monotonic_file_ratchet" {
			t.Fatalf("shrinking grandfathered monolith should pass ratchet, got %+v", v)
		}
	}
	runFixtureGit(t, dir, "reset", "-q", "HEAD", "legacy.go")
	runFixtureGit(t, dir, "checkout", "--", "legacy.go")

	// Case 3: Newly added file > 400 SLOC MUST be blocked.
	writeFixtureFile(t, dir, "fresh_big.go", makeGo(405))
	runFixtureGit(t, dir, "add", "fresh_big.go")
	repNewBig, err := Check(context.Background(), CheckOptions{RepoDir: dir, Staged: true})
	if err != nil {
		t.Fatalf("Check new big failed: %v", err)
	}
	foundNew := false
	for _, v := range repNewBig.Violations {
		if v.Rule == "guard.monotonic_file_ratchet" {
			foundNew = true
		}
	}
	if !foundNew {
		t.Fatalf("expected guard.monotonic_file_ratchet on new >400 SLOC file, got %+v", repNewBig.Violations)
	}
}
