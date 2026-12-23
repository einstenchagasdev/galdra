package guard

import (
	"fmt"
	"strings"

	"github.com/brontesiastudio/galdra/internal/diag"
)

// checkCriticSealIntegrity enforces Power 3 Judiciary soundness on sealed *-prx.md:
// non-empty log, terminal verdict == PASS, empty blocking_findings, and zero
// locally executable UNCERTIFIED gaps (strictly post-push remote CI allowed).
func checkCriticSealIntegrity(label, relPath, content string) []Violation {
	lines := extractCriticVerdictLines(content)
	if len(lines) == 0 {
		return []Violation{{
			Rule:    "guard.critic_seal_integrity",
			Reason:  diag.ReasonCriticSealInvalid,
			Path:    relPath,
			Message: fmt.Sprintf("%s: sealed receipt %q lacks a '## Critic Verdict Log' section", label, relPath),
		}}
	}
	var terminalVerdict, section string
	var blockingItems, uncertifiedItems []string
	for _, line := range lines {
		if strings.HasPrefix(line, "```") {
			continue
		}
		if strings.HasPrefix(line, "- attempt:") || strings.HasPrefix(line, "attempt:") {
			terminalVerdict, section, blockingItems, uncertifiedItems = "", "", nil, nil
			continue
		}
		switch {
		case strings.HasPrefix(line, "verdict:"):
			terminalVerdict, section = strings.TrimSpace(strings.TrimPrefix(line, "verdict:")), ""
		case strings.HasPrefix(line, "blocking_findings:") || strings.HasPrefix(line, "findings:"):
			rest := strings.TrimSpace(line[strings.Index(line, ":")+1:])
			section = "blocking"
			if rest == "[]" {
				section = ""
			} else if rest != "" {
				blockingItems = append(blockingItems, rest)
			}
		case strings.HasPrefix(line, "uncertified:"):
			rest := strings.TrimSpace(strings.TrimPrefix(line, "uncertified:"))
			section = "uncertified"
			if rest == "[]" {
				section = ""
			} else if rest != "" {
				uncertifiedItems = append(uncertifiedItems, rest)
			}
		case strings.HasPrefix(line, "- "):
			item := strings.Trim(strings.TrimSpace(line[2:]), `"'`)
			if section == "blocking" {
				blockingItems = append(blockingItems, item)
			} else if section == "uncertified" {
				uncertifiedItems = append(uncertifiedItems, item)
			}
		case strings.Contains(line, ":"):
			section = ""
		}
	}
	var out []Violation
	if terminalVerdict != "PASS" {
		out = append(out, Violation{Rule: "guard.critic_seal_integrity", Reason: diag.ReasonCriticSealInvalid, Path: relPath,
			Message: fmt.Sprintf("%s: sealed receipt %q terminal Critic verdict is %q (must be PASS; bounce back to Dev)", label, relPath, terminalVerdict)})
	}
	if len(blockingItems) > 0 {
		out = append(out, Violation{Rule: "guard.critic_seal_integrity", Reason: diag.ReasonCriticSealInvalid, Path: relPath,
			Message: fmt.Sprintf("%s: sealed receipt %q has %d unresolved blocking finding(s)", label, relPath, len(blockingItems))})
	}
	for _, item := range uncertifiedItems {
		if !isAllowedRemoteUncertified(item) {
			out = append(out, Violation{Rule: "guard.critic_seal_integrity", Reason: diag.ReasonCriticSealInvalid, Path: relPath,
				Message: fmt.Sprintf("%s: sealed receipt %q contains locally testable UNCERTIFIED gap %q (must emit FAIL_IMPL and bounce back to Dev)", label, relPath, item)})
		}
	}
	return out
}

func isAllowedRemoteUncertified(item string) bool {
	low := strings.ToLower(item)
	hasRemote := strings.Contains(low, "remote") || strings.Contains(low, "github actions") ||
		strings.Contains(low, "post-push") || strings.Contains(low, "slsa")
	hasLocalGap := strings.Contains(low, "local") || strings.Contains(low, "pre-authoring") ||
		strings.Contains(low, "harness") || strings.Contains(low, "not included") || strings.Contains(low, "not yet written")
	return hasRemote && !hasLocalGap
}
