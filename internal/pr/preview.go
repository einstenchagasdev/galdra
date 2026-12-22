package pr

import (
	"context"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/brontesiastudio/galdra/internal/dag"
	"github.com/brontesiastudio/galdra/internal/diag"
)

var sensitivePrefixes = []string{
	".github/",
	"scripts/",
	"skills/",
	"docs/axioms-graph/",
	"docs/adr-graph/",
	"docs/spec-graph/",
	"stg-prx-graphs/",
	"cmd/",
	"internal/diag/",
}

// PreviewOptions configures a pre-commit (--staged) or range PR preview run.
type PreviewOptions struct {
	RepoDir string
	Staged  bool
	Base    string
	Head    string
	Format  string
}

// SigningReadiness reports local Git identity and signing configuration without
// reading private key material.
type SigningReadiness struct {
	UserName             string `json:"user_name,omitempty"`
	UserEmail            string `json:"user_email,omitempty"`
	GPGFormat            string `json:"gpg_format,omitempty"`
	CommitGPGSign        string `json:"commit_gpgsign,omitempty"`
	SigningKeyConfigured bool   `json:"signing_key_configured"`
}

// CommitAudit summarizes DCO and cryptographic signature status for a commit.
type CommitAudit struct {
	Hash            string `json:"hash"`
	SignatureStatus string `json:"signature_status"`
	HasDCO          bool   `json:"has_dco"`
	Subject         string `json:"subject"`
}

// SurfaceDelta tracks changed files intersecting high-sensitivity surfaces.
type SurfaceDelta struct {
	TotalChanged   int            `json:"total_changed"`
	SensitiveFiles []string       `json:"sensitive_files,omitempty"`
	BySurface      map[string]int `json:"by_surface,omitempty"`
}

// BlastRadiusBudget reports the weighted Strategic Refraction budget
// W(Delta) = 2*|A| + 1*|M/D/R| <= 16 reusing dag constants.
type BlastRadiusBudget struct {
	Score    int  `json:"score"`
	MaxScore int  `json:"max_score"`
	Added    int  `json:"added"`
	Other    int  `json:"other"`
	OK       bool `json:"ok"`
}

// PreviewReport is the structured result of a PR preview audit.
type PreviewReport struct {
	OK              bool              `json:"ok"`
	Mode            string            `json:"mode"`
	Format          string            `json:"format"`
	DiffCheckOK     bool              `json:"diff_check_ok"`
	DiffCheckIssues []string          `json:"diff_check_issues,omitempty"`
	Signing         *SigningReadiness `json:"signing,omitempty"`
	Commits         []CommitAudit     `json:"commits,omitempty"`
	MissingDCO      []string          `json:"missing_dco,omitempty"`
	UnsignedCommits []string          `json:"unsigned_commits,omitempty"`
	SurfaceDelta    SurfaceDelta      `json:"surface_delta"`
	BlastRadius     BlastRadiusBudget `json:"blast_radius"`
	ChangedFiles    []ChangedFile     `json:"changed_files,omitempty"`
	BlastRadiusTree string            `json:"blast_radius_tree,omitempty"`
	MermaidDAG      string            `json:"mermaid_dag,omitempty"`
}

// ValidateFormat checks whether format is supported by pr preview.
func ValidateFormat(format string) (string, error) {
	if format == "" {
		return "terminal", nil
	}
	if format == "terminal" || format == "github-summary" {
		return format, nil
	}
	return "", diag.Contract("pr preview", diag.ReasonInvalidFlag, fmt.Sprintf("unsupported preview format %q (expected terminal or github-summary)", format))
}

