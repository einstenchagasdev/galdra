package guard

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/brontesiastudio/galdra/internal/diag"
)

func TestAntiDilutionNeymanPearsonMatrix(t *testing.T) {
	leanCases := []struct {
		name      string
		diff      string
		wantBlock bool
	}{
		{"TP_sorry", "+  sorry\n", true},
		{"TP_admit", "+  admit\n", true},
		{"TP_axiom", "+axiom cheat : False\n", true},
		{"TN_line_comment", "+-- never use sorry, admit, or axiom here\n", false},
		{"TN_inline_block_comment", "+/- sorry -/ theorem ok : True := trivial\n", false},
		{"TN_identifier_substr", "+theorem no_admit_needed : True := trivial\n+def axiom_count := 0\n", false},
	}
	for _, tc := range leanCases {
		got := len(scanLeanProofBypass("staged", "proofs/T.lean", tc.diff)) > 0
		if got != tc.wantBlock {
			t.Errorf("lean[%s]: blocked=%v, want %v", tc.name, got, tc.wantBlock)
		}
	}

	bypassCases := []struct {
		name      string
		path      string
		diff      string
		wantBlock bool
	}{
		{"TP_workflow_continue_on_error", ".github/workflows/ci.yml", "+      continue-on-error: true\n", true},
		{"TP_hook_no_verify", ".githooks/pre-commit", "+git commit --no-verify\n", true},
		{"TP_script_proceed_anyway", "scripts/install.sh", "+galdra ci --proceed-anyway\n", true},
		{"TP_go_unproved", "internal/cli/run.go", "+flag := \"--unproved\"\n", true},
		{"TP_go_nolint", "internal/cli/run.go", "+x := 1 //nolint:errcheck\n", true},
		{"TN_workflow_false", ".github/workflows/ci.yml", "+      continue-on-error: false\n", false},
		{"TN_workflow_comment", ".github/workflows/ci.yml", "+      # never set continue-on-error: true\n", false},
		{"TN_go_comment", "internal/cli/run.go", "+// Do not pass --no-verify or --unproved\n", false},
		{"TN_go_cli_flag_def", "internal/cli/cli.go", "+case arg == \"--proceed-anyway\":\n", false},
		{"TN_test_script_excluded", "scripts/test-adversarial-docker.sh", "+git commit --no-verify -m fixture\n", false},
		{"TN_test_go_excluded", "internal/guard/antidilution_test.go", "+//nolint\n", false},
		{"TN_self_file_excluded", "internal/guard/antidilution.go", "+//nolint --no-verify\n", false},
	}
	for _, tc := range bypassCases {
		got := isBypassTarget(tc.path) && len(scanBypassInjection("staged", tc.path, tc.diff)) > 0
		if got != tc.wantBlock {
			t.Errorf("bypass[%s]: blocked=%v, want %v", tc.name, got, tc.wantBlock)
		}
	}

	testDelCases := []struct {
		name        string
		diff        string
		globalAdded map[string]int
		wantBlock   bool
	}{
		{"TP_silent_delete", "-func TestCritical(t *testing.T) {\n", nil, true},
		{"TP_commented_out", "-func TestCritical(t *testing.T) {\n+// func TestCritical(t *testing.T) {\n", nil, true},
		{"TP_rename_plus_delete", "-func TestA(t *testing.T) {\n-func TestB(t *testing.T) {\n+func TestA2(t *testing.T) {\n", nil, true},
		{"TN_signature_edit", "-func TestCritical(t *testing.T) {\n+func TestCritical(t *testing.T) { // edited\n", nil, false},
		{"TN_in_file_rename", "-func TestOld(t *testing.T) {\n+func TestNew(t *testing.T) {\n", nil, false},
		{"TN_cross_file_move", "-func TestMoved(t *testing.T) {\n", map[string]int{"TestMoved": 1}, false},
		{"TN_helper_deleted", "-func helperSetup(t *testing.T) {\n", nil, false},
	}
	for _, tc := range testDelCases {
		got := len(scanSilentTestDeletion("staged", "internal/x/x_test.go", tc.diff, tc.globalAdded)) > 0
		if got != tc.wantBlock {
			t.Errorf("testdel[%s]: blocked=%v, want %v", tc.name, got, tc.wantBlock)
		}
	}
}

