package gitx

import (
	"context"
	"errors"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestGitRunnerRunAndErrorHandling(t *testing.T) {
	dir := t.TempDir()
	r := NewGitRunner(dir)
	if r.Dir != dir || r.Timeout <= 0 || r.WaitDelay <= 0 {
		t.Fatalf("unexpected GitRunner defaults: %+v", r)
	}

	ctx := context.Background()
	out, err := r.Run(ctx, "init")
	if err != nil {
		t.Fatalf("git init failed: %v (out=%s)", err, out)
	}

	// Non-zero exit must return *GitError with Unwrap and non-empty message.
	_, err = r.Run(ctx, "rev-parse", "--verify", "refs/heads/does-not-exist")
	if err == nil {
		t.Fatal("expected error for missing ref")
	}
	var ge *GitError
	if !errors.As(err, &ge) {
		t.Fatalf("expected *GitError, got %T: %v", err, err)
	}
	if ge.ExitCode == 0 || ge.Unwrap() == nil || !strings.Contains(ge.Error(), "git rev-parse") {
		t.Fatalf("unexpected GitError fields: code=%d msg=%q unwrap=%v", ge.ExitCode, ge.Error(), ge.Unwrap())
	}

	// Nil GitError safety.
	var nilGE *GitError
	if nilGE.Error() != "" || nilGE.Unwrap() != nil {
		t.Fatal("nil *GitError must return empty string and nil unwrap")
	}

	// IsGitMissing positive & negative controls.
	if !IsGitMissing(exec.ErrNotFound) {
		t.Fatal("expected IsGitMissing(exec.ErrNotFound) == true")
	}
	if IsGitMissing(errors.New("other error")) {
		t.Fatal("expected IsGitMissing(other) == false")
	}

	// Cancelled context must fail deterministically without hanging.
	cancelCtx, cancel := context.WithCancel(ctx)
	cancel()
	r.Timeout = 2 * time.Second
	if _, err := r.Run(cancelCtx, "status"); err == nil {
		t.Fatal("expected cancelled context to fail")
	}
}
