package substrate

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/brontesiastudio/galdra/internal/diag"
	"github.com/brontesiastudio/galdra/internal/gitx"
	"github.com/brontesiastudio/galdra/internal/guard"
)

// StageResult records the outcome of a single orchestrated pipeline stage.
type StageResult struct {
	Name       string `json:"name"`
	Status     string `json:"status"`
	DurationMs int64  `json:"duration_ms"`
	Detail     string `json:"detail,omitempty"`
}

// CIOptions configures a `galdra ci` pipeline run.
type CIOptions struct {
	RepoDir       string
	Base          string
	Head          string
	Skip          []string
	ProceedAnyway bool
	JSONOutput    bool
	Env           []string
	Stdin         io.Reader
	PromptOut     io.Writer
	IsTTY         func() bool
}

// CIReport is the structured output of `galdra ci`.
type CIReport struct {
	OK            bool          `json:"ok"`
	Command       string        `json:"command"`
	Certified     bool          `json:"certified"`
	SkippedStages []string      `json:"skipped_stages"`
	Stages        []StageResult `json:"stages"`
}

// CDOptions configures a `galdra cd` strict pre-release run.
type CDOptions struct {
	RepoDir string
	Env     []string
}

// CDReport is the structured output of `galdra cd`.
type CDReport struct {
	OK        bool          `json:"ok"`
	Command   string        `json:"command"`
	Certified bool          `json:"certified"`
	BuildSHA  string        `json:"build_sha256,omitempty"`
	Stages    []StageResult `json:"stages"`
}

func defaultIsTTY() bool {
	info, err := os.Stdin.Stat()
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeCharDevice != 0
}

func isCIEnv(env []string) bool {
	if val, ok := envLookup(env, "CI"); ok {
		return strings.EqualFold(strings.TrimSpace(val), "true") || strings.TrimSpace(val) == "1"
	}
	val := strings.TrimSpace(os.Getenv("CI"))
	return strings.EqualFold(val, "true") || val == "1"
}

func normalizeBaseBranchRef(baseRef string) string {
	ref := strings.TrimSpace(baseRef)
	ref = strings.TrimPrefix(ref, "refs/remotes/origin/")
	ref = strings.TrimPrefix(ref, "refs/heads/")
	ref = strings.TrimPrefix(ref, "origin/")
	if ref == "" || ref == "HEAD" {
		return "main"
	}
	return ref
}

func resolveHeadBranchRef(ctx context.Context, repoDir, headRef string) string {
	ref := strings.TrimSpace(headRef)
	ref = strings.TrimPrefix(ref, "refs/heads/")
	if ref != "" && ref != "HEAD" && !strings.HasPrefix(ref, "origin/") {
		return ref
	}
	git := gitx.NewGitRunner(repoDir)
	out, err := git.Run(ctx, "symbolic-ref", "--short", "HEAD")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(out)
}

// ciParityEnv constructs the environment for `make test` so local `galdra ci`
// runs simulate GitHub Actions pull_request variables (GITHUB_HEAD_REF and
// GITHUB_BASE_REF) whenever they are not already set.
func ciParityEnv(ctx context.Context, repoDir string, baseEnv []string, baseRef, headRef string) []string {
	var env []string
	if len(baseEnv) > 0 {
		env = append([]string{}, baseEnv...)
	} else {
		env = os.Environ()
	}

	if _, hasHead := envLookup(env, "GITHUB_HEAD_REF"); !hasHead {
		if resolvedHead := resolveHeadBranchRef(ctx, repoDir, headRef); resolvedHead != "" {
			env = append(env, "GITHUB_HEAD_REF="+resolvedHead)
		}
	}

	if _, hasBase := envLookup(env, "GITHUB_BASE_REF"); !hasBase {
		env = append(env, "GITHUB_BASE_REF="+normalizeBaseBranchRef(baseRef))
	}

	return env
}

