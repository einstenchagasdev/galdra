package guard

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"

	"github.com/brontesiastudio/galdra/internal/diag"
	"github.com/brontesiastudio/galdra/internal/gitx"
)

// SemVer4 represents a 4-part Galdra odometer coordinate (a, b, c, d).
type SemVer4 struct{ A, B, C, D int }

// OdometerKind classifies a legal Galdra odometer state transition.
type OdometerKind string

const (
	OdometerStepD  OdometerKind = "step_d"
	OdometerSealD  OdometerKind = "seal_d"
	OdometerPatchC OdometerKind = "patch_c"
	OdometerMinorB OdometerKind = "minor_b"
	OdometerMajorA OdometerKind = "major_a"
)

// ValidateOdometerTransition verifies that (from -> to) obeys the deterministic
// 4-part SemVer odometer state machine for the declared transition kind.
func ValidateOdometerTransition(from, to SemVer4, kind OdometerKind) error {
	if from.A < 0 || from.B < 0 || from.C < 0 || from.D < 0 || to.A < 0 || to.B < 0 || to.C < 0 || to.D < 0 {
		return fmt.Errorf("odometer coordinates must be non-negative: %v -> %v", from, to)
	}
	var ok bool
	switch kind {
	case OdometerStepD:
		ok = to == SemVer4{from.A, from.B, from.C, from.D + 1}
	case OdometerSealD:
		ok = from.D >= 1 && to == SemVer4{from.A, from.B, from.C, 0}
	case OdometerPatchC:
		ok = from.D == 0 && to.A == from.A && to.B == from.B && to.C == from.C+1 && (to.D == 0 || to.D == 1)
	case OdometerMinorB:
		ok = from.D == 0 && to.A == from.A && to.B == from.B+1 && to.C == 0 && (to.D == 0 || to.D == 1)
	case OdometerMajorA:
		ok = from.D == 0 && to == SemVer4{from.A + 1, 0, 0, 0}
	default:
		return fmt.Errorf("unknown odometer transition kind %q", kind)
	}
	if !ok {
		return fmt.Errorf("illegal %s transition: %d.%d.%d.%d -> %d.%d.%d.%d", kind, from.A, from.B, from.C, from.D, to.A, to.B, to.C, to.D)
	}
	return nil
}

// PhiInput holds Smith-Reinertsen WSJF/CD3 parameters for dynamic queue scheduling.
type PhiInput struct {
	Value, Urgency, RiskReduction, Effort float64
	DAGReady                              bool
}

// PhiScore returns (Value + Urgency + RiskReduction) / Effort, or 0 if Effort <= 0.
func PhiScore(x PhiInput) float64 {
	if x.Effort <= 0 {
		return 0
	}
	return (x.Value + x.Urgency + x.RiskReduction) / x.Effort
}

// ShouldPreempt reports whether DAG-ready candidate x strictly beats y by positive hysteresis h.
func ShouldPreempt(x, y PhiInput, hysteresis float64) bool {
	return x.DAGReady && hysteresis > 0 && PhiScore(x) > PhiScore(y)+hysteresis
}

// checkStgPrxFSM verifies the stg -> prx dyad, frozen contract mutability, SHA-256 receipt
// binding, and monotonic Critic Verdict Log attempt progression (1..3, no attempts after PASS).
func checkStgPrxFSM(ctx context.Context, git *gitx.GitRunner, repoDir, newRef, label, relPath, prxContent string) []Violation {
	if !strings.HasPrefix(relPath, "stg-prx-graphs/") || !strings.HasSuffix(relPath, "-prx.md") {
		return nil
	}
	stgBlob, err := readTargetContent(ctx, git, repoDir, newRef, strings.TrimSuffix(relPath, "-prx.md")+"-stg.md")
	return validateStgPrxFSM(label, relPath, prxContent, stgBlob, err == nil)
}

func validateStgPrxFSM(label, relPath, prxContent, stgContent string, stgExists bool) []Violation {
	var out []Violation
	addV := func(msg string) {
		out = append(out, Violation{Rule: "guard.stg_prx_fsm", Reason: diag.ReasonFSMTransitionInvalid, Path: relPath, Message: msg})
	}
	var actualHex string
	if !stgExists {
		addV(fmt.Sprintf("%s: receipt %q missing sibling frozen contract", label, relPath))
	} else {
		if mut := Mutability(stgContent); mut != "frozen" {
			addV(fmt.Sprintf("%s: sibling contract for %q has mutability=%q (must be frozen)", label, relPath, mut))
		}
		actualHex = fmt.Sprintf("%x", sha256.Sum256([]byte(stgContent)))
	}
	prevAttempt, seenPass := 0, false
	for _, line := range extractCriticVerdictLines(prxContent) {
		switch {
		case strings.HasPrefix(line, "- attempt:") || strings.HasPrefix(line, "attempt:"):
			n, err := strconv.Atoi(strings.TrimSpace(line[strings.Index(line, ":")+1:]))
			if seenPass {
				addV(fmt.Sprintf("%s: receipt %q records attempt %d after terminal PASS", label, relPath, n))
			} else if err != nil || n != prevAttempt+1 || n > 3 {
				addV(fmt.Sprintf("%s: receipt %q has non-monotonic or >3 attempt %q (expected %d)", label, relPath, line, prevAttempt+1))
			}
			prevAttempt = n
		case strings.HasPrefix(line, "verdict:"):
			if strings.Trim(strings.TrimSpace(strings.TrimPrefix(line, "verdict:")), `"'`) == "PASS" {
				seenPass = true
			}
		case strings.HasPrefix(line, "stg_sha256:"):
			d := strings.ToLower(strings.Trim(strings.TrimSpace(strings.TrimPrefix(line, "stg_sha256:")), `"'`))
			if _, err := hex.DecodeString(d); len(d) == 64 && err == nil && actualHex != "" && d != actualHex {
				addV(fmt.Sprintf("%s: receipt %q stg_sha256=%s does not match sibling contract sha256=%s", label, relPath, d, actualHex))
			}
		}
	}
	return out
}
