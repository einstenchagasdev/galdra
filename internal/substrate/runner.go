package substrate

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/brontesiastudio/galdra/internal/diag"
	"github.com/brontesiastudio/galdra/internal/gitx"
)

const (
	defaultRunTimeout   = 5 * time.Minute
	defaultRunWaitDelay = 5 * time.Second
	maxOutputBytes      = 1 << 20 // 1 MiB bounded capture
)

// Runner executes leaf substrate binaries with bounded output buffers and
// deterministic timeout/WaitDelay semantics.
type Runner struct {
	Dir       string
	Env       []string
	Timeout   time.Duration
	WaitDelay time.Duration
}

// RunResult captures the result of a leaf substrate execution.
type RunResult struct {
	ExitCode int
	Stdout   string
	Stderr   string
	Duration time.Duration
}

// ToolStatus describes availability of a single leaf substrate binary on PATH.
type ToolStatus struct {
	Name      string `json:"name"`
	Available bool   `json:"available"`
	Path      string `json:"path,omitempty"`
}

// DoctorReport is the structured output of `galdra doctor`.
type DoctorReport struct {
	OK                   bool         `json:"ok"`
	Command              string       `json:"command"`
	HooksPath            string       `json:"hooks_path,omitempty"`
	UserName             string       `json:"user_name,omitempty"`
	UserEmail            string       `json:"user_email,omitempty"`
	GPGFormat            string       `json:"gpg_format,omitempty"`
	CommitGPGSign        string       `json:"commit_gpgsign,omitempty"`
	SigningKeyConfigured bool         `json:"signing_key_configured"`
	Tools                []ToolStatus `json:"tools"`
}

var doctorTools = []string{"go", "make", "git", "gh", "actionlint", "zizmor", "docker"}

// NewRunner creates a Runner rooted at dir.
func NewRunner(dir string, env []string) *Runner {
	return &Runner{
		Dir:       dir,
		Env:       env,
		Timeout:   defaultRunTimeout,
		WaitDelay: defaultRunWaitDelay,
	}
}

// LookPath resolves bin using r.Env's PATH when provided, or the process PATH.
func (r *Runner) LookPath(bin string) (string, error) {
	if customPath, ok := envLookup(r.Env, "PATH"); ok {
		for _, dir := range filepath.SplitList(customPath) {
			if dir == "" {
				continue
			}
			cand := filepath.Join(dir, bin)
			info, err := os.Stat(cand)
			if err == nil && !info.IsDir() && info.Mode()&0o111 != 0 {
				return cand, nil
			}
		}
		return "", exec.ErrNotFound
	}
	return exec.LookPath(bin)
}

// Run executes bin with args and captures bounded stdout/stderr.
func (r *Runner) Run(ctx context.Context, command, bin string, args ...string) (RunResult, error) {
	binPath, err := r.LookPath(bin)
	if err != nil {
		return RunResult{}, diag.Runtime(command, diag.ReasonSubstrateMissing, fmt.Sprintf("required substrate %q not found in PATH", bin))
	}

	timeout := r.Timeout
	if timeout <= 0 {
		timeout = defaultRunTimeout
	}
	waitDelay := r.WaitDelay
	if waitDelay <= 0 {
		waitDelay = defaultRunWaitDelay
	}

	runCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	cmd := exec.CommandContext(runCtx, binPath, args...)
	cmd.Dir = r.Dir
	cmd.WaitDelay = waitDelay
	if len(r.Env) > 0 {
		cmd.Env = append([]string{}, r.Env...)
	}

	var stdout, stderr limitedBuffer
	stdout.limit = maxOutputBytes
	stderr.limit = maxOutputBytes
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	start := time.Now()
	runErr := cmd.Run()
	dur := time.Since(start)

	res := RunResult{
		Stdout:   stdout.String(),
		Stderr:   stderr.String(),
		Duration: dur,
	}
	if runErr != nil {
		res.ExitCode = 1
		var exitErr *exec.ExitError
		if errors.As(runErr, &exitErr) {
			res.ExitCode = exitErr.ExitCode()
		}
		detail := strings.TrimSpace(res.Stderr)
		if detail == "" {
			detail = strings.TrimSpace(res.Stdout)
		}
		if detail == "" {
			detail = runErr.Error()
		}
		return res, diag.Runtime(command, diag.ReasonSubstrateFailed, fmt.Sprintf("%s %s failed (exit %d): %s", bin, strings.Join(args, " "), res.ExitCode, detail))
	}
	return res, nil
}

// Doctor inspects local Git identity/signing config and leaf substrate availability.
func Doctor(ctx context.Context, repoDir string, env []string) (*DoctorReport, error) {
	if repoDir == "" {
		wd, err := os.Getwd()
		if err != nil {
			return nil, diag.Runtime("doctor", diag.ReasonIO, fmt.Sprintf("resolve working directory: %v", err))
		}
		repoDir = wd
	}

	runner := NewRunner(repoDir, env)
	report := &DoctorReport{
		OK:      true,
		Command: "doctor",
		Tools:   make([]ToolStatus, 0, len(doctorTools)),
	}

	for _, tool := range doctorTools {
		p, err := runner.LookPath(tool)
		report.Tools = append(report.Tools, ToolStatus{
			Name:      tool,
			Available: err == nil,
			Path:      p,
		})
	}

	git := gitx.NewGitRunner(repoDir)
	if len(env) > 0 {
		git.Env = append([]string{}, env...)
	}
	getCfg := func(key string) string {
		val, err := git.Run(ctx, "config", "--get", key)
		if err != nil {
			return ""
		}
		return strings.TrimSpace(val)
	}
	report.HooksPath = getCfg("core.hooksPath")
	report.UserName = getCfg("user.name")
	report.UserEmail = getCfg("user.email")
	report.GPGFormat = getCfg("gpg.format")
	report.CommitGPGSign = getCfg("commit.gpgsign")
	report.SigningKeyConfigured = getCfg("user.signingkey") != ""

	return report, nil
}

func envLookup(env []string, key string) (string, bool) {
	prefix := key + "="
	for i := len(env) - 1; i >= 0; i-- {
		if strings.HasPrefix(env[i], prefix) {
			return strings.TrimPrefix(env[i], prefix), true
		}
	}
	return "", false
}

type limitedBuffer struct {
	buf   bytes.Buffer
	limit int
}

func (b *limitedBuffer) Write(p []byte) (int, error) {
	if b.limit <= 0 {
		return len(p), nil
	}
	rem := b.limit - b.buf.Len()
	if rem > 0 {
		if len(p) > rem {
			_, _ = b.buf.Write(p[:rem])
		} else {
			_, _ = b.buf.Write(p)
		}
	}
	return len(p), nil
}

func (b *limitedBuffer) String() string {
	return b.buf.String()
}
