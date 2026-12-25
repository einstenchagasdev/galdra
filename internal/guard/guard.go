package guard

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/brontesiastudio/galdra/internal/diag"
	"github.com/brontesiastudio/galdra/internal/gitx"
)

var (
	stageLeakRe   = regexp.MustCompile(`(?:refs/tags/stage/|['"]?stage/\*|['"]?stage/[A-Za-z0-9_.*-]+)`)
	fourPartRe    = regexp.MustCompile(`(?:^|[^0-9.])v?[0-9]+\.[0-9]+\.[0-9]+\.[0-9]+(?:$|[^0-9.])`)
	mdFourPartRe  = regexp.MustCompile(`(?i)(?:version\s*[:=]\s*["']?v?[0-9]+\.[0-9]+\.[0-9]+\.[0-9]+|^\s*#{1,6}\s+\[?v?[0-9]+\.[0-9]+\.[0-9]+\.[0-9]+\]?|(?:^|[^a-zA-Z0-9._/` + "`" + `])v[0-9]+\.[0-9]+\.[0-9]+\.[0-9]+(?:$|[^0-9.]))`)
	ipv4ContextRe = regexp.MustCompile(`(?:https?://|@|\b127\.0\.0\.1\b|\b0\.0\.0\.0\b)`)
	inlineCodeRe  = regexp.MustCompile("`[^`]*`")
)

// CheckOptions configures a Forest Ranger DAG check run.
type CheckOptions struct {
	RepoDir string
	Staged  bool
	Base    string
	Head    string
}

// Violation describes a single deterministic policy failure.
type Violation struct {
	Rule    string `json:"rule"`
	Reason  string `json:"reason,omitempty"`
	Path    string `json:"path,omitempty"`
	Message string `json:"message"`
}

// CheckReport is the structured result of a DAG check.
type CheckReport struct {
	OK         bool        `json:"ok"`
	Mode       string      `json:"mode"`
	Violations []Violation `json:"violations,omitempty"`
}

type diffEntry struct {
	Status    string
	PriorPath string
	NewPath   string
}

func parseNameStatusZ(raw string) []diffEntry {
	if raw == "" {
		return nil
	}
	tokens := strings.Split(raw, "\x00")
	var out []diffEntry
	for i := 0; i < len(tokens); {
		status := tokens[i]
		if status == "" {
			i++
			continue
		}
		code := status[0]
		switch code {
		case 'R', 'C':
			if i+2 < len(tokens) {
				out = append(out, diffEntry{
					Status:    status,
					PriorPath: tokens[i+1],
					NewPath:   tokens[i+2],
				})
				i += 3
				continue
			}
			i++
		default:
			if i+1 < len(tokens) {
				out = append(out, diffEntry{
					Status:    status,
					PriorPath: tokens[i+1],
					NewPath:   tokens[i+1],
				})
				i += 2
				continue
			}
			i++
		}
	}
	return out
}

