package gitx

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

const (
	defaultGitTimeout   = 30 * time.Second
	defaultGitWaitDelay = 5 * time.Second
)

// GitRunner executes read-only git commands with deterministic locale, lockless
// inspection, and bounded subprocess lifetimes.
type GitRunner struct {
	Dir       string
	Timeout   time.Duration
	WaitDelay time.Duration
	Env       []string
}

// GitError captures a failed git subprocess invocation.
type GitError struct {
	Args     []string
	ExitCode int
	Stderr   string
	Err      error
}

func (e *GitError) Error() string {
	if e == nil {
		return ""
	}
	msg := strings.TrimSpace(e.Stderr)
	if msg != "" {
		return fmt.Sprintf("git %s failed (exit %d): %s", strings.Join(e.Args, " "), e.ExitCode, msg)
	}
	return fmt.Sprintf("git %s failed: %v", strings.Join(e.Args, " "), e.Err)
}

func (e *GitError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}

// NewGitRunner returns a GitRunner rooted at dir with hardened defaults.
func NewGitRunner(dir string) *GitRunner {
	return &GitRunner{
		Dir:       dir,
		Timeout:   defaultGitTimeout,
		WaitDelay: defaultGitWaitDelay,
	}
}

// IsGitMissing reports whether err indicates that the git binary is unavailable.
func IsGitMissing(err error) bool {
	return errors.Is(err, exec.ErrNotFound)
}

// Run executes git with hardened read-only flags and returns stdout.
func (r *GitRunner) Run(ctx context.Context, args ...string) (string, error) {
	gitPath, err := exec.LookPath("git")
	if err != nil {
		return "", err
	}

	timeout := r.Timeout
	if timeout <= 0 {
		timeout = defaultGitTimeout
	}
	waitDelay := r.WaitDelay
	if waitDelay <= 0 {
		waitDelay = defaultGitWaitDelay
	}

	runCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	fullArgs := make([]string, 0, len(args)+4)
	fullArgs = append(fullArgs,
		"--no-optional-locks",
		"--no-advice",
		"-c", "core.quotepath=false",
	)
	fullArgs = append(fullArgs, args...)

	cmd := exec.CommandContext(runCtx, gitPath, fullArgs...)
	cmd.Dir = r.Dir
	cmd.WaitDelay = waitDelay

	env := append([]string{}, os.Environ()...)
	env = append(env, "LC_ALL=C", "GIT_OPTIONAL_LOCKS=0")
	if len(r.Env) > 0 {
		env = append(env, r.Env...)
	}
	cmd.Env = env

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		exitCode := 1
		var exitErr *exec.ExitError
		if errors.As(err, &exitErr) {
			exitCode = exitErr.ExitCode()
		}
		return stdout.String(), &GitError{
			Args:     args,
			ExitCode: exitCode,
			Stderr:   stderr.String(),
			Err:      err,
		}
	}
	return stdout.String(), nil
}