// Preview inspects either the staged index (--staged) or a Git revision range
// (<base>..<head>) for diff hygiene, DCO/signing provenance, sensitive surface
// delta, and an optional Mermaid DAG slice.
func Preview(ctx context.Context, opts PreviewOptions) (*PreviewReport, error) {
	format, err := ValidateFormat(opts.Format)
	if err != nil {
		return nil, err
	}

	repoDir := opts.RepoDir
	if repoDir == "" {
		wd, wdErr := os.Getwd()
		if wdErr != nil {
			return nil, diag.Runtime("pr preview", diag.ReasonIO, fmt.Sprintf("resolve working directory: %v", wdErr))
		}
		repoDir = wd
	}

	mode := "range"
	if opts.Staged {
		mode = "staged"
	}

	report := &PreviewReport{
		OK:          true,
		Mode:        mode,
		Format:      format,
		DiffCheckOK: true,
	}

	git := dag.NewGitRunner(repoDir)
	_, headErr := git.Run(ctx, "rev-parse", "--verify", "HEAD")
	if dag.IsGitMissing(headErr) {
		return nil, diag.Runtime("pr preview", diag.ReasonSubstrateMissing, "git executable not found in PATH")
	}

	var rangeSpec string
	if opts.Staged {
		// 1. Whitespace & conflict-marker hygiene on staged index.
		out, diffErr := git.Run(ctx, "diff", "--cached", "--check")
		if diffErr != nil {
			report.DiffCheckOK = false
			report.DiffCheckIssues = splitNonEmptyLines(out)
			if len(report.DiffCheckIssues) == 0 {
				report.DiffCheckIssues = []string{diffErr.Error()}
			}
		}

		// 2. Changed files for Surface Delta and Annotated Blast-Radius Tree.
		statusOut, nameErr := git.Run(ctx, "diff", "--cached", "--name-status", "-z")
		if nameErr != nil {
			return nil, diag.Runtime("pr preview", diag.ReasonSubstrateFailed, fmt.Sprintf("git diff --cached --name-status: %v", nameErr))
		}
		report.ChangedFiles = annotateChangedFiles(repoDir, parseNameStatusZ(statusOut))
		report.BlastRadiusTree = BuildBlastRadiusTree(report.ChangedFiles)
		var stagedPaths []string
		for _, cf := range report.ChangedFiles {
			stagedPaths = append(stagedPaths, cf.Path)
		}
		report.SurfaceDelta = computeSurfaceDelta(stagedPaths)

		// 3. Local Git identity & signing readiness (never reads private key files).
		report.Signing = inspectSigningReadiness(ctx, git)
	} else {
		baseRef := opts.Base
		headRef := opts.Head
		if headRef == "" {
			headRef = "HEAD"
		}
		if baseRef == "" {
			if _, prevErr := git.Run(ctx, "rev-parse", "--verify", "HEAD~1"); prevErr == nil {
				baseRef = "HEAD~1"
			} else {
				baseRef = headRef
			}
		}
		rangeSpec = fmt.Sprintf("%s..%s", baseRef, headRef)

		// 1. Whitespace & conflict-marker hygiene over range.
		out, diffErr := git.Run(ctx, "diff", "--check", rangeSpec)
		if diffErr != nil {
			report.DiffCheckOK = false
			report.DiffCheckIssues = splitNonEmptyLines(out)
			if len(report.DiffCheckIssues) == 0 {
				report.DiffCheckIssues = []string{diffErr.Error()}
			}
		}

		// 2. Changed files for Surface Delta and Annotated Blast-Radius Tree.
		statusOut, nameErr := git.Run(ctx, "diff", "--name-status", "-z", rangeSpec)
		if nameErr != nil {
			return nil, diag.Runtime("pr preview", diag.ReasonSubstrateFailed, fmt.Sprintf("git diff --name-status %s: %v", rangeSpec, nameErr))
		}
		report.ChangedFiles = annotateChangedFiles(repoDir, parseNameStatusZ(statusOut))
		report.BlastRadiusTree = BuildBlastRadiusTree(report.ChangedFiles)
		var rangePaths []string
		for _, cf := range report.ChangedFiles {
			rangePaths = append(rangePaths, cf.Path)
		}
		report.SurfaceDelta = computeSurfaceDelta(rangePaths)

		// 3. DCO & commit signature audit over range.
		logOut, logErr := git.Run(ctx, "log", "--format=%H%x1f%G?%x1f%s%x1f%B%x1e", rangeSpec)
		if logErr != nil {
			return nil, diag.Runtime("pr preview", diag.ReasonSubstrateFailed, fmt.Sprintf("git log %s: %v", rangeSpec, logErr))
		}
		for _, rec := range strings.Split(logOut, "\x1e") {
			rec = strings.TrimSpace(rec)
			if rec == "" {
				continue
			}
			parts := strings.SplitN(rec, "\x1f", 4)
			if len(parts) < 4 {
				continue
			}
			hash := strings.TrimSpace(parts[0])
			short := hash
			if len(short) > 7 {
				short = short[:7]
			}
			sigStatus := strings.TrimSpace(parts[1])
			subject := strings.TrimSpace(parts[2])
			body := parts[3]
			hasDCO := hasSignedOffBy(body)

			report.Commits = append(report.Commits, CommitAudit{
				Hash:            short,
				SignatureStatus: sigStatus,
				HasDCO:          hasDCO,
				Subject:         subject,
			})
			if !hasDCO {
				report.MissingDCO = append(report.MissingDCO, short)
			}
			if !isGoodSignatureStatus(sigStatus) {
				report.UnsignedCommits = append(report.UnsignedCommits, short)
			}
		}
	}

	if format == "github-summary" {
		graphData, gErr := dag.BuildGraph(ctx, dag.GraphOptions{
			RepoDir: repoDir,
			Range:   rangeSpec,
		})
		if gErr != nil {
			return nil, gErr
		}
		mermaid, rErr := dag.RenderGraph(graphData, "mermaid")
		if rErr != nil {
			return nil, rErr
		}
		report.MermaidDAG = mermaid
	}

	report.BlastRadius = computeBlastRadiusBudget(report.ChangedFiles)
	report.OK = report.DiffCheckOK
	return report, nil
}

