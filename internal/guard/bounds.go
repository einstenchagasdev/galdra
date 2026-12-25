package guard

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/brontesiastudio/galdra/internal/diag"
	"github.com/brontesiastudio/galdra/internal/gitx"
)

const (
	MaxSemanticCodeFiles   = 10  // Google Sadowski et al. (ICSE 2018): ~90% < 10 files
	MaxSemanticCodeLOC     = 400 // SmartBear/Cisco: defect-detection peak <= 400 executable SLOC
	ExceptionMechanicalLSC = "google_lsc_mechanical_refactor"
	ExceptionFormalProof   = "lean4_machine_checked_proof"
	ExceptionReleaseBranch = "release_branch_per_commit_bounds"
)

// PRBoundsReport holds empirically grounded PR bounds and explicit exceptions.
type PRBoundsReport struct {
	SemanticCodeFiles int      `json:"semantic_code_files"`
	MaxSemanticFiles  int      `json:"max_semantic_files"`
	SemanticCodeLOC   int      `json:"semantic_code_loc"`
	MaxSemanticLOC    int      `json:"max_semantic_loc"`
	MechanicalFiles   int      `json:"mechanical_files"`
	DocsFiles         int      `json:"docs_files"`
	FormalProofFiles  int      `json:"formal_proof_files"`
	TestFiles         int      `json:"test_files"`
	Exceptions        []string `json:"exceptions,omitempty"`
	OK                bool     `json:"ok"`
}

// EvaluatePRBounds classifies diff entries against SmartBear/Google bounds
// with explicit typed exceptions and unified-diff anti-smuggling checks.
func EvaluatePRBounds(ctx context.Context, git *gitx.GitRunner, diffArgs ...string) (*PRBoundsReport, error) {
	nsOut, err := git.Run(ctx, append([]string{"diff", "-M", "--name-status", "-z"}, diffArgs...)...)
	if err != nil {
		return nil, err
	}
	rep := &PRBoundsReport{MaxSemanticFiles: MaxSemanticCodeFiles, MaxSemanticLOC: MaxSemanticCodeLOC, OK: true}
	excSet := map[string]bool{}
	for _, e := range parseNameStatusZ(nsOut) {
		if strings.HasPrefix(e.Status, "D") {
			continue
		}
		p := filepath.ToSlash(e.NewPath)
		switch {
		case strings.HasSuffix(p, ".lean"):
			rep.FormalProofFiles++
			excSet[ExceptionFormalProof] = true
		case isNormativeDocPath(p):
			rep.DocsFiles++
		case isTestCodePath(p):
			rep.TestFiles++
		default:
			rawDiff := fileUnifiedDiff(ctx, git, diffArgs, e)
			if e.Status == "R100" || e.Status == "C100" || (strings.HasSuffix(p, ".go") && rawDiff != "" && isMechanicalGoUnifiedDiff(rawDiff)) {
				rep.MechanicalFiles++
				excSet[ExceptionMechanicalLSC] = true
				continue
			}
			rep.SemanticCodeFiles++
			rep.SemanticCodeLOC += countAddedSLOC(rawDiff)
		}
	}
	for exc := range excSet {
		rep.Exceptions = append(rep.Exceptions, exc)
	}
	sort.Strings(rep.Exceptions)
	rep.OK = rep.SemanticCodeFiles <= rep.MaxSemanticFiles && rep.SemanticCodeLOC <= rep.MaxSemanticLOC
	return rep, nil
}

func isNormativeDocPath(p string) bool {
	l := strings.ToLower(p)
	return strings.HasSuffix(l, ".md") || strings.HasPrefix(l, "docs/") || strings.HasPrefix(l, "skills/") || strings.HasPrefix(l, "stg-prx-graphs/")
}

func isTestCodePath(p string) bool {
	b := filepath.Base(p)
	return strings.HasSuffix(b, "_test.go") || (strings.HasPrefix(p, "scripts/") && strings.HasPrefix(b, "test-") && strings.HasSuffix(b, ".sh"))
}

func fileUnifiedDiff(ctx context.Context, git *gitx.GitRunner, diffArgs []string, e diffEntry) string {
	args := append(append([]string{"diff", "-M", "-U0"}, diffArgs...), "--", e.PriorPath)
	if e.NewPath != e.PriorPath {
		args = append(args, e.NewPath)
	}
	raw, err := git.Run(ctx, args...)
	if err != nil {
		return ""
	}
	return raw
}

// countAddedSLOC counts executable added/modified source lines (excluding blank
// lines, single-line comments, and pure closing braces) to prevent Goodhart
// penalties against writing clear doc comments.
func countAddedSLOC(unified string) int {
	n := 0
	for _, line := range strings.Split(strings.ReplaceAll(unified, "\r\n", "\n"), "\n") {
		if !strings.HasPrefix(line, "+") || strings.HasPrefix(line, "+++") {
			continue
		}
		t := strings.TrimSpace(line[1:])
		if t == "" || strings.HasPrefix(t, "//") || strings.HasPrefix(t, "/*") || strings.HasPrefix(t, "*") {
			continue
		}
		if t == "}" || t == ")" {
			continue
		}
		n++
	}
	return n
}

