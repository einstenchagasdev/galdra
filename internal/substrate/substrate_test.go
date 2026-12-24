package substrate

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/brontesiastudio/galdra/internal/diag"
)

func writeFile(t *testing.T, root, rel, content string) {
	t.Helper()
	full := filepath.Join(root, filepath.FromSlash(rel))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", full, err)
	}
	if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
		t.Fatalf("write %s: %v", full, err)
	}
}

func makeStubBin(t *testing.T, binDir, name string) {
	t.Helper()
	p := filepath.Join(binDir, name)
	if err := os.WriteFile(p, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatalf("write stub %s: %v", name, err)
	}
}

func createCompliantChildRepo(t *testing.T) string {
	t.Helper()
	repo := t.TempDir()
	writeFile(t, repo, "Makefile", ".PHONY: test build\ntest:\n\t@true\nbuild:\n\t@true\n")
	writeFile(t, repo, "ARCHITECTURE.md", "# Child Architecture\n\nOverview.\n")
	writeFile(t, repo, "stg-prx-graphs/goals.md", `# Goals

Execution graph goals.

<!-- meta:start -->
`+"```yaml"+`
id: child-goals
title: Goals
node_type: leaf
layer: praxiology
mutability: living
domain: child
created_at_utc: "2026-01-01T00:00:00Z"
status: active
`+"```"+`
<!-- meta:end -->
`)
	cmd := exec.Command("git", "init", "-q", "-b", "main")
	cmd.Dir = repo
	cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, string(out))
	}
	for _, args := range [][]string{
		{"config", "user.name", "Tester"},
		{"config", "user.email", "tester@galdra.invalid"},
		{"config", "commit.gpgsign", "false"},
		{"add", "-A"},
		{"commit", "-q", "-m", "chore: genesis"},
	} {
		c := exec.Command("git", args...)
		c.Dir = repo
		c.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
		if out, err := c.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, string(out))
		}
	}
	return repo
}

func TestControlPlaneConformanceVectors(t *testing.T) {
	t.Parallel()

	// Vector 1: Clean CI run with all substrates on synthetic PATH
	t.Run("vector1_clean_ci_run", func(t *testing.T) {
		t.Parallel()
		repo := createCompliantChildRepo(t)
		binDir := t.TempDir()
		makeStubBin(t, binDir, "make")
		makeStubBin(t, binDir, "actionlint")
		makeStubBin(t, binDir, "zizmor")

		rep, err := RunCI(context.Background(), CIOptions{
			RepoDir:    repo,
			JSONOutput: true,
			Env:        []string{"PATH=" + binDir + ":/usr/bin:/bin"},
			IsTTY:      func() bool { return false },
		})
		if err != nil {
			t.Fatalf("RunCI clean failed: %v", err)
		}
		if !rep.OK || !rep.Certified || len(rep.SkippedStages) != 0 {
			t.Fatalf("expected certified clean CI report, got %+v", rep)
		}
	})

	// Vector 2: Missing substrate (zizmor) fails closed with exit 1 / err_substrate_missing
	t.Run("vector2_missing_zizmor_fail_closed", func(t *testing.T) {
		t.Parallel()
		repo := createCompliantChildRepo(t)
		binDir := t.TempDir()
		makeStubBin(t, binDir, "make")
		makeStubBin(t, binDir, "actionlint")
		// zizmor intentionally absent

		_, err := RunCI(context.Background(), CIOptions{
			RepoDir:    repo,
			JSONOutput: true,
			Env:        []string{"PATH=" + binDir},
			IsTTY:      func() bool { return false },
		})
		if err == nil {
			t.Fatal("expected error when zizmor is missing, got nil")
		}
		derr := diag.FromError("ci", err)
		if derr.ExitCode() != diag.ExitRuntime || derr.Reason != diag.ReasonSubstrateMissing {
			t.Fatalf("got exit=%d reason=%q, want 1 / %q", derr.ExitCode(), derr.Reason, diag.ReasonSubstrateMissing)
		}
	})

	// Vector 3: Explicit --skip zizmor marks certified=false and lists skipped_stages
	t.Run("vector3_explicit_skip_honesty", func(t *testing.T) {
		t.Parallel()
		repo := createCompliantChildRepo(t)
		binDir := t.TempDir()
		makeStubBin(t, binDir, "make")
		makeStubBin(t, binDir, "actionlint")

		rep, err := RunCI(context.Background(), CIOptions{
			RepoDir:    repo,
			Skip:       []string{"zizmor"},
			JSONOutput: true,
			Env:        []string{"PATH=" + binDir},
			IsTTY:      func() bool { return false },
		})
		if err != nil {
			t.Fatalf("RunCI(--skip zizmor) failed: %v", err)
		}
		if !rep.OK || rep.Certified || len(rep.SkippedStages) != 1 || rep.SkippedStages[0] != "zizmor" {
			t.Fatalf("expected uncertified report skipping zizmor, got %+v", rep)
		}
	})

	// Vector 6: CI=true suppresses interactive prompts and fails closed immediately without blocking stdin
	t.Run("vector6_ci_true_no_stdin_block", func(t *testing.T) {
		t.Parallel()
		repo := createCompliantChildRepo(t)
		binDir := t.TempDir()
		makeStubBin(t, binDir, "make")
		// actionlint missing; stdin is a blocking pipe that never closes
		pr, pw, err := os.Pipe()
		if err != nil {
			t.Fatalf("os.Pipe: %v", err)
		}
		defer pr.Close()
		defer pw.Close()

		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		_, runErr := RunCI(ctx, CIOptions{
			RepoDir: repo,
			Env:     []string{"PATH=" + binDir, "CI=true"},
			Stdin:   pr,
			IsTTY:   func() bool { return true }, // even if TTY reported true, CI=true must suppress prompt
		})
		if runErr == nil {
			t.Fatal("expected fail-closed error under CI=true")
		}
		derr := diag.FromError("ci", runErr)
		if derr.ExitCode() != diag.ExitRuntime || derr.Reason != diag.ReasonSubstrateMissing {
			t.Fatalf("got exit=%d reason=%q, want 1 / %q", derr.ExitCode(), derr.Reason, diag.ReasonSubstrateMissing)
		}
	})
}