// Render formats a PreviewReport as terminal text or GitHub Step Summary Markdown.
func Render(report *PreviewReport) (string, error) {
	if report == nil {
		return "", diag.Runtime("pr preview", diag.ReasonInternal, "nil preview report")
	}
	if report.Format == "github-summary" {
		return renderGitHubSummary(report), nil
	}
	return renderTerminal(report), nil
}

func renderTerminal(r *PreviewReport) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Galdra PR Preview (%s)\n", r.Mode)
	if r.DiffCheckOK {
		b.WriteString("  diff --check: PASS\n")
	} else {
		fmt.Fprintf(&b, "  diff --check: FAIL (%d issue(s))\n", len(r.DiffCheckIssues))
		for _, issue := range r.DiffCheckIssues {
			fmt.Fprintf(&b, "    - %s\n", issue)
		}
	}

	if r.Signing != nil {
		fmt.Fprintf(&b, "  identity: %s <%s>\n", r.Signing.UserName, r.Signing.UserEmail)
		fmt.Fprintf(&b, "  signing: gpg.format=%q commit.gpgsign=%q key_configured=%t\n",
			r.Signing.GPGFormat, r.Signing.CommitGPGSign, r.Signing.SigningKeyConfigured)
	}
	if len(r.Commits) > 0 {
		fmt.Fprintf(&b, "  commits: %d (missing_dco=%d, unsigned=%d)\n",
			len(r.Commits), len(r.MissingDCO), len(r.UnsignedCommits))
	}

	fmt.Fprintf(&b, "  surface delta: %d changed, %d sensitive\n",
		r.SurfaceDelta.TotalChanged, len(r.SurfaceDelta.SensitiveFiles))
	if len(r.SurfaceDelta.BySurface) > 0 {
		keys := make([]string, 0, len(r.SurfaceDelta.BySurface))
		for k := range r.SurfaceDelta.BySurface {
			keys = append(keys, k)
		}
		sort.Strings(keys)
		for _, k := range keys {
			fmt.Fprintf(&b, "    - %s (%d)\n", k, r.SurfaceDelta.BySurface[k])
		}
	}
	budgetStatus := "PASS"
	if !r.BlastRadius.OK {
		budgetStatus = "OVERFLOW"
	}
	fmt.Fprintf(&b, "  blast-radius budget: W(Delta)=%d/%d (A=%d*%d + M/D/R=%d*%d) [%s]\n",
		r.BlastRadius.Score, r.BlastRadius.MaxScore,
		r.BlastRadius.Added, dag.BlastWeightAdd,
		r.BlastRadius.Other, dag.BlastWeightModify, budgetStatus)
	if r.BlastRadiusTree != "" {
		b.WriteString("  blast-radius tree:\n")
		for _, line := range strings.Split(strings.TrimRight(r.BlastRadiusTree, "\n"), "\n") {
			fmt.Fprintf(&b, "    %s\n", line)
		}
	}
	return b.String()
}

