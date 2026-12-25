// Formal mathematics, complexity equation, and Lean 4 theorem extraction for PR layers.
package pr

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

// FormalSummary captures extracted mathematical invariants, complexity bounds, and Lean 4 theorems.
type FormalSummary struct {
	Equations      []string `json:"equations,omitempty"`
	LeanTheorems   []string `json:"lean_theorems,omitempty"`
	PRLeanFiles    []string `json:"pr_lean_files,omitempty"`
	SourceContract string   `json:"source_contract,omitempty"`
}

var (
	formalHeadings = []string{"formal", "theorem", "complexity", "equation", "invariant"}
	formalMarkers  = []string{"Theta(", "Θ(", "O(", "$$", "<=", ">=", "T_", "W(", "FPR", "FNR"}
	leanTheoremRe  = regexp.MustCompile(`^\s*theorem\s+([A-Za-z_][A-Za-z0-9_']*)`)
)

// ExtractFormalSummary extracts formal equations from contractPath and Lean 4 theorems from proofs/.
func ExtractFormalSummary(repoDir, contractPath string) FormalSummary {
	out := FormalSummary{SourceContract: contractPath}
	if repoDir == "" {
		return out
	}
	out.Equations = extractEquationsFromContracts(repoDir, []string{contractPath})
	proofsDir, seenThm := filepath.Join(repoDir, "proofs"), map[string]bool{}
	prefix := filepath.ToSlash(proofsDir) + "/"
	_ = filepath.WalkDir(proofsDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(strings.ToLower(d.Name()), ".lean") {
			return nil
		}
		if data, rErr := os.ReadFile(path); rErr == nil {
			label := strings.TrimPrefix(filepath.ToSlash(path), prefix)
			for _, line := range splitNonEmptyLines(string(data)) {
				if m := leanTheoremRe.FindStringSubmatch(line); len(m) == 2 && !seenThm[label+":"+m[1]] {
					seenThm[label+":"+m[1]] = true
					out.LeanTheorems = append(out.LeanTheorems, label+":"+m[1])
				}
			}
		}
		return nil
	})
	slices.Sort(out.LeanTheorems)
	return out
}

func extractEquationsFromContracts(repoDir string, contractPaths []string) []string {
	seen, eqs := map[string]bool{}, []string{}
	for _, contractPath := range contractPaths {
		if contractPath == "" {
			continue
		}
		data, err := os.ReadFile(filepath.Join(repoDir, filepath.FromSlash(contractPath)))
		if err != nil {
			continue
		}
		inSec, inFence := false, false
		for _, trim := range splitNonEmptyLines(string(data)) {
			if strings.HasPrefix(trim, "```") || strings.HasPrefix(trim, "~~~") {
				inFence = !inFence
			} else if !inFence && (strings.HasPrefix(trim, "## ") || strings.HasPrefix(trim, "### ")) {
				low := strings.ToLower(trim)
				inSec = slices.ContainsFunc(formalHeadings, func(h string) bool { return strings.Contains(low, h) })
			} else if inSec && !strings.HasPrefix(trim, "#") && !strings.HasPrefix(trim, ">") &&
				slices.ContainsFunc(formalMarkers, func(m string) bool { return strings.Contains(trim, m) }) {
				if c := trimToCols(strings.Join(strings.Fields(strings.TrimLeft(trim, "-* ")), " "), 140); c != "" && !seen[c] {
					seen[c] = true
					if eqs = append(eqs, c); len(eqs) >= 8 {
						return eqs
					}
				}
			}
		}
	}
	return eqs
}

// FormatFormalBlock renders FormalSummary as a 52-col-safe Markdown section or plain-text [formal] lines.
func FormatFormalBlock(f FormalSummary, markdown bool) string {
	if len(f.Equations) == 0 && len(f.LeanTheorems) == 0 {
		return ""
	}
	var b strings.Builder
	if !markdown {
		for _, eq := range f.Equations {
			b.WriteString("  [formal] " + eq + "\n")
		}
		if len(f.LeanTheorems) > 0 {
			b.WriteString("  [formal | lean] " + strings.Join(f.LeanTheorems, ", ") + "\n")
		}
		return b.String()
	}
	heading := "\n#### Layer [FORMAL] — Verified Proofs\n\n"
	if len(f.Equations) > 0 {
		heading = "\n#### Layer [FORMAL] — Theorems & Bounds\n\n"
	}
	b.WriteString(heading)
	for _, eq := range f.Equations {
		b.WriteString("- " + eq + "\n")
	}
	if len(f.LeanTheorems) == 0 {
		return b.String()
	}
	byFile, order := map[string][]string{}, []string{}
	for _, item := range f.LeanTheorems {
		file, thm, ok := strings.Cut(item, ":")
		if !ok {
			file, thm = "proofs", item
		}
		if _, exists := byFile[file]; !exists {
			order = append(order, file)
		}
		byFile[file] = append(byFile[file], thm)
	}
	prSet := map[string]bool{}
	for _, pf := range f.PRLeanFiles {
		prSet[filepath.Base(filepath.ToSlash(pf))] = true
	}
	baseCount, baseParts := 0, []string{}
	for _, file := range order {
		thms := byFile[file]
		if len(prSet) > 0 && !prSet[filepath.Base(file)] {
			baseCount += len(thms)
			baseParts = append(baseParts, fmt.Sprintf("%s:%d", file, len(thms)))
			continue
		}
		tag := ""
		if prSet[filepath.Base(file)] {
			tag = " [PR]"
		}
		fmt.Fprintf(&b, "- `%s`%s (%d):\n", file, tag, len(thms))
		for _, thm := range thms {
			fmt.Fprintf(&b, "  - `%s`\n", thm)
		}
	}
	if baseCount > 0 {
		fmt.Fprintf(&b, "- Baseline proofs (%d): %s\n", baseCount, strings.Join(baseParts, ", "))
	}
	return b.String()
}