func TestMakefileAcyclicityDetection(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	mk := filepath.Join(dir, "Makefile")
	writeFile(t, dir, "Makefile", ".PHONY: test\ntest:\n\tgaldra dag check\n")

	viols, err := CheckMakefileAcyclicity(mk)
	if err != nil {
		t.Fatalf("CheckMakefileAcyclicity failed: %v", err)
	}
	if len(viols) == 0 || viols[0].Rule != "substrate.acyclicity" {
		t.Fatalf("expected acyclicity violation, got %+v", viols)
	}
}

func TestChildTopologyAuditVectors(t *testing.T) {
	t.Parallel()

	t.Run("output_a_compliant", func(t *testing.T) {
		t.Parallel()
		repo := createCompliantChildRepo(t)
		rep, err := Audit(context.Background(), repo, "auto")
		if err != nil {
			t.Fatalf("Audit failed: %v", err)
		}
		if !rep.OK || rep.Topology != "authorial_child_project" || len(rep.Violations) != 0 {
			t.Fatalf("unexpected Output A report: %+v", rep)
		}
	})

	t.Run("output_a_skills_duplication", func(t *testing.T) {
		t.Parallel()
		repo := createCompliantChildRepo(t)
		writeFile(t, repo, "skills/engagement/dup.md", "# Dup\n")
		rep, err := Audit(context.Background(), repo, "auto")
		if err != nil {
			t.Fatalf("Audit failed: %v", err)
		}
		if rep.OK || len(rep.Violations) == 0 || rep.Violations[0].Reason != diag.ReasonConstitutionDup {
			t.Fatalf("expected err_constitution_duplication, got %+v", rep)
		}
	})

	t.Run("output_a_constitution_duplication", func(t *testing.T) {
		t.Parallel()
		repo := createCompliantChildRepo(t)
		writeFile(t, repo, "constitution/axioms/dup.md", "# Dup\n")
		rep, err := Audit(context.Background(), repo, "auto")
		if err != nil {
			t.Fatalf("Audit failed: %v", err)
		}
		if rep.OK || len(rep.Violations) == 0 || rep.Violations[0].Reason != diag.ReasonConstitutionDup {
			t.Fatalf("expected err_constitution_duplication, got %+v", rep)
		}
	})

	t.Run("output_b_airgap_violation", func(t *testing.T) {
		t.Parallel()
		repo := t.TempDir()
		writeFile(t, repo, "recognition/inf/notes.md", "# Notes\n")
		writeFile(t, repo, "hierarchy/inf/map.md", "# Map\n")
		writeFile(t, repo, "engagement/codebase/goals.md", "# Leaked\n")
		rep, err := Audit(context.Background(), repo, "auto")
		if err != nil {
			t.Fatalf("Audit failed: %v", err)
		}
		if rep.OK || rep.Topology != "external_fork_workspace" || len(rep.Violations) == 0 || rep.Violations[0].Reason != diag.ReasonAirgapViolation {
			t.Fatalf("expected err_airgap_violation, got %+v", rep)
		}
	})

	t.Run("output_a_topology_blending", func(t *testing.T) {
		t.Parallel()
		repo := createCompliantChildRepo(t)
		writeFile(t, repo, "recognition/inf/blend.md", "# Blend\n")
		rep, err := Audit(context.Background(), repo, "auto")
		if err != nil {
			t.Fatalf("Audit failed: %v", err)
		}
		if rep.OK || len(rep.Violations) == 0 || rep.Violations[0].Reason != diag.ReasonTopologyMismatch {
			t.Fatalf("expected err_topology_mismatch, got %+v", rep)
		}
	})
}