// RunCI executes the deterministic CI orchestration pipeline.
func RunCI(ctx context.Context, opts CIOptions) (*CIReport, error) {
	repoDir := opts.RepoDir
	if repoDir == "" {
		wd, err := os.Getwd()
		if err != nil {
			return nil, diag.Runtime("ci", diag.ReasonIO, fmt.Sprintf("resolve working directory: %v", err))
		}
		repoDir = wd
	}

	skipSet := make(map[string]bool, len(opts.Skip))
	for _, s := range opts.Skip {
		for _, part := range strings.Split(s, ",") {
			part = strings.TrimSpace(part)
			if part != "" {
				skipSet[part] = true
			}
		}
	}

	report := &CIReport{
		OK:            true,
		Command:       "ci",
		Certified:     true,
		SkippedStages: []string{},
		Stages:        []StageResult{},
	}

	runner := NewRunner(repoDir, opts.Env)
	isTTYFn := opts.IsTTY
	if isTTYFn == nil {
		isTTYFn = defaultIsTTY
	}

	markSkipped := func(name, detail string) {
		report.Certified = false
		report.SkippedStages = append(report.SkippedStages, name)
		report.Stages = append(report.Stages, StageResult{
			Name:   name,
			Status: "skipped",
			Detail: detail,
		})
	}

	handleMissing := func(stageName, toolName string) (bool, error) {
		if skipSet[stageName] || skipSet[toolName] {
			markSkipped(stageName, fmt.Sprintf("skipped via --skip (%s missing)", toolName))
			return true, nil
		}
		// Never prompt in CI=true, --json, or non-TTY.
		if opts.JSONOutput || isCIEnv(opts.Env) || !isTTYFn() {
			return false, diag.Runtime("ci", diag.ReasonSubstrateMissing, fmt.Sprintf("required substrate %q not found in PATH", toolName))
		}
		if opts.ProceedAnyway {
			markSkipped(stageName, fmt.Sprintf("skipped via --proceed-anyway (%s missing)", toolName))
			return true, nil
		}
		// Interactive fail-closed [y/N] prompt.
		in := opts.Stdin
		if in == nil {
			in = os.Stdin
		}
		if opts.PromptOut != nil {
			_, _ = fmt.Fprintf(opts.PromptOut, "Substrate %q is missing. Proceed uncertified? [y/N]: ", toolName)
		}
		scanner := bufio.NewScanner(in)
		if scanner.Scan() {
			ans := strings.TrimSpace(strings.ToLower(scanner.Text()))
			if ans == "y" || ans == "yes" {
				markSkipped(stageName, fmt.Sprintf("skipped interactively (%s missing)", toolName))
				return true, nil
			}
		}
		return false, diag.Runtime("ci", diag.ReasonSubstrateMissing, fmt.Sprintf("required substrate %q not found in PATH", toolName))
	}

	runExecStageWithRunner := func(stageRunner *Runner, stageName, bin string, args ...string) error {
		if skipSet[stageName] || skipSet[bin] {
			markSkipped(stageName, "skipped via --skip")
			return nil
		}
		if _, err := stageRunner.LookPath(bin); err != nil {
			skipped, hErr := handleMissing(stageName, bin)
			if hErr != nil {
				return hErr
			}
			if skipped {
				return nil
			}
		}
		start := time.Now()
		_, err := stageRunner.Run(ctx, "ci", bin, args...)
		dur := time.Since(start).Milliseconds()
		if err != nil {
			return err
		}
		report.Stages = append(report.Stages, StageResult{
			Name:       stageName,
			Status:     "pass",
			DurationMs: dur,
		})
		return nil
	}

	runExecStage := func(stageName, bin string, args ...string) error {
		return runExecStageWithRunner(runner, stageName, bin, args...)
	}

	// Stage 1: leaf make targets (test, build; plus fmt/vet if present in Makefile).
	makefilePath := filepath.Join(repoDir, "Makefile")
	if MakefileHasTarget(makefilePath, "fmt") {
		if err := runExecStage("make-fmt", "make", "fmt"); err != nil {
			return nil, err
		}
	}
	if MakefileHasTarget(makefilePath, "vet") {
		if err := runExecStage("make-vet", "make", "vet"); err != nil {
			return nil, err
		}
	}
	testRunner := NewRunner(repoDir, ciParityEnv(ctx, repoDir, opts.Env, opts.Base, opts.Head))
	if err := runExecStageWithRunner(testRunner, "make-test", "make", "test"); err != nil {
		return nil, err
	}
	if err := runExecStage("make-build", "make", "build"); err != nil {
		return nil, err
	}

	// Stage 2: galdra audit .
	if skipSet["audit"] {
		markSkipped("audit", "skipped via --skip")
	} else {
		start := time.Now()
		auditRep, err := Audit(ctx, repoDir, "auto")
		dur := time.Since(start).Milliseconds()
		if err != nil {
			return nil, err
		}
		if !auditRep.OK {
			reason := diag.ReasonTopologyMismatch
			if len(auditRep.Violations) > 0 && auditRep.Violations[0].Reason != "" {
				reason = auditRep.Violations[0].Reason
			}
			return nil, diag.Contract("ci", reason, auditRep.Violations[0].Message)
		}
		report.Stages = append(report.Stages, StageResult{
			Name:       "audit",
			Status:     "pass",
			DurationMs: dur,
		})
	}

	// Stage 3: galdra dag check
	if skipSet["dag-check"] || skipSet["dag"] {
		markSkipped("dag-check", "skipped via --skip")
	} else {
		start := time.Now()
		dagRep, err := guard.Check(ctx, guard.CheckOptions{
			RepoDir: repoDir,
			Base:    opts.Base,
			Head:    opts.Head,
		})
		dur := time.Since(start).Milliseconds()
		if err != nil {
			return nil, err
		}
		if !dagRep.OK {
			reason := diag.ReasonDAGImmutability
			if len(dagRep.Violations) > 0 && dagRep.Violations[0].Reason != "" {
				reason = dagRep.Violations[0].Reason
			}
			return nil, diag.Contract("ci", reason, dagRep.Violations[0].Message)
		}
		report.Stages = append(report.Stages, StageResult{
			Name:       "dag-check",
			Status:     "pass",
			DurationMs: dur,
		})
	}

	// Stage 4: actionlint
	if err := runExecStage("actionlint", "actionlint"); err != nil {
		return nil, err
	}

	// Stage 5: zizmor --offline --persona=regular .github/workflows
	if err := runExecStage("zizmor", "zizmor", "--offline", "--persona=regular", ".github/workflows"); err != nil {
		return nil, err
	}

	return report, nil
}

