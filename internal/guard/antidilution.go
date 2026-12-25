package guard

import (
	"context"
	"fmt"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/brontesiastudio/galdra/internal/diag"
	"github.com/brontesiastudio/galdra/internal/gitx"
)

var (
	leanBypassRe   = regexp.MustCompile(`(?:\b(?:sorry|admit)\b|(?:^|\s)axiom\s+)`)
	leanBlockRe    = regexp.MustCompile(`/-.*?-/`)
	nolintRe       = regexp.MustCompile(`//\s*nolint\b`)
	ciBypassRe     = regexp.MustCompile(`(?:--no-verify\b|--unproved\b|continue-on-error\s*:\s*true\b)`)
	scriptBypassRe = regexp.MustCompile(`--proceed-anyway\b`)
	testFuncRe     = regexp.MustCompile(`^func\s+(Test[A-Za-z0-9_]*)\s*\(`)
)

func adViolation(label, path, msg string) Violation {
	return Violation{Rule: "guard.anti_dilution", Reason: diag.ReasonAntiDilution, Path: path, Message: fmt.Sprintf("%s: %s", label, msg)}
}

// checkAntiDilution enforces P-18 fail-closed anti-dilution invariants on
// staged and range unified diffs: (a) Lean proof bypasses, (b) CI/hook/Go
// bypass flags and //nolint suppressions, and (c) silent Go test deletion.
func checkAntiDilution(ctx context.Context, git *gitx.GitRunner, label string, entries []diffEntry, diffArgs []string) []Violation {
	diffs, globalAdded, deletedProd := make(map[int]string, len(entries)), map[string]int{}, map[string]bool{}
	for i, e := range entries {
		p := filepath.ToSlash(e.NewPath)
		if strings.HasPrefix(e.Status, "D") && strings.HasSuffix(p, ".go") && !strings.HasSuffix(p, "_test.go") {
			deletedProd[p] = true
		}
		if e.Status == "R100" || e.Status == "C100" || (!isLeanProof(p) && !isBypassTarget(p) && !strings.HasSuffix(p, "_test.go")) {
			continue
		}
		diffs[i] = fileUnifiedDiff(ctx, git, diffArgs, e)
		if strings.HasSuffix(p, "_test.go") {
			_, added := extractTestFuncDeltas(diffs[i])
			for _, n := range added {
				globalAdded[n]++
			}
		}
	}
	var out []Violation
	for i, e := range entries {
		raw, p := diffs[i], filepath.ToSlash(e.NewPath)
		if raw == "" {
			continue
		}
		if !strings.HasPrefix(e.Status, "D") && isLeanProof(p) {
			out = append(out, scanLeanProofBypass(label, p, raw)...)
		}
		if !strings.HasPrefix(e.Status, "D") && isBypassTarget(p) {
			out = append(out, scanBypassInjection(label, p, raw)...)
		}
		if strings.HasSuffix(p, "_test.go") {
			if strings.HasPrefix(e.Status, "D") && deletedProd[strings.TrimSuffix(p, "_test.go")+".go"] {
				continue
			}
			out = append(out, scanSilentTestDeletion(label, p, raw, globalAdded)...)
		}
	}
	return out
}

func isLeanProof(p string) bool {
	return strings.HasPrefix(p, "proofs/") && strings.HasSuffix(p, ".lean")
}

func isBypassTarget(p string) bool {
	if p == "internal/guard/antidilution.go" || strings.HasSuffix(p, "_test.go") {
		return false
	}
	if strings.HasPrefix(p, ".githooks/") || (strings.HasPrefix(p, ".github/workflows/") && (strings.HasSuffix(p, ".yml") || strings.HasSuffix(p, ".yaml"))) {
		return true
	}
	if strings.HasPrefix(p, "scripts/") && strings.HasSuffix(p, ".sh") {
		return !strings.HasPrefix(filepath.Base(p), "test-")
	}
	return strings.HasSuffix(p, ".go")
}

func scanLeanProofBypass(label, p, unified string) []Violation {
	var out []Violation
	for _, line := range strings.Split(strings.ReplaceAll(unified, "\r\n", "\n"), "\n") {
		if !strings.HasPrefix(line, "+") || strings.HasPrefix(line, "+++") {
			continue
		}
		code := leanBlockRe.ReplaceAllString(line[1:], "")
		if idx := strings.Index(code, "--"); idx >= 0 {
			code = code[:idx]
		}
		if t := strings.TrimSpace(code); t != "" && !strings.HasPrefix(t, "/-") && !strings.HasPrefix(t, "*") {
			if m := leanBypassRe.FindString(t); m != "" {
				out = append(out, adViolation(label, p, fmt.Sprintf("Lean proof bypass %q added in %q", strings.TrimSpace(m), p)))
			}
		}
	}
	return out
}

func scanBypassInjection(label, p, unified string) []Violation {
	isGo := strings.HasSuffix(p, ".go")
	var out []Violation
	for _, line := range strings.Split(strings.ReplaceAll(unified, "\r\n", "\n"), "\n") {
		if !strings.HasPrefix(line, "+") || strings.HasPrefix(line, "+++") {
			continue
		}
		t := strings.TrimSpace(line[1:])
		if isGo && nolintRe.MatchString(t) {
			out = append(out, adViolation(label, p, fmt.Sprintf("linter suppression //nolint added in %q", p)))
			continue
		}
		if t == "" || (!isGo && strings.HasPrefix(t, "#")) || (isGo && strings.HasPrefix(t, "//")) {
			continue
		}
		if m := ciBypassRe.FindString(t); m != "" {
			out = append(out, adViolation(label, p, fmt.Sprintf("verification bypass %q added in %q", strings.TrimSpace(m), p)))
		} else if !isGo {
			if m := scriptBypassRe.FindString(t); m != "" {
				out = append(out, adViolation(label, p, fmt.Sprintf("verification bypass %q added in %q", strings.TrimSpace(m), p)))
			}
		}
	}
	return out
}

func scanSilentTestDeletion(label, p, unified string, globalAdded map[string]int) []Violation {
	rem, add := extractTestFuncDeltas(unified)
	if len(rem) == 0 || len(add) >= len(rem) {
		return nil
	}
	localAdd := make(map[string]int, len(add))
	for _, n := range add {
		localAdd[n]++
	}
	var dropped []string
	for _, n := range rem {
		if localAdd[n] > 0 {
			localAdd[n]--
		} else if globalAdded[n] == 0 {
			dropped = append(dropped, n)
		}
	}
	if len(dropped) == 0 {
		return nil
	}
	return []Violation{adViolation(label, p, fmt.Sprintf("silent test deletion in %q (removed: %s)", p, strings.Join(dropped, ", ")))}
}

func extractTestFuncDeltas(unified string) (rem, add []string) {
	for _, line := range strings.Split(strings.ReplaceAll(unified, "\r\n", "\n"), "\n") {
		if strings.HasPrefix(line, "---") || strings.HasPrefix(line, "+++") {
			continue
		}
		if strings.HasPrefix(line, "-") {
			if m := testFuncRe.FindStringSubmatch(strings.TrimSpace(line[1:])); len(m) == 2 {
				rem = append(rem, m[1])
			}
		} else if strings.HasPrefix(line, "+") {
			if m := testFuncRe.FindStringSubmatch(strings.TrimSpace(line[1:])); len(m) == 2 {
				add = append(add, m[1])
			}
		}
	}
	return rem, add
}