// Check runs the Forest Ranger DAG immutability, Critic Verdict Log append-only,
// release/* hotfix ancestry, and public manifest leak checks.
func Check(ctx context.Context, opts CheckOptions) (*CheckReport, error) {
	repoDir := opts.RepoDir
	if repoDir == "" {
		wd, err := os.Getwd()
		if err != nil {
			return nil, diag.Runtime("dag check", diag.ReasonIO, fmt.Sprintf("resolve working directory: %v", err))
		}
		repoDir = wd
	}

	mode := "default"
	if opts.Staged {
		mode = "staged"
	} else if opts.Base != "" || opts.Head != "" {
		mode = "range"
	}

	report := &CheckReport{
		OK:   true,
		Mode: mode,
	}

	git := gitx.NewGitRunner(repoDir)
	_, headErr := git.Run(ctx, "rev-parse", "--verify", "HEAD")
	if gitx.IsGitMissing(headErr) {
		return nil, diag.Runtime("dag check", diag.ReasonSubstrateMissing, "git executable not found in PATH")
	}
	hasHead := headErr == nil

	checkScope := func(label, priorRef, newRef string, diffArgs ...string) error {
		args := append([]string{"diff", "-M", "--name-status", "-z"}, diffArgs...)
		out, err := git.Run(ctx, args...)
		if err != nil {
			return diag.Runtime("dag check", diag.ReasonSubstrateFailed, fmt.Sprintf("git diff (%s): %v", label, err))
		}
		entries := parseNameStatusZ(out)
		if label != "working-tree" {
			report.Violations = append(report.Violations, evaluateBoundsViolations(ctx, git, label, priorRef, newRef, diffArgs)...)
			report.Violations = append(report.Violations, checkMonotonicFileSizeRatchet(ctx, git, repoDir, label, priorRef, newRef, entries)...)
			report.Violations = append(report.Violations, checkAntiDilution(ctx, git, label, entries, diffArgs)...)
			if curBr, brErr := git.Run(ctx, "symbolic-ref", "--short", "HEAD"); brErr == nil {
				br := strings.TrimSpace(curBr)
				report.Violations = append(report.Violations, checkSubbranchOperationPurity(ctx, git, br, label, newRef, entries)...)
				if _, op, _, isSub := ParseSubbranch(br); isSub && op == "c" {
					for _, e := range entries {
						if strings.HasPrefix(e.Status, "M") && strings.HasSuffix(e.NewPath, ".go") && !strings.HasSuffix(e.NewPath, "_test.go") {
							oldSrc, errOld := git.Run(ctx, "show", fmt.Sprintf("%s:%s", priorRef, e.PriorPath))
							newSrc, errNew := readTargetContent(ctx, git, repoDir, newRef, e.NewPath)
							if errOld == nil && errNew == nil {
								report.Violations = append(report.Violations, VerifyPatchSurfaceConservation(oldSrc, newSrc, e.NewPath)...)
							}
						}
					}
				}
			}
			var allowedUnion, touchedNonDel []string
			for _, e := range entries {
				if strings.HasPrefix(e.Status, "D") {
					continue
				}
				touchedNonDel = append(touchedNonDel, e.NewPath)
				if strings.HasPrefix(e.NewPath, "stg-prx-graphs/") && strings.HasSuffix(e.NewPath, "-stg.md") {
					if stgBlob, rErr := readTargetContent(ctx, git, repoDir, newRef, e.NewPath); rErr == nil {
						if ws, ok := extractStgWriteScope(stgBlob); ok {
							allowedUnion = append(allowedUnion, ws...)
						}
					}
				}
			}
			if len(allowedUnion) > 0 {
				report.Violations = append(report.Violations, VerifyWriteScopeContainment(allowedUnion, touchedNonDel)...)
			}
		}
		for _, entry := range entries {
			if label != "working-tree" && !strings.HasPrefix(entry.Status, "D") && isOPSECPrivatePath(entry.NewPath) {
				report.Violations = append(report.Violations, Violation{
					Rule:    "dag.opsec_private_file",
					Reason:  diag.ReasonOPSECLeak,
					Path:    entry.NewPath,
					Message: fmt.Sprintf("%s: private OPSEC file %q is forbidden in Git history", label, entry.NewPath),
				})
			}
			if label != "working-tree" && !strings.HasPrefix(entry.Status, "D") && strings.HasSuffix(entry.NewPath, "-prx.md") {
				if newBlob, readErr := readTargetContent(ctx, git, repoDir, newRef, entry.NewPath); readErr == nil {
					report.Violations = append(report.Violations, checkStgPrxFSM(ctx, git, repoDir, newRef, label, entry.NewPath, newBlob)...)
					if Mutability(newBlob) == "sealed" {
						report.Violations = append(report.Violations, checkCriticSealIntegrity(label, entry.NewPath, newBlob)...)
					}
				}
			}
			if strings.HasPrefix(entry.Status, "A") {
				continue
			}
			if !strings.HasSuffix(strings.ToLower(entry.PriorPath), ".md") {
				continue
			}
			priorBlob, showErr := git.Run(ctx, "show", fmt.Sprintf("%s:%s", priorRef, entry.PriorPath))
			if showErr != nil {
				continue
			}
			if mut := Mutability(priorBlob); (mut == "sealed" || mut == "frozen") && entry.Status != "R100" {
				report.Violations = append(report.Violations, Violation{
					Rule:    "dag.immutability",
					Reason:  diag.ReasonDAGImmutability,
					Path:    entry.PriorPath,
					Message: fmt.Sprintf("%s: retroactive %s on mutability=%s artifact %q (prior ref %s)", label, entry.Status, mut, entry.PriorPath, priorRef),
				})
			}

			// Append-only ## Critic Verdict Log on *-prx.md
			if strings.HasSuffix(entry.PriorPath, "-prx.md") {
				if strings.HasPrefix(entry.Status, "D") {
					if len(extractCriticVerdictLines(priorBlob)) > 0 {
						report.Violations = append(report.Violations, Violation{
							Rule:    "dag.critic_verdict_append_only",
							Reason:  diag.ReasonDAGImmutability,
							Path:    entry.PriorPath,
							Message: fmt.Sprintf("%s: deletion of *-prx.md removes existing Critic Verdict Log entries", label),
						})
					}
					continue
				}
				newBlob, readErr := readTargetContent(ctx, git, repoDir, newRef, entry.NewPath)
				if readErr == nil {
					if !isCriticLogAppendOnly(priorBlob, newBlob) {
						report.Violations = append(report.Violations, Violation{
							Rule:    "dag.critic_verdict_append_only",
							Reason:  diag.ReasonDAGImmutability,
							Path:    entry.NewPath,
							Message: fmt.Sprintf("%s: non-append-only mutation of '## Critic Verdict Log' in %q", label, entry.NewPath),
						})
					}
				}
			}
		}
		return nil
	}

	if hasHead {
		switch {
		case opts.Staged:
			if err := checkScope("staged-index", "HEAD", ":0", "--cached", "HEAD"); err != nil {
				return nil, err
			}
		case opts.Base != "" || opts.Head != "":
			baseRef := opts.Base
			if baseRef == "" {
				baseRef = "HEAD~1"
			}
			headRef := opts.Head
			if headRef == "" {
				headRef = "HEAD"
			}
			priorRef := baseRef
			if mb, mbErr := git.Run(ctx, "merge-base", baseRef, headRef); mbErr == nil && strings.TrimSpace(mb) != "" {
				priorRef = strings.TrimSpace(mb)
			}
			if err := checkScope(fmt.Sprintf("range(%s..%s)", baseRef, headRef), priorRef, headRef, priorRef, headRef); err != nil {
				return nil, err
			}
		default:
			if err := checkScope("working-tree", "HEAD", "WORKTREE", "HEAD"); err != nil {
				return nil, err
			}
			if err := checkScope("staged-index", "HEAD", ":0", "--cached", "HEAD"); err != nil {
				return nil, err
			}
			if _, prevErr := git.Run(ctx, "rev-parse", "--verify", "HEAD~1"); prevErr == nil {
				if err := checkScope("head-commit", "HEAD~1", "HEAD", "HEAD~1", "HEAD"); err != nil {
					return nil, err
				}
			}
		}

		// 3. main hotfix ancestry check on release/* branches
		if branchRaw, brErr := git.Run(ctx, "symbolic-ref", "--short", "HEAD"); brErr == nil {
			branch := strings.TrimSpace(branchRaw)
			report.Violations = append(report.Violations, ValidateSubbranchTopology(ctx, git, branch)...)
			if strings.HasPrefix(branch, "release/") {
				if mainSHA, mainErr := git.Run(ctx, "rev-parse", "--verify", "main"); mainErr == nil {
					headSHA, _ := git.Run(ctx, "rev-parse", "--verify", "HEAD")
					mbSHA, mbErr := git.Run(ctx, "merge-base", "main", "HEAD")
					if mbErr != nil || VerifyStaleBaseCAS(strings.TrimSpace(mainSHA), strings.TrimSpace(mbSHA), strings.TrimSpace(headSHA), strings.TrimSpace(headSHA)) != nil {
						report.Violations = append(report.Violations, Violation{
							Rule:    "dag.release_ancestry",
							Reason:  diag.ReasonDAGAncestry,
							Message: fmt.Sprintf("branch %q does not contain 'main' in its ancestry (missing hotfix merge)", branch),
						})
					}
				}
			}
		}
	}

	// 4. Zero stage/* tag leaks in workflows & 4-part SemVer leaks in public manifests
	scanStageLeaks(repoDir, report)
	scanFourPartSemVer(repoDir, report)

	report.OK = len(report.Violations) == 0
	return report, nil
}