func TestDoctorReadOnly(t *testing.T) {
	t.Parallel()
	repo := createCompliantChildRepo(t)
	rep, err := Doctor(context.Background(), repo, nil)
	if err != nil {
		t.Fatalf("Doctor failed: %v", err)
	}
	if !rep.OK || rep.Command != "doctor" || len(rep.Tools) == 0 {
		t.Fatalf("unexpected doctor report: %+v", rep)
	}
}

func TestCIParityEnv(t *testing.T) {
	t.Parallel()

	t.Run("injects_from_git_branch_and_defaults_base_main", func(t *testing.T) {
		t.Parallel()
		repo := createCompliantChildRepo(t)
		cmd := exec.Command("git", "checkout", "-q", "-b", "release/1.2")
		cmd.Dir = repo
		cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git checkout release/1.2: %v\n%s", err, string(out))
		}

		env := ciParityEnv(context.Background(), repo, []string{"PATH=/usr/bin:/bin"}, "origin/main", "HEAD")
		headVal, okHead := envLookup(env, "GITHUB_HEAD_REF")
		baseVal, okBase := envLookup(env, "GITHUB_BASE_REF")
		if !okHead || headVal != "release/1.2" {
			t.Fatalf("GITHUB_HEAD_REF = %q (ok=%v), want %q", headVal, okHead, "release/1.2")
		}
		if !okBase || baseVal != "main" {
			t.Fatalf("GITHUB_BASE_REF = %q (ok=%v), want %q", baseVal, okBase, "main")
		}
	})

	t.Run("respects_explicit_head_and_preserves_existing_env", func(t *testing.T) {
		t.Parallel()
		repo := createCompliantChildRepo(t)

		envExplicit := ciParityEnv(context.Background(), repo, []string{"PATH=/usr/bin:/bin"}, "origin/release/1.2", "pr/wave-18")
		if v, _ := envLookup(envExplicit, "GITHUB_HEAD_REF"); v != "pr/wave-18" {
			t.Fatalf("explicit GITHUB_HEAD_REF = %q, want %q", v, "pr/wave-18")
		}
		if v, _ := envLookup(envExplicit, "GITHUB_BASE_REF"); v != "release/1.2" {
			t.Fatalf("normalized GITHUB_BASE_REF = %q, want %q", v, "release/1.2")
		}

		envExisting := ciParityEnv(context.Background(), repo, []string{
			"PATH=/usr/bin:/bin",
			"GITHUB_HEAD_REF=runner-head",
			"GITHUB_BASE_REF=runner-base",
		}, "origin/main", "HEAD")
		if v, _ := envLookup(envExisting, "GITHUB_HEAD_REF"); v != "runner-head" {
			t.Fatalf("pre-existing GITHUB_HEAD_REF overwritten: got %q, want %q", v, "runner-head")
		}
		if v, _ := envLookup(envExisting, "GITHUB_BASE_REF"); v != "runner-base" {
			t.Fatalf("pre-existing GITHUB_BASE_REF overwritten: got %q, want %q", v, "runner-base")
		}
	})

	t.Run("run_ci_propagates_simulated_github_refs_to_make_test", func(t *testing.T) {
		t.Parallel()
		repo := createCompliantChildRepo(t)
		cmd := exec.Command("git", "checkout", "-q", "-b", "release/1.2")
		cmd.Dir = repo
		cmd.Env = append(os.Environ(), "GIT_CONFIG_GLOBAL=/dev/null", "GIT_CONFIG_NOSYSTEM=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git checkout release/1.2: %v\n%s", err, string(out))
		}

		binDir := t.TempDir()
		capturePath := filepath.Join(t.TempDir(), "make-test-env.txt")
		makeScript := "#!/bin/sh\nif [ \"$1\" = \"test\" ]; then\n  printf 'HEAD=%s\\nBASE=%s\\n' \"$GITHUB_HEAD_REF\" \"$GITHUB_BASE_REF\" > " + capturePath + "\nfi\nexit 0\n"
		if err := os.WriteFile(filepath.Join(binDir, "make"), []byte(makeScript), 0o755); err != nil {
			t.Fatalf("write make stub: %v", err)
		}
		makeStubBin(t, binDir, "actionlint")
		makeStubBin(t, binDir, "zizmor")

		rep, err := RunCI(context.Background(), CIOptions{
			RepoDir:    repo,
			Base:       "main",
			Head:       "HEAD",
			JSONOutput: true,
			Env:        []string{"PATH=" + binDir + ":/usr/bin:/bin"},
			IsTTY:      func() bool { return false },
		})
		if err != nil {
			t.Fatalf("RunCI failed: %v", err)
		}
		if !rep.OK {
			t.Fatalf("expected RunCI OK, got %+v", rep)
		}
		raw, err := os.ReadFile(capturePath)
		if err != nil {
			t.Fatalf("read captured make test env: %v", err)
		}
		got := strings.TrimSpace(string(raw))
		want := "HEAD=release/1.2\nBASE=main"
		if got != want {
			t.Fatalf("make test env = %q, want %q", got, want)
		}
	})
}
