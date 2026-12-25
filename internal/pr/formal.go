// Formal mathematics, complexity equation, and Lean 4 theorem extraction for PR layers.
package pr

import (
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
	SourceContract string   `json:"source_contract,omitempty"`
}

var (
	formalHeadings = []string{"formal", "theorem", "complexity", "equation", "invariant", "gate"}
	formalMarkers  = []string{"Theta(", "Θ(", "O(", "$$", "<=", ">=", "T_", "W(", "FPR", "FNR"}
	leanTheoremRe  = regexp.MustCompile(`^\s*theorem\s+([A-Za-z_][A-Za-z0-9_']*)`)
)

// ExtractFormalSummary extracts formal equations from contractPath and Lean 4 theorems from proofs/.
func ExtractFormalSummary(repoDir, contractPath string) FormalSummary {
	out := FormalSummary{SourceContract: contractPath}
	if repoDir == "" {
		return out
	}
	if data, err := os.ReadFile(filepath.Join(repoDir, filepath.FromSlash(contractPath))); contractPath != "" && err == nil {
		seen, inSec, inFence := map[string]bool{}, false, false
		for _, trim := range splitNonEmptyLines(string(data)) {
			if strings.HasPrefix(trim, "\x60\x60\x60") || strings.HasPrefix(trim, "~~~") {
				inFence = !inFence
			} else if !inFence && (strings.HasPrefix(trim, "## ") || strings.HasPrefix(trim, "### ")) {
				low := strings.ToLower(trim)
				inSec = slices.ContainsFunc(formalHeadings, func(h string) bool { return strings.Contains(low, h) })
			} else if inSec && !strings.HasPrefix(trim, "#") && !strings.HasPrefix(trim, ">") &&
				slices.ContainsFunc(formalMarkers, func(m string) bool { return strings.Contains(trim, m) }) {
				if c := trimToCols(strings.Join(strings.Fields(strings.TrimLeft(trim, "-* ")), " "), 140); c != "" && !seen[c] {
					seen[c] = true
					if out.Equations = append(out.Equations, c); len(out.Equations) >= 8 {
						break
					}
				}
			}
		}
	}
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

// FormatFormalBlock renders FormalSummary as a Markdown section or plain-text [formal] lines.
func FormatFormalBlock(f FormalSummary, markdown bool) string {
	if len(f.Equations) == 0 && len(f.LeanTheorems) == 0 {
		return ""
	}
	var b strings.Builder
	prefix, leanFmt, sep := "  [formal] ", "  [formal | lean] %s\n", ", "
	if markdown {
		b.WriteString("\n#### Layer [FORMAL] — Minimum Theorems & Complexity\n\n")
		prefix, leanFmt, sep = "- ", "- **Lean 4 Proofs:** \x60%s\x60\n", "\x60, \x60"
	}
	for _, eq := range f.Equations {
		b.WriteString(prefix + eq + "\n")
	}
	if len(f.LeanTheorems) > 0 {
		b.WriteString(strings.Replace(leanFmt, "%s", strings.Join(f.LeanTheorems, sep), 1))
	}
	return b.String()
}
