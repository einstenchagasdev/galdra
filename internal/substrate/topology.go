package substrate

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/brontesiastudio/galdra/internal/diag"
	"github.com/brontesiastudio/galdra/internal/guard"
)

const reasonPathEscape = "err_path_escape"

var (
	requireDirectiveRe  = regexp.MustCompile(`(?m)^\s*require\s+`)
	osExitCallRe        = regexp.MustCompile(`\bos\.Exit\b`)
	embedConstitutionRe = regexp.MustCompile(`(?i)^\s*//go:embed\b.*(constitution|skills)`)
)

// AuditViolation describes a single structural or topology invariant failure.
type AuditViolation struct {
	Rule    string `json:"rule"`
	Reason  string `json:"reason"`
	Path    string `json:"path,omitempty"`
	Message string `json:"message"`
}

// AuditReport is the structured result of `galdra audit <dir>`.
type AuditReport struct {
	OK           bool             `json:"ok"`
	Command      string           `json:"command"`
	Topology     string           `json:"topology"`
	Mode         string           `json:"mode"`
	FilesChecked int              `json:"files_checked"`
	Violations   []AuditViolation `json:"violations"`
}

// Audit performs read-only structural, document-substrate, and topology
// conformance verification on dir.
func Audit(_ context.Context, dir, mode string) (*AuditReport, error) {
	if mode == "" {
		mode = "auto"
	}
	if mode != "auto" && mode != "normative" {
		return nil, diag.Contract("audit", diag.ReasonInvalidFlag, fmt.Sprintf("unsupported audit mode %q (expected auto or normative)", mode))
	}

	absDir, err := filepath.Abs(dir)
	if err != nil {
		return nil, diag.Runtime("audit", diag.ReasonIO, fmt.Sprintf("resolve target directory %q: %v", dir, err))
	}
	info, err := os.Stat(absDir)
	if err != nil || !info.IsDir() {
		return nil, diag.Runtime("audit", diag.ReasonIO, fmt.Sprintf("target %q is not a readable directory", dir))
	}

	report := &AuditReport{
		OK:         true,
		Command:    "audit",
		Mode:       "read_only_conformance",
		Violations: []AuditViolation{},
	}

	// 1. Check for escaping symlinks anywhere inside absDir (never follow).
	if err := checkSymlinkEscapes(absDir, report); err != nil {
		return nil, diag.Runtime("audit", diag.ReasonIO, fmt.Sprintf("walk %q: %v", dir, err))
	}

	// 2. Classify topology deterministically.
	topology, topViolations := classifyTopology(absDir)
	report.Topology = topology
	report.Violations = append(report.Violations, topViolations...)

	// 3. Topology-specific checks.
	switch topology {
	case "galdra_metasystem":
		auditGoCore(absDir, report)
		if mv, err := CheckMakefileAcyclicity(filepath.Join(absDir, "Makefile")); err == nil {
			report.Violations = append(report.Violations, mv...)
		}
		auditMarkdown(absDir, report)
	case "authorial_child_project":
		if _, err := os.Stat(filepath.Join(absDir, "go.mod")); err == nil {
			auditGoCore(absDir, report)
		}
		if mv, err := CheckMakefileAcyclicity(filepath.Join(absDir, "Makefile")); err == nil {
			report.Violations = append(report.Violations, mv...)
		}
		auditMarkdown(absDir, report)
	case "external_fork_workspace":
		auditForkAirgap(absDir, report)
	}

	report.OK = len(report.Violations) == 0
	return report, nil
}

func pathExists(p string) bool {
	_, err := os.Lstat(p)
	return err == nil
}

func isDir(p string) bool {
	info, err := os.Stat(p)
	return err == nil && info.IsDir()
}

