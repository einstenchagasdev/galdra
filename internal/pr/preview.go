package pr

import (
	"context"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"

	"github.com/brontesiastudio/galdra/internal/diag"
	"github.com/brontesiastudio/galdra/internal/gitx"
	"github.com/brontesiastudio/galdra/internal/guard"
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

// BlastRadiusBudget aliases guard.PRBoundsReport so PR preview and guard.Check
// share one empirical SmartBear/Google source of truth with explicit exceptions.
type BlastRadiusBudget = guard.PRBoundsReport

// PreviewReport is the structured result of a PR preview audit.
type PreviewReport struct {
	OK              bool              `json:"ok"`
	Mode            string            `json:"mode"`
	Branch          string            `json:"branch,omitempty"`
	BaseRef         string            `json:"base_ref,omitempty"`
	HeadRef         string            `json:"head_ref,omitempty"`
	MergeBase       string            `json:"merge_base,omitempty"`
	Ahead           int               `json:"ahead,omitempty"`
	Behind          int               `json:"behind,omitempty"`
	ProblemSummary  string            `json:"problem_summary,omitempty"`
	SolutionSummary string            `json:"solution_summary,omitempty"`
	DirStat         []string          `json:"dir_stat,omitempty"`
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

	git := gitx.NewGitRunner(repoDir)
	_, headErr := git.Run(ctx, "rev-parse", "--verify", "HEAD")
	if gitx.IsGitMissing(headErr) {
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
		statusOut, nameErr := git.Run(ctx, "diff", "--cached", "-M", "--name-status", "-z")
		if nameErr != nil {
			return nil, diag.Runtime("pr preview", diag.ReasonSubstrateFailed, fmt.Sprintf("git diff --cached --name-status: %v", nameErr))
		}
		baseForStaged := ""
		if headErr == nil {
			baseForStaged = "HEAD"
		}
		report.ChangedFiles = enrichChangedFiles(ctx, git, baseForStaged, "INDEX", true, annotateChangedFiles(repoDir, parseNameStatusZ(statusOut)))
		populateIdentityCard(ctx, git, baseForStaged, "INDEX", true, report)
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
		statusOut, nameErr := git.Run(ctx, "diff", "-M", "--name-status", "-z", rangeSpec)
		if nameErr != nil {
			return nil, diag.Runtime("pr preview", diag.ReasonSubstrateFailed, fmt.Sprintf("git diff --name-status %s: %v", rangeSpec, nameErr))
		}
		report.ChangedFiles = enrichChangedFiles(ctx, git, baseRef, headRef, false, annotateChangedFiles(repoDir, parseNameStatusZ(statusOut)))
		populateIdentityCard(ctx, git, baseRef, headRef, false, report)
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
		graphData, gErr := guard.BuildGraph(ctx, guard.GraphOptions{
			RepoDir: repoDir,
			Range:   rangeSpec,
		})
		if gErr != nil {
			return nil, gErr
		}
		mermaid, rErr := guard.RenderGraph(graphData, "mermaid")
		if rErr != nil {
			return nil, rErr
		}
		report.MermaidDAG = mermaid
	}

	var (
		b    *guard.PRBoundsReport
		bErr error
	)
	if opts.Staged {
		b, bErr = guard.EvaluatePRBounds(ctx, git, "--cached", "HEAD")
	} else {
		b, bErr = guard.EvaluateRangeBounds(ctx, git, report.BaseRef, report.HeadRef)
	}
	if bErr == nil && b != nil {
		report.BlastRadius = *b
	} else {
		report.BlastRadius = guard.PRBoundsReport{
			MaxSemanticFiles: guard.MaxSemanticCodeFiles,
			MaxSemanticLOC:   guard.MaxSemanticCodeLOC,
			OK:               true,
		}
	}
	report.OK = report.DiffCheckOK && report.BlastRadius.OK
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
	writeIdentityCard(&b, r, false)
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
	fmt.Fprintf(&b, "  empirical pr bounds: %s\n", formatBoundsSummary(r.BlastRadius))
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
	writeIdentityCard(&b, r, true)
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
	fmt.Fprintf(&b, "- **Empirical PR Bounds:** `%s`\n", formatBoundsSummary(r.BlastRadius))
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

func inspectSigningReadiness(ctx context.Context, git *gitx.GitRunner) *SigningReadiness {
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

func formatBoundsSummary(b guard.PRBoundsReport) string {
	status := "PASS"
	if !b.OK {
		status = "OVERFLOW"
	}
	exc := "none"
	if len(b.Exceptions) > 0 {
		exc = strings.Join(b.Exceptions, ",")
	}
	return fmt.Sprintf("semantic_files=%d/%d semantic_loc=%d/%d mechanical=%d docs=%d proofs=%d tests=%d exceptions=%s [%s]",
		b.SemanticCodeFiles, b.MaxSemanticFiles,
		b.SemanticCodeLOC, b.MaxSemanticLOC,
		b.MechanicalFiles, b.DocsFiles, b.FormalProofFiles, b.TestFiles, exc, status)
}

func populateIdentityCard(ctx context.Context, git *gitx.GitRunner, baseRef, headRef string, staged bool, r *PreviewReport) {
	r.BaseRef, r.HeadRef = baseRef, headRef
	if br, err := git.Run(ctx, "rev-parse", "--abbrev-ref", "HEAD"); err == nil {
		r.Branch = strings.TrimSpace(br)
	}
	if baseRef != "" && headRef != "" && !staged {
		if mb, err := git.Run(ctx, "merge-base", baseRef, headRef); err == nil {
			mb = strings.TrimSpace(mb)
			if len(mb) > 12 {
				mb = mb[:12]
			}
			r.MergeBase = mb
		}
		if lr, err := git.Run(ctx, "rev-list", "--left-right", "--count", baseRef+"..."+headRef); err == nil {
			if f := strings.Fields(lr); len(f) == 2 {
				r.Behind, _ = strconv.Atoi(f[0])
				r.Ahead, _ = strconv.Atoi(f[1])
			}
		}
	}
	logArgs, dsArgs := []string{"log", "-n", "1", "--format=%B"}, []string{"diff", "--cached", "--dirstat=files,cumulative"}
	if !staged {
		spec := baseRef + ".." + headRef
		logArgs, dsArgs = []string{"log", "--format=%B", spec}, []string{"diff", "--dirstat=files,cumulative", spec}
	}
	if bodies, err := git.Run(ctx, logArgs...); err == nil {
		lines := splitNonEmptyLines(bodies)
		for i, line := range lines {
			low := strings.ToLower(line)
			if r.ProblemSummary == "" && strings.HasPrefix(low, "problem:") {
				v := strings.TrimSpace(line[len("problem:"):])
				if v == "" && i+1 < len(lines) {
					v = lines[i+1]
				}
				r.ProblemSummary = v
			} else if r.SolutionSummary == "" && strings.HasPrefix(low, "applied solution:") {
				v := strings.TrimSpace(line[len("applied solution:"):])
				if v == "" && i+1 < len(lines) {
					v = lines[i+1]
				}
				r.SolutionSummary = v
			}
		}
	}
	if ds, err := git.Run(ctx, dsArgs...); err == nil {
		r.DirStat = splitNonEmptyLines(ds)
	}
}

func writeIdentityCard(b *strings.Builder, r *PreviewReport, md bool) {
	if r.Branch != "" || r.BaseRef != "" {
		if md {
			fmt.Fprintf(b, "- **Branch / Range:** `%s` (`%s..%s`, merge-base `%s`, ahead %d / behind %d)\n", r.Branch, r.BaseRef, r.HeadRef, r.MergeBase, r.Ahead, r.Behind)
		} else {
			fmt.Fprintf(b, "  branch: %s (%s..%s, merge-base=%s, +%d/-%d)\n", r.Branch, r.BaseRef, r.HeadRef, r.MergeBase, r.Ahead, r.Behind)
		}
	}
	for _, kv := range [][2]string{{"Problem", r.ProblemSummary}, {"Applied Solution", r.SolutionSummary}, {"DirStat", strings.Join(r.DirStat, "; ")}} {
		if kv[1] != "" {
			if md {
				fmt.Fprintf(b, "- **%s:** %s\n", kv[0], kv[1])
			} else {
				fmt.Fprintf(b, "  %s: %s\n", strings.ToLower(kv[0]), kv[1])
			}
		}
	}
}