// countExecutableSLOC counts executable Go lines in a complete source file
// (excluding blank lines, comments, and pure closing delimiters).
func countExecutableSLOC(src string) int {
	n := 0
	for _, line := range strings.Split(strings.ReplaceAll(src, "\r\n", "\n"), "\n") {
		t := strings.TrimSpace(line)
		if t == "" || strings.HasPrefix(t, "//") || strings.HasPrefix(t, "/*") || strings.HasPrefix(t, "*") {
			continue
		}
		if t == "{" || t == "}" || t == ");" || t == ")," {
			continue
		}
		n++
	}
	return n
}

// checkMonotonicFileSizeRatchet enforces the Google Tricorder monotonic ratchet:
// newly added production .go files must stay <= MaxSemanticCodeLOC executable SLOC,
// and grandfathered files already > MaxSemanticCodeLOC may shrink or hold steady but never grow.
func checkMonotonicFileSizeRatchet(ctx context.Context, git *gitx.GitRunner, repoDir, label, priorRef, newRef string, entries []diffEntry) []Violation {
	var out []Violation
	for _, e := range entries {
		if strings.HasPrefix(e.Status, "D") || e.Status == "R100" || e.Status == "C100" {
			continue
		}
		p := filepath.ToSlash(e.NewPath)
		if !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
			continue
		}
		newSrc, err := readTargetContent(ctx, git, repoDir, newRef, e.NewPath)
		if err != nil {
			continue
		}
		newSLOC := countExecutableSLOC(newSrc)
		if newSLOC <= MaxSemanticCodeLOC {
			continue
		}
		if strings.HasPrefix(e.Status, "A") {
			out = append(out, Violation{
				Rule:    "guard.monotonic_file_ratchet",
				Reason:  diag.ReasonBlastRadiusExceeded,
				Path:    p,
				Message: fmt.Sprintf("%s: new production file %q has %d executable SLOC (exceeds ceiling %d)", label, p, newSLOC, MaxSemanticCodeLOC),
			})
			continue
		}
		oldSrc, errOld := git.Run(ctx, "show", fmt.Sprintf("%s:%s", priorRef, e.PriorPath))
		if errOld != nil {
			continue
		}
		oldSLOC := countExecutableSLOC(oldSrc)
		if newSLOC > oldSLOC {
			out = append(out, Violation{
				Rule:    "guard.monotonic_file_ratchet",
				Reason:  diag.ReasonBlastRadiusExceeded,
				Path:    p,
				Message: fmt.Sprintf("%s: grandfathered monolith %q grew from %d to %d executable SLOC (ceiling %d; monotonic ratchet forbids growth)", label, p, oldSLOC, newSLOC, MaxSemanticCodeLOC),
			})
		}
	}
	return out
}

func isMechanicalGoUnifiedDiff(unified string) bool {
	var removed, added []string
	pkgs := map[string]bool{}
	for _, line := range strings.Split(strings.ReplaceAll(unified, "\r\n", "\n"), "\n") {
		if strings.HasPrefix(line, "+++") || strings.HasPrefix(line, "---") || strings.HasPrefix(line, "@@") {
			continue
		}
		if strings.HasPrefix(line, "-") || strings.HasPrefix(line, "+") {
			t := strings.TrimSpace(line[1:])
			if strings.HasPrefix(line, "-") {
				removed = append(removed, t)
			} else {
				added = append(added, t)
			}
			if pkg := extractInternalImportPkg(t); pkg != "" {
				pkgs[pkg] = true
			}
			if strings.HasPrefix(t, "package ") {
				pkgs[strings.TrimSpace(strings.TrimPrefix(t, "package "))] = true
			}
		}
	}
	if len(added) == 0 {
		return true
	}
	norm := func(s string) string {
		for p := range pkgs {
			s = strings.ReplaceAll(s, p+".", "")
		}
		return strings.Join(strings.Fields(s), " ")
	}
	remNorm := map[string]int{}
	for _, r := range removed {
		remNorm[norm(r)]++
	}
	for _, a := range added {
		if a == "" || strings.HasPrefix(a, "//") || strings.HasPrefix(a, "package ") ||
			a == "import (" || a == ")" || extractInternalImportPkg(a) != "" {
			continue
		}
		na := norm(a)
		if remNorm[na] > 0 {
			remNorm[na]--
			continue
		}
		return false
	}
	return true
}