func classifyTopology(absDir string) (string, []AuditViolation) {
	hasConstAxiom := pathExists(filepath.Join(absDir, "docs", "axioms-graph", "system-topologies.md"))
	hasCmdGaldra := isDir(filepath.Join(absDir, "cmd", "galdra"))
	hasConstDir := isDir(filepath.Join(absDir, "skills"))
	hasLegacyConstDir := isDir(filepath.Join(absDir, "constitution"))
	hasRecognition := isDir(filepath.Join(absDir, "recognition"))
	hasHierarchy := isDir(filepath.Join(absDir, "hierarchy"))
	hasEngagementCodebase := isDir(filepath.Join(absDir, "engagement", "codebase"))
	hasArch := pathExists(filepath.Join(absDir, "ARCHITECTURE.md"))
	hasGoals := pathExists(filepath.Join(absDir, "stg-prx-graphs", "goals.md"))

	if hasConstAxiom && hasCmdGaldra {
		return "galdra_metasystem", nil
	}

	if hasRecognition && hasHierarchy && hasEngagementCodebase {
		var viols []AuditViolation
		if hasConstDir {
			viols = append(viols, AuditViolation{
				Rule:    "topology.constitution_duplication",
				Reason:  diag.ReasonConstitutionDup,
				Path:    "skills",
				Message: "local skills/ directory is forbidden inside Output B (external_fork_workspace)",
			})
		}
		if hasLegacyConstDir {
			viols = append(viols, AuditViolation{
				Rule:    "topology.constitution_duplication",
				Reason:  diag.ReasonConstitutionDup,
				Path:    "constitution",
				Message: "local constitution/ directory is forbidden inside Output B (external_fork_workspace)",
			})
		}
		return "external_fork_workspace", viols
	}

	if hasArch && hasGoals {
		var viols []AuditViolation
		if hasRecognition || hasHierarchy {
			viols = append(viols, AuditViolation{
				Rule:    "topology.blending",
				Reason:  diag.ReasonTopologyMismatch,
				Message: "recognition/ or hierarchy/ directory is forbidden inside Output A (authorial_child_project)",
			})
		}
		if hasConstDir {
			viols = append(viols, AuditViolation{
				Rule:    "topology.constitution_duplication",
				Reason:  diag.ReasonConstitutionDup,
				Path:    "skills",
				Message: "local skills/ directory is forbidden inside Output A (authorial_child_project)",
			})
		}
		if hasLegacyConstDir {
			viols = append(viols, AuditViolation{
				Rule:    "topology.constitution_duplication",
				Reason:  diag.ReasonConstitutionDup,
				Path:    "constitution",
				Message: "local constitution/ directory is forbidden inside Output A (authorial_child_project)",
			})
		}
		return "authorial_child_project", viols
	}

	return "unknown", []AuditViolation{
		{
			Rule:    "topology.mismatch",
			Reason:  diag.ReasonTopologyMismatch,
			Message: "target directory does not match a canonical Galdra topology",
		},
	}
}

func checkSymlinkEscapes(absDir string, report *AuditReport) error {
	cleanRoot := filepath.Clean(absDir)
	return filepath.WalkDir(cleanRoot, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.Name() == ".git" && d.IsDir() {
			return filepath.SkipDir
		}
		if d.Type()&os.ModeSymlink != 0 {
			target, rErr := os.Readlink(path)
			if rErr != nil {
				return nil
			}
			resolved := target
			if !filepath.IsAbs(resolved) {
				resolved = filepath.Join(filepath.Dir(path), target)
			}
			resolved = filepath.Clean(resolved)
			rel, relErr := filepath.Rel(cleanRoot, resolved)
			if relErr != nil || strings.HasPrefix(rel, "..") {
				displayRel, _ := filepath.Rel(cleanRoot, path)
				report.Violations = append(report.Violations, AuditViolation{
					Rule:    "topology.path_escape",
					Reason:  reasonPathEscape,
					Path:    filepath.ToSlash(displayRel),
					Message: fmt.Sprintf("symlink %q escapes target root", filepath.ToSlash(displayRel)),
				})
			}
		}
		return nil
	})
}

func auditForkAirgap(absDir string, report *AuditReport) {
	codebaseDir := filepath.Join(absDir, "engagement", "codebase")
	_ = filepath.WalkDir(codebaseDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.Name() == ".git" && d.IsDir() {
			return filepath.SkipDir
		}
		report.FilesChecked++
		name := d.Name()
		if name == "goals.md" || name == ".galdra" || name == "execution-graph" || name == "stg-prx-graphs" || name == "recognition" || name == "hierarchy" || name == "constitution" || name == "skills" {
			rel, _ := filepath.Rel(absDir, path)
			report.Violations = append(report.Violations, AuditViolation{
				Rule:    "topology.airgap",
				Reason:  diag.ReasonAirgapViolation,
				Path:    filepath.ToSlash(rel),
				Message: fmt.Sprintf("private governance artifact %q detected inside engagement/codebase/", filepath.ToSlash(rel)),
			})
		}
		return nil
	})
}