func TestOPSECAndAntiDilutionIntegrationStaged(t *testing.T) {
	dir := t.TempDir()
	runGit := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v failed: %v\n%s", args, err, string(out))
		}
	}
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

	runGit("init", "-b", "main")
	runGit("config", "user.name", "test")
	runGit("config", "user.email", "test@users.noreply.github.com")
	write(".gitignore", "/personal-features/\n")
	write("proofs/Core.lean", "theorem ok : True := trivial\n")
	write("pkg/foo_test.go", "package pkg\nimport \"testing\"\nfunc TestKeep(t *testing.T) {}\n")
	runGit("add", ".")
	runGit("-c", "commit.gpgsign=false", "commit", "-m", "init")

	write("personal-features/secret.md", "private roadmap\n")
	runGit("add", "-f", "personal-features/secret.md")
	rep, err := Check(context.Background(), CheckOptions{RepoDir: dir, Staged: true})
	if err != nil {
		t.Fatalf("Check failed: %v", err)
	}
	if rep.OK || len(rep.Violations) == 0 || rep.Violations[0].Reason != diag.ReasonOPSECLeak {
		t.Fatalf("expected OPSEC leak block, got %+v", rep)
	}
	runGit("reset", "--hard", "HEAD")

	write("proofs/Core.lean", "theorem ok : True := by\n  sorry\n")
	write("pkg/foo_test.go", "package pkg\n")
	runGit("add", "proofs/Core.lean", "pkg/foo_test.go")
	rep2, err := Check(context.Background(), CheckOptions{RepoDir: dir, Staged: true})
	if err != nil {
		t.Fatalf("Check failed: %v", err)
	}
	if rep2.OK || len(rep2.Violations) < 2 {
		t.Fatalf("expected >=2 anti-dilution violations, got %+v", rep2)
	}
	for _, v := range rep2.Violations {
		if v.Reason != diag.ReasonAntiDilution || v.Rule != "guard.anti_dilution" {
			t.Fatalf("unexpected violation: %+v", v)
		}
	}
}

func TestPairedDeletedModuleExemptsRetiredTestFile(t *testing.T) {
	// Deleting foo_test.go alongside foo.go is legitimate dead-module retirement,
	// whereas deleting TestFoo inside a surviving test file remains blocked.
	rem, add := extractTestFuncDeltas("-func TestSurviving(t *testing.T) {\n")
	if len(rem) != 1 || len(add) != 0 {
		t.Fatalf("expected 1 removed test, got rem=%v add=%v", rem, add)
	}
	if vs := scanSilentTestDeletion("staged", "internal/guard/surviving_test.go", "-func TestSurviving(t *testing.T) {\n", map[string]int{}); len(vs) == 0 {
		t.Fatal("expected surviving test deletion to be blocked")
	}
}

func TestSovereignKeyOPSECQuarantineAndLeakDetection(t *testing.T) {
	dir := t.TempDir()
	runGit := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = dir
		cmd.Env = append(os.Environ(),
			"GIT_AUTHOR_NAME=Tester", "GIT_AUTHOR_EMAIL=test@example.com",
			"GIT_COMMITTER_NAME=Tester", "GIT_COMMITTER_EMAIL=test@example.com",
		)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v failed: %v\n%s", args, err, string(out))
		}
	}
	write := func(rel, content string, mode os.FileMode) {
		t.Helper()
		full := filepath.Join(dir, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), mode); err != nil {
			t.Fatal(err)
		}
	}
	runGit("init", "-b", "main")
	write("README.md", "# Repo\n", 0o644)
	runGit("add", "README.md")
	runGit("commit", "-m", "init")

	const gitSec = "secret-git-rel-98a71b"
	const outSec = "secret-out-mcp-44d29c"
	write(".galdra/sovereign-keys.local", "git_release_key="+gitSec+"\noutbound_action_key="+outSec+"\n", 0o600)

	runGit("add", "-f", ".galdra/sovereign-keys.local")
	rep1, err := Check(context.Background(), CheckOptions{RepoDir: dir, Staged: true})
	if err != nil || rep1.OK || len(rep1.Violations) == 0 || rep1.Violations[0].Reason != diag.ReasonOPSECLeak {
		t.Fatalf("expected OPSEC block on staged sovereign-keys.local, got err=%v rep=%+v", err, rep1)
	}
	runGit("reset", "--hard", "HEAD")
	write(".galdra/sovereign-keys.local", "git_release_key="+gitSec+"\noutbound_action_key="+outSec+"\n", 0o600)

	write("docs/leaked.md", "# Notes\n\nAccidentally pasted "+outSec+" here.\n", 0o644)
	runGit("add", "docs/leaked.md")
	rep2, err := Check(context.Background(), CheckOptions{RepoDir: dir, Staged: true})
	if err != nil || rep2.OK || len(rep2.Violations) == 0 || rep2.Violations[0].Reason != diag.ReasonOPSECLeak {
		t.Fatalf("expected OPSEC block on echoed local key, got err=%v rep=%+v", err, rep2)
	}
	if strings.Contains(rep2.Violations[0].Message, outSec) {
		t.Fatalf("OPSEC violation must redact secret value, got %q", rep2.Violations[0].Message)
	}
}