func extractInternalImportPkg(trimmed string) string {
	s := strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(trimmed), "import "))
	if !strings.HasPrefix(s, `"`) || !strings.HasSuffix(s, `"`) {
		return ""
	}
	s = strings.Trim(s, `"`)
	if idx := strings.Index(s, "/internal/"); idx >= 0 && !strings.ContainsAny(s, " \t()") {
		parts := strings.Split(s[idx+len("/internal/"):], "/")
		return parts[len(parts)-1]
	}
	return ""
}

// isReleaseBranchRef reports whether the inspected head belongs to a release/*
// accumulation branch where Empirical PR Bounds are enforced per individual commit.
func isReleaseBranchRef(ctx context.Context, git *gitx.GitRunner, headRef string) bool {
	isRel := func(ref string) bool {
		return strings.HasPrefix(ref, "release/") || strings.HasPrefix(ref, "sub/release-")
	}
	if headRef != "" && headRef != "HEAD" {
		return isRel(headRef)
	}
	if br, err := git.Run(ctx, "symbolic-ref", "--short", "HEAD"); err == nil {
		return isRel(strings.TrimSpace(br))
	}
	// Detached HEAD (e.g., GitHub Actions pull_request checkout): fall back to GITHUB_HEAD_REF.
	return isRel(strings.TrimSpace(os.Getenv("GITHUB_HEAD_REF")))
}

func evaluateBoundsViolations(ctx context.Context, git *gitx.GitRunner, label, priorRef, newRef string, diffArgs []string) []Violation {
	if strings.HasPrefix(label, "range(") && isReleaseBranchRef(ctx, git, newRef) {
		raw, err := git.Run(ctx, "rev-list", "--no-merges", priorRef+".."+newRef)
		if err != nil {
			return nil
		}
		var out []Violation
		for _, sha := range strings.Fields(raw) {
			if b, bErr := EvaluatePRBounds(ctx, git, sha+"^", sha); bErr == nil && !b.OK {
				out = append(out, Violation{
					Rule:    "dag.blast_radius_exceeded",
					Reason:  diag.ReasonBlastRadiusExceeded,
					Message: fmt.Sprintf("%s commit %s: empirical PR bounds exceeded (semantic_files=%d/%d, semantic_loc=%d/%d; mechanical=%d)", label, sha[:min(8, len(sha))], b.SemanticCodeFiles, b.MaxSemanticFiles, b.SemanticCodeLOC, b.MaxSemanticLOC, b.MechanicalFiles),
				})
			}
		}
		return out
	}
	if b, bErr := EvaluatePRBounds(ctx, git, diffArgs...); bErr == nil && !b.OK {
		return []Violation{{
			Rule:    "dag.blast_radius_exceeded",
			Reason:  diag.ReasonBlastRadiusExceeded,
			Message: fmt.Sprintf("%s: empirical PR bounds exceeded (semantic_files=%d/%d, semantic_loc=%d/%d; mechanical=%d)", label, b.SemanticCodeFiles, b.MaxSemanticFiles, b.SemanticCodeLOC, b.MaxSemanticLOC, b.MechanicalFiles),
		}}
	}
	return nil
}

// EvaluateRangeBounds evaluates Empirical PR Bounds over baseRef..headRef.
// On release/* accumulation branches, every non-merge commit in merge-base..headRef
// is individually enforced against <=10 semantic files and <=400 SLOC; on all other
// branches, the full cumulative range is enforced unchanged.
func EvaluateRangeBounds(ctx context.Context, git *gitx.GitRunner, baseRef, headRef string) (*PRBoundsReport, error) {
	if !isReleaseBranchRef(ctx, git, headRef) {
		return EvaluatePRBounds(ctx, git, baseRef+".."+headRef)
	}
	prior := baseRef
	if mb, err := git.Run(ctx, "merge-base", baseRef, headRef); err == nil && strings.TrimSpace(mb) != "" {
		prior = strings.TrimSpace(mb)
	}
	raw, err := git.Run(ctx, "rev-list", "--no-merges", prior+".."+headRef)
	if err != nil {
		return EvaluatePRBounds(ctx, git, baseRef+".."+headRef)
	}
	agg, err := EvaluatePRBounds(ctx, git, prior+".."+headRef)
	if err != nil {
		return nil, err
	}
	allOK := true
	for _, sha := range strings.Fields(raw) {
		if b, bErr := EvaluatePRBounds(ctx, git, sha+"^", sha); bErr == nil && !b.OK {
			allOK = false
			break
		}
	}
	agg.OK = allOK
	if allOK {
		hasExc := false
		for _, e := range agg.Exceptions {
			if e == ExceptionReleaseBranch {
				hasExc = true
				break
			}
		}
		if !hasExc {
			agg.Exceptions = append(agg.Exceptions, ExceptionReleaseBranch)
			sort.Strings(agg.Exceptions)
		}
	}
	return agg, nil
}
