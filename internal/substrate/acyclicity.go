package substrate

import (
	"fmt"
	"os"
	"regexp"
	"strings"

	"github.com/brontesiastudio/galdra/internal/diag"
)

var (
	makeTargetRe = regexp.MustCompile(`^([a-zA-Z0-9_.-]+)\s*:`)
	galdraCallRe = regexp.MustCompile(`(?:^|[\s;|&(])(?:\./cmd/galdra|galdra)(?:$|[\s;|&)])`)
)

var leafMakefileTargets = map[string]bool{
	"fmt":   true,
	"vet":   true,
	"test":  true,
	"build": true,
	"dist":  true,
}

// CheckMakefileAcyclicity verifies that leaf Makefile targets (fmt, vet, test,
// build, dist) never invoke galdra recursively.
func CheckMakefileAcyclicity(makefilePath string) ([]AuditViolation, error) {
	raw, err := os.ReadFile(makefilePath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}

	var violations []AuditViolation
	currentTarget := ""
	lines := strings.Split(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\n")
	for i, line := range lines {
		if strings.HasPrefix(line, "\t") {
			if !leafMakefileTargets[currentTarget] {
				continue
			}
			recipe := strings.TrimSpace(line)
			if idx := strings.Index(recipe, "#"); idx >= 0 {
				recipe = recipe[:idx]
			}
			// Allow go build -o .../galdra ./cmd/galdra (building the binary is not invoking it).
			if strings.Contains(recipe, "go build") {
				continue
			}
			if galdraCallRe.MatchString(recipe) {
				violations = append(violations, AuditViolation{
					Rule:    "substrate.acyclicity",
					Reason:  diag.ReasonTopologyMismatch,
					Path:    "Makefile",
					Message: fmt.Sprintf("line %d: leaf target %q must not invoke galdra recursively", i+1, currentTarget),
				})
			}
			continue
		}
		if m := makeTargetRe.FindStringSubmatch(line); m != nil {
			currentTarget = m[1]
		} else if strings.TrimSpace(line) == "" {
			currentTarget = ""
		}
	}
	return violations, nil
}

// MakefileHasTarget reports whether makefilePath defines target.
func MakefileHasTarget(makefilePath, target string) bool {
	raw, err := os.ReadFile(makefilePath)
	if err != nil {
		return false
	}
	for _, line := range strings.Split(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\n") {
		if m := makeTargetRe.FindStringSubmatch(line); m != nil && m[1] == target {
			return true
		}
	}
	return false
}