func readTargetContent(ctx context.Context, git *gitx.GitRunner, repoDir, targetRef, relPath string) (string, error) {
	if targetRef == "WORKTREE" {
		raw, err := os.ReadFile(filepath.Join(repoDir, filepath.FromSlash(relPath)))
		return string(raw), err
	}
	if targetRef == ":0" {
		return git.Run(ctx, "show", fmt.Sprintf(":0:%s", relPath))
	}
	return git.Run(ctx, "show", fmt.Sprintf("%s:%s", targetRef, relPath))
}

func extractCriticVerdictLines(content string) []string {
	lines := strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n")
	inSection := false
	var out []string
	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if !inSection {
			if trimmed == "## Critic Verdict Log" {
				inSection = true
			}
			continue
		}
		if strings.HasPrefix(trimmed, "## ") || strings.HasPrefix(trimmed, "<!-- meta:start") {
			break
		}
		if trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func isCriticLogAppendOnly(priorContent, newContent string) bool {
	prior := extractCriticVerdictLines(priorContent)
	if len(prior) == 0 {
		return true
	}
	next := extractCriticVerdictLines(newContent)
	if len(next) < len(prior) {
		return false
	}
	for i := range prior {
		if next[i] != prior[i] {
			return false
		}
	}
	return true
}

func scanStageLeaks(repoDir string, report *CheckReport) {
	var workflows []string
	for _, pattern := range []string{".github/workflows/*.yml", ".github/workflows/*.yaml"} {
		matches, _ := filepath.Glob(filepath.Join(repoDir, pattern))
		workflows = append(workflows, matches...)
	}
	sort.Strings(workflows)
	for _, absPath := range workflows {
		raw, err := os.ReadFile(absPath)
		if err != nil {
			continue
		}
		rel, _ := filepath.Rel(repoDir, absPath)
		rel = filepath.ToSlash(rel)
		lines := strings.Split(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\n")
		for i, line := range lines {
			codePart := line
			if idx := strings.Index(line, "#"); idx >= 0 {
				codePart = line[:idx]
			}
			if stageLeakRe.MatchString(codePart) {
				report.Violations = append(report.Violations, Violation{
					Rule:    "dag.stage_leak",
					Reason:  diag.ReasonDAGAncestry,
					Path:    rel,
					Message: fmt.Sprintf("line %d: stage/* tag leak detected in workflow", i+1),
				})
			}
		}
	}
}

func scanFourPartSemVer(repoDir string, report *CheckReport) {
	mdTargets := []string{"CHANGELOG.md", "README.md", "ARCHITECTURE.md"}
	for _, rel := range mdTargets {
		absPath := filepath.Join(repoDir, rel)
		raw, err := os.ReadFile(absPath)
		if err != nil {
			continue
		}
		inFence := false
		lines := strings.Split(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\n")
		for i, line := range lines {
			trimmed := strings.TrimSpace(line)
			if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
				inFence = !inFence
				continue
			}
			if inFence {
				continue
			}
			scrubbed := inlineCodeRe.ReplaceAllString(line, "")
			if mdFourPartRe.MatchString(scrubbed) {
				report.Violations = append(report.Violations, Violation{
					Rule:    "dag.four_part_semver",
					Reason:  diag.ReasonDAGAncestry,
					Path:    rel,
					Message: fmt.Sprintf("line %d: 4-part SemVer detected in public manifest", i+1),
				})
			}
		}
	}

	var codeTargets []string
	if _, err := os.Stat(filepath.Join(repoDir, "go.mod")); err == nil {
		codeTargets = append(codeTargets, filepath.Join(repoDir, "go.mod"))
	}
	for _, pattern := range []string{
		".github/workflows/*.yml",
		".github/workflows/*.yaml",
		"cmd/galdra/*.go",
		"internal/cli/*.go",
	} {
		matches, _ := filepath.Glob(filepath.Join(repoDir, pattern))
		for _, m := range matches {
			if strings.HasSuffix(m, "_test.go") {
				continue
			}
			codeTargets = append(codeTargets, m)
		}
	}
	sort.Strings(codeTargets)

	for _, absPath := range codeTargets {
		raw, err := os.ReadFile(absPath)
		if err != nil {
			continue
		}
		rel, _ := filepath.Rel(repoDir, absPath)
		rel = filepath.ToSlash(rel)
		lines := strings.Split(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\n")
		for i, line := range lines {
			trimmed := strings.TrimSpace(line)
			if strings.HasPrefix(trimmed, "//") || strings.HasPrefix(trimmed, "#") {
				continue
			}
			if ipv4ContextRe.MatchString(line) {
				continue
			}
			if fourPartRe.MatchString(line) {
				report.Violations = append(report.Violations, Violation{
					Rule:    "dag.four_part_semver",
					Reason:  diag.ReasonDAGAncestry,
					Path:    rel,
					Message: fmt.Sprintf("line %d: 4-part SemVer detected in public manifest", i+1),
				})
			}
		}
	}
}

func isOPSECPrivatePath(relPath string) bool {
	p := strings.ToLower(filepath.ToSlash(strings.TrimPrefix(relPath, "./")))
	if p == "personal-features" || strings.HasPrefix(p, "personal-features/") || strings.Contains(p, "/personal-features/") {
		return true
	}
	base := filepath.Base(p)
	return base == "pendences.md" || base == "security-surfaces.md" || strings.HasSuffix(base, ".local.md") || strings.HasSuffix(base, ".private.md")
}