func renderGitHubSummary(r *PreviewReport) string {
	var b strings.Builder
	fmt.Fprintf(&b, "### Galdra PR Preview (`%s`)\n\n", r.Mode)
	if r.DiffCheckOK {
		b.WriteString("- **Diff Hygiene (`git diff --check`):** PASS\n")
	} else {
		fmt.Fprintf(&b, "- **Diff Hygiene (`git diff --check`):** FAIL (%d issue(s))\n", len(r.DiffCheckIssues))
	}
	if r.Signing != nil {
		fmt.Fprintf(&b, "- **Local Signing Readiness:** `gpg.format=%s`, `commit.gpgsign=%s`, `signingkey_configured=%t`\n",
			r.Signing.GPGFormat, r.Signing.CommitGPGSign, r.Signing.SigningKeyConfigured)
	}
	if len(r.Commits) > 0 {
		fmt.Fprintf(&b, "- **Commits Audited:** %d (Missing DCO: %d, Unsigned: %d)\n",
			len(r.Commits), len(r.MissingDCO), len(r.UnsignedCommits))
	}
	fmt.Fprintf(&b, "- **Surface Delta:** %d changed file(s), %d sensitive\n",
		r.SurfaceDelta.TotalChanged, len(r.SurfaceDelta.SensitiveFiles))
	if len(r.SurfaceDelta.SensitiveFiles) > 0 {
		for _, f := range r.SurfaceDelta.SensitiveFiles {
			fmt.Fprintf(&b, "  - `%s`\n", f)
		}
	}
	budgetStatus := "PASS"
	if !r.BlastRadius.OK {
		budgetStatus = "OVERFLOW"
	}
	fmt.Fprintf(&b, "- **Blast-Radius Budget:** `W(Delta)=%d/%d` (`A=%d*%d + M/D/R=%d*%d`) — %s\n",
		r.BlastRadius.Score, r.BlastRadius.MaxScore,
		r.BlastRadius.Added, dag.BlastWeightAdd,
		r.BlastRadius.Other, dag.BlastWeightModify, budgetStatus)
	if r.BlastRadiusTree != "" {
		b.WriteString("\n#### Annotated Blast-Radius Tree\n\n```text\n")
		b.WriteString(r.BlastRadiusTree)
		if !strings.HasSuffix(r.BlastRadiusTree, "\n") {
			b.WriteByte('\n')
		}
		b.WriteString("```\n")
	}
	if r.MermaidDAG != "" {
		b.WriteString("\n```mermaid\n")
		b.WriteString(r.MermaidDAG)
		if !strings.HasSuffix(r.MermaidDAG, "\n") {
			b.WriteByte('\n')
		}
		b.WriteString("```\n")
	}
	return b.String()
}

func inspectSigningReadiness(ctx context.Context, git *dag.GitRunner) *SigningReadiness {
	getCfg := func(key string) string {
		val, err := git.Run(ctx, "config", "--get", key)
		if err != nil {
			return ""
		}
		return strings.TrimSpace(val)
	}
	return &SigningReadiness{
		UserName:             getCfg("user.name"),
		UserEmail:            getCfg("user.email"),
		GPGFormat:            getCfg("gpg.format"),
		CommitGPGSign:        getCfg("commit.gpgsign"),
		SigningKeyConfigured: getCfg("user.signingkey") != "",
	}
}

func computeSurfaceDelta(files []string) SurfaceDelta {
	delta := SurfaceDelta{
		TotalChanged: len(files),
	}
	bySurface := make(map[string]int)
	for _, f := range files {
		for _, prefix := range sensitivePrefixes {
			if strings.HasPrefix(f, prefix) {
				delta.SensitiveFiles = append(delta.SensitiveFiles, f)
				bySurface[prefix]++
				break
			}
		}
	}
	sort.Strings(delta.SensitiveFiles)
	if len(bySurface) > 0 {
		delta.BySurface = bySurface
	}
	return delta
}

func parseNulList(raw string) []string {
	if raw == "" {
		return nil
	}
	var out []string
	for _, item := range strings.Split(raw, "\x00") {
		if item != "" {
			out = append(out, item)
		}
	}
	return out
}

func splitNonEmptyLines(raw string) []string {
	var out []string
	for _, line := range strings.Split(strings.ReplaceAll(raw, "\r\n", "\n"), "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

func hasSignedOffBy(body string) bool {
	for _, line := range strings.Split(strings.ReplaceAll(body, "\r\n", "\n"), "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(strings.ToLower(trimmed), "signed-off-by:") {
			rest := strings.TrimSpace(trimmed[len("signed-off-by:"):])
			if rest != "" {
				return true
			}
		}
	}
	return false
}

func isGoodSignatureStatus(status string) bool {
	switch status {
	case "G", "U", "X", "Y", "R":
		return true
	default:
		return false
	}
}

func computeBlastRadiusBudget(files []ChangedFile) BlastRadiusBudget {
	budget := BlastRadiusBudget{MaxScore: dag.MaxBlastRadiusScore}
	for _, cf := range files {
		if strings.HasPrefix(cf.Status, "A") {
			budget.Added++
			budget.Score += dag.BlastWeightAdd
		} else {
			budget.Other++
			budget.Score += dag.BlastWeightModify
		}
	}
	budget.OK = budget.Score <= budget.MaxScore
	return budget
}