func auditGoCore(absDir string, report *AuditReport) {
	goModPath := filepath.Join(absDir, "go.mod")
	if raw, err := os.ReadFile(goModPath); err == nil {
		report.FilesChecked++
		if requireDirectiveRe.Match(raw) {
			report.Violations = append(report.Violations, AuditViolation{
				Rule:    "go.zero_deps",
				Reason:  diag.ReasonTopologyMismatch,
				Path:    "go.mod",
				Message: "external require directive found in go.mod",
			})
		}
	}
	if pathExists(filepath.Join(absDir, "go.sum")) {
		report.Violations = append(report.Violations, AuditViolation{
			Rule:    "go.zero_deps",
			Reason:  diag.ReasonTopologyMismatch,
			Path:    "go.sum",
			Message: "go.sum must not exist under zero-dependency invariant",
		})
	}

	// Zero os.Exit under internal/
	internalDir := filepath.Join(absDir, "internal")
	if isDir(internalDir) {
		var goFiles []string
		_ = filepath.WalkDir(internalDir, func(path string, d fs.DirEntry, err error) error {
			if err == nil && !d.IsDir() && strings.HasSuffix(d.Name(), ".go") {
				goFiles = append(goFiles, path)
			}
			return nil
		})
		sort.Strings(goFiles)
		for _, f := range goFiles {
			raw, err := os.ReadFile(f)
			if err != nil {
				continue
			}
			report.FilesChecked++
			cleaned := stripGoCommentsAndStrings(string(raw))
			if osExitCallRe.MatchString(cleaned) {
				rel, _ := filepath.Rel(absDir, f)
				report.Violations = append(report.Violations, AuditViolation{
					Rule:    "go.no_os_exit_internal",
					Reason:  diag.ReasonTopologyMismatch,
					Path:    filepath.ToSlash(rel),
					Message: "forbidden os.Exit call under internal/",
				})
			}
		}
	}

	// DSM architectural modularity check (Parnas / Steward / MacCormack Propagation Cost)
	if modRep, mErr := guard.AnalyzeGoModularity(absDir); mErr == nil && modRep.PackageCount > 0 {
		if modRep.HasCycle {
			report.Violations = append(report.Violations, AuditViolation{
				Rule:    "arch.package_cycle",
				Reason:  diag.ReasonArchCycle,
				Path:    "internal/",
				Message: fmt.Sprintf("circular internal/ package dependency detected: %s", strings.Join(modRep.CyclePackages, ", ")),
			})
		}
		if modRep.PackageCount > guard.MaxInternalFlatPackages {
			report.Violations = append(report.Violations, AuditViolation{
				Rule:    "arch.internal_package_cap",
				Reason:  diag.ReasonTopologyMismatch,
				Path:    "internal/",
				Message: fmt.Sprintf("flat internal/ package count %d exceeds ADR 0003 ceiling %d (apply categorical grouping)", modRep.PackageCount, guard.MaxInternalFlatPackages),
			})
		}
		if modRep.PackageCount >= 4 && modRep.PropagationCost > guard.MaxPropagationCost {
			report.Violations = append(report.Violations, AuditViolation{
				Rule:    "arch.high_propagation_cost",
				Reason:  diag.ReasonTopologyMismatch,
				Path:    "internal/",
				Message: fmt.Sprintf("DSM propagation cost %.2f exceeds %.2f across %d internal/ packages", modRep.PropagationCost, guard.MaxPropagationCost, modRep.PackageCount),
			})
		}
	}

	// Zero //go:embed referencing constitution or skills under cmd/ and internal/
	for _, rootName := range []string{"cmd", "internal"} {
		dir := filepath.Join(absDir, rootName)
		if !isDir(dir) {
			continue
		}
		_ = filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() || !strings.HasSuffix(d.Name(), ".go") {
				return nil
			}
			raw, rErr := os.ReadFile(path)
			if rErr != nil {
				return nil
			}
			lines := strings.Split(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\n")
			for idx, line := range lines {
				if embedConstitutionRe.MatchString(line) {
					rel, _ := filepath.Rel(absDir, path)
					report.Violations = append(report.Violations, AuditViolation{
						Rule:    "go.no_embed_constitution",
						Reason:  diag.ReasonTopologyMismatch,
						Path:    filepath.ToSlash(rel),
						Message: fmt.Sprintf("line %d: forbidden //go:embed referencing constitution or skills", idx+1),
					})
				}
			}
			return nil
		})
	}
}

func auditMarkdown(absDir string, report *AuditReport) {
	subRep, err := guard.ValidateMarkdownTree(absDir)
	if err != nil {
		report.Violations = append(report.Violations, AuditViolation{
			Rule:    "backmatter.scan_error",
			Reason:  diag.ReasonBackmatterInvalid,
			Message: err.Error(),
		})
		return
	}
	report.FilesChecked += subRep.CheckedFiles
	for _, v := range subRep.Violations {
		reason := v.Reason
		if reason == "" {
			reason = diag.ReasonBackmatterInvalid
		}
		report.Violations = append(report.Violations, AuditViolation{
			Rule:    v.Rule,
			Reason:  reason,
			Path:    v.Path,
			Message: v.Message,
		})
	}
}

func stripGoCommentsAndStrings(src string) string {
	var out strings.Builder
	n := len(src)
	for i := 0; i < n; {
		c := src[i]
		var nxt byte
		if i+1 < n {
			nxt = src[i+1]
		}
		switch {
		case c == '/' && nxt == '/':
			i += 2
			for i < n && src[i] != '\n' {
				i++
			}
		case c == '/' && nxt == '*':
			i += 2
			for i+1 < n && !(src[i] == '*' && src[i+1] == '/') {
				i++
			}
			i += 2
		case c == '"':
			i++
			for i < n {
				if src[i] == '\\' {
					i += 2
				} else if src[i] == '"' {
					i++
					break
				} else {
					i++
				}
			}
			out.WriteString(`""`)
		case c == '`':
			i++
			for i < n && src[i] != '`' {
				i++
			}
			i++
			out.WriteString("``")
		default:
			out.WriteByte(c)
			i++
		}
	}
	return out.String()
}
