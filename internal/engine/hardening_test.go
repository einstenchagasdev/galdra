// Adversarial tests for os.OpenRoot symlink confinement, two-pass atomic preflight, and pure Diff.
package engine

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/brontesiastudio/galdra/internal/interpreter"
)

func TestInitBlocksSymlinkEscapeViaOpenRoot(t *testing.T) {
	outside := t.TempDir()
	workspace := t.TempDir()

	// Plant a malicious symlink inside workspace pointing outside.
	if err := os.Symlink(outside, filepath.Join(workspace, "recognition")); err != nil {
		t.Fatal(err)
	}

	plan := &interpreter.ResolvedPlan{
		ScriptName: "rec",
		Nodes: []interpreter.ResolvedNode{
			{Name: "recognition", RelPath: "recognition", Kind: "pure_container"},
			{Name: "inf", RelPath: "recognition/inf", Kind: "vault"},
		},
	}

	if _, err := Init(workspace, plan); !errors.Is(err, ErrSymlinkEscape) {
		t.Fatalf("expected ErrSymlinkEscape, got %v", err)
	}
	// Prove zero directories leaked into outside!
	if _, err := os.Stat(filepath.Join(outside, "inf")); !os.IsNotExist(err) {
		t.Fatalf("symlink escape leaked directory into outside: %v", err)
	}
}

func TestInitTwoPassAtomicPreflightLeavesZeroPartialDirs(t *testing.T) {
	workspace := t.TempDir()
	// Plant a regular file blocking the 3rd node so preflight must fail before creating nodes 1 & 2.
	if err := os.WriteFile(filepath.Join(workspace, "engagement"), []byte("blocker"), 0o644); err != nil {
		t.Fatal(err)
	}

	plan := &interpreter.ResolvedPlan{
		ScriptName: "full",
		Nodes: []interpreter.ResolvedNode{
			{Name: "recognition", RelPath: "recognition", Kind: "pure_container"},
			{Name: "hierarchy", RelPath: "hierarchy", Kind: "pure_container"},
			{Name: "engagement", RelPath: "engagement", Kind: "pure_container"},
		},
	}

	if _, err := Init(workspace, plan); err == nil {
		t.Fatalf("expected ENOTDIR error on regular-file conflict, got nil")
	}
	// Prove nodes 1 & 2 were NOT partially created!
	for _, p := range []string{"recognition", "hierarchy"} {
		if _, err := os.Stat(filepath.Join(workspace, p)); !os.IsNotExist(err) {
			t.Fatalf("atomic preflight violated: partial directory %q was created", p)
		}
	}
}

func TestDiffPureReadOnlyDoesNotTouchDisk(t *testing.T) {
	workspace := filepath.Join(t.TempDir(), "nonexistent-yet")
	plan := &interpreter.ResolvedPlan{
		ScriptName: "rec",
		Nodes: []interpreter.ResolvedNode{
			{Name: "recognition", RelPath: "recognition", Kind: "pure_container"},
			{Name: "inf", RelPath: "recognition/inf", Kind: "vault"},
		},
	}
	diff, err := Diff(workspace, plan)
	if err != nil {
		t.Fatalf("Diff failed: %v", err)
	}
	if len(diff.Missing) != 2 || len(diff.Existing) != 0 {
		t.Fatalf("unexpected diff: %+v", diff)
	}
	if _, err := os.Stat(workspace); !os.IsNotExist(err) {
		t.Fatalf("Diff mutated disk: %s exists", workspace)
	}
}
