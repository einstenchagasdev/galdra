package substrate

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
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
	writeFile(t, repo, "ARCHITECTURE.md", `# Child Architecture

Overview.

<!-- meta:start -->
`+"```yaml"+`
id: child-arch
title: Child Architecture
node_type: hub
layer: infometria
mutability: living
domain: child
created_at_utc: "2026-01-01T00:00:00Z"
status: active
`+"```"+`
<!-- meta:end -->
`)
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