// RunCD executes strict pre-release verification with zero skip overrides.
func RunCD(ctx context.Context, opts CDOptions) (*CDReport, error) {
	repoDir := opts.RepoDir
	if repoDir == "" {
		wd, err := os.Getwd()
		if err != nil {
			return nil, diag.Runtime("cd", diag.ReasonIO, fmt.Sprintf("resolve working directory: %v", err))
		}
		repoDir = wd
	}

	runner := NewRunner(repoDir, opts.Env)
	report := &CDReport{
		OK:        true,
		Command:   "cd",
		Certified: true,
		Stages:    []StageResult{},
	}

	runStage := func(name, bin string, args ...string) error {
		start := time.Now()
		_, err := runner.Run(ctx, "cd", bin, args...)
		if err != nil {
			return err
		}
		report.Stages = append(report.Stages, StageResult{
			Name:       name,
			Status:     "pass",
			DurationMs: time.Since(start).Milliseconds(),
		})
		return nil
	}

	// 1. Strict pedantic zizmor audit.
	if err := runStage("zizmor-pedantic", "zizmor", "--persona=pedantic", "--no-ignores", ".github/workflows"); err != nil {
		return nil, err
	}

	// 2. Leaf make dist.
	if err := runStage("make-dist", "make", "dist"); err != nil {
		return nil, err
	}

	// 3. Reproducible double-build SHA-256 comparison.
	tmpDir, err := os.MkdirTemp("", "galdra-cd-repro-*")
	if err != nil {
		return nil, diag.Runtime("cd", diag.ReasonIO, fmt.Sprintf("create temp dir: %v", err))
	}
	defer os.RemoveAll(tmpDir)

	startRepro := time.Now()
	bin1 := filepath.Join(tmpDir, "galdra-1")
	bin2 := filepath.Join(tmpDir, "galdra-2")
	reproEnv := append([]string{}, opts.Env...)
	if len(reproEnv) == 0 {
		reproEnv = os.Environ()
	}
	reproEnv = append(reproEnv, "CGO_ENABLED=0")
	reproRunner := NewRunner(repoDir, reproEnv)
	if _, err := reproRunner.Run(ctx, "cd", "go", "build", "-trimpath", "-o", bin1, "./cmd/galdra"); err != nil {
		return nil, err
	}
	if _, err := reproRunner.Run(ctx, "cd", "go", "build", "-trimpath", "-o", bin2, "./cmd/galdra"); err != nil {
		return nil, err
	}
	sha1, err := fileSHA256(bin1)
	if err != nil {
		return nil, diag.Runtime("cd", diag.ReasonIO, err.Error())
	}
	sha2, err := fileSHA256(bin2)
	if err != nil {
		return nil, diag.Runtime("cd", diag.ReasonIO, err.Error())
	}
	if sha1 != sha2 {
		return nil, diag.Runtime("cd", diag.ReasonSubstrateFailed, fmt.Sprintf("non-reproducible build: %s != %s", sha1, sha2))
	}
	report.BuildSHA = sha1
	report.Stages = append(report.Stages, StageResult{
		Name:       "reproducible-build",
		Status:     "pass",
		DurationMs: time.Since(startRepro).Milliseconds(),
	})

	// 4. Clean-room debian:trixie-slim validation when scripts/install.sh is present.
	if pathExists(filepath.Join(repoDir, "scripts", "install.sh")) {
		if err := runStage("docker-cleanroom", "docker", "run", "--rm", "-v", repoDir+":/workspace:ro", "debian:trixie-slim", "bash", "-c", "bash /workspace/scripts/install.sh --from-dir /workspace/dist && bash /workspace/scripts/install.sh --from-dir /workspace/dist && bash /workspace/scripts/install.sh --uninstall"); err != nil {
			return nil, err
		}
	}

	return report, nil
}

func fileSHA256(path string) (string, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:]), nil
}
