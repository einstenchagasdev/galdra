package guard

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"path/filepath"
	"regexp"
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
	OdometerStepC  OdometerKind = "step_c"
	OdometerSealD  OdometerKind = "seal_d"
	OdometerPatchC OdometerKind = "patch_c"
	OdometerMinorB OdometerKind = "minor_b"
	OdometerMajorA OdometerKind = "major_a"
)

// ParseSemVer4 parses a 3-part (a.b.c -> d=0) or 4-part (a.b.c.d) coordinate.
func ParseSemVer4(raw string) (SemVer4, error) {
	parts := strings.Split(strings.TrimSpace(raw), ".")
	if len(parts) != 3 && len(parts) != 4 {
		return SemVer4{}, fmt.Errorf("invalid odometer coordinate %q", raw)
	}
	var vals [4]int
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return SemVer4{}, fmt.Errorf("invalid odometer digit %q in %q", p, raw)
		}
		vals[i] = n
	}
	return SemVer4{A: vals[0], B: vals[1], C: vals[2], D: vals[3]}, nil
}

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
	case OdometerStepC:
		ok = to == SemVer4{from.A, from.B, from.C + 1, from.D}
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

var subbranchRe = regexp.MustCompile(`^sub/([a-z0-9][a-z0-9._-]*)/(c|d)/([0-9]+\.[0-9]+\.[0-9]+(?:\.[0-9]+)?)-[a-z0-9][a-z0-9-]*$`)

// ParseSubbranch parses a canonical grandchild subbranch name:
// sub/<parent-slug>/<c|d>/<coord>-<slug> (e.g. sub/release-1.2/d/1.2.0.14-tree-hook).
func ParseSubbranch(branch string) (parentSlug, op, coord string, ok bool) {
	m := subbranchRe.FindStringSubmatch(strings.TrimSpace(branch))
	if len(m) != 4 {
		return "", "", "", false
	}
	return m[1], m[2], m[3], true
}

func resolveParentBranchName(ctx context.Context, git *gitx.GitRunner, parentSlug string) string {
	candidates := []string{parentSlug}
	if strings.HasPrefix(parentSlug, "release-") {
		candidates = append([]string{"release/" + strings.TrimPrefix(parentSlug, "release-")}, candidates...)
	} else if strings.HasPrefix(parentSlug, "pr-") {
		candidates = append([]string{"pr/" + strings.TrimPrefix(parentSlug, "pr-")}, candidates...)
	}
	for _, c := range candidates {
		if _, err := git.Run(ctx, "rev-parse", "--verify", "--quiet", "refs/heads/"+c); err == nil {
			return c
		}
	}
	return ""
}

// ValidateSubbranchTopology enforces 3-generation Grandparent (main) -> Parent (PR branch)
// -> Grandchild (sub/<parent>/<c|d>/<coord>-<slug>) branch integrity.
func ValidateSubbranchTopology(ctx context.Context, git *gitx.GitRunner, branch string) []Violation {
	if !strings.HasPrefix(branch, "sub/") {
		return nil
	}
	parentSlug, op, coord, ok := ParseSubbranch(branch)
	if !ok {
		return []Violation{{
			Rule:    "guard.subbranch_topology",
			Reason:  diag.ReasonDAGAncestry,
			Message: fmt.Sprintf("subbranch %q must match sub/<parent-slug>/<c|d>/<a.b.c[.d]>-<slug>", branch),
		}}
	}
	parts := strings.Count(coord, ".") + 1
	if op == "d" && parts != 4 {
		return []Violation{{
			Rule:    "guard.subbranch_topology",
			Reason:  diag.ReasonFSMTransitionInvalid,
			Message: fmt.Sprintf("addition subbranch %q (.d) requires 4-part coordinate a.b.c.d, got %q", branch, coord),
		}}
	}
	if sv, err := ParseSemVer4(coord); err == nil {
		if op == "c" {
			if sv.C < 1 || ValidateOdometerTransition(SemVer4{sv.A, sv.B, sv.C - 1, sv.D}, sv, OdometerStepC) != nil {
				return []Violation{{
					Rule:    "guard.odometer_2d_coupling",
					Reason:  diag.ReasonFSMTransitionInvalid,
					Message: fmt.Sprintf("modification subbranch %q (.c) must increment the 3rd odometer digit c >= 1 (2D product odometer), got %q", branch, coord),
				}}
			}
		} else if op == "d" && sv.D >= 1 {
			if err := ValidateOdometerTransition(SemVer4{sv.A, sv.B, sv.C, sv.D - 1}, sv, OdometerStepD); err != nil {
				return []Violation{{
					Rule:    "guard.odometer_2d_coupling",
					Reason:  diag.ReasonFSMTransitionInvalid,
					Message: fmt.Sprintf("addition subbranch %q (.d) failed odometer transition check: %v", branch, err),
				}}
			}
		}
	} else if op == "c" {
		return []Violation{{
			Rule:    "guard.odometer_2d_coupling",
			Reason:  diag.ReasonFSMTransitionInvalid,
			Message: fmt.Sprintf("modification subbranch %q (.c) requires valid odometer coordinate, got %q", branch, coord),
		}}
	}
	if parent := resolveParentBranchName(ctx, git, parentSlug); parent != "" {
		if _, err := git.Run(ctx, "merge-base", "--is-ancestor", parent, "HEAD"); err != nil {
			return []Violation{{
				Rule:    "guard.subbranch_topology",
				Reason:  diag.ReasonDAGAncestry,
				Message: fmt.Sprintf("grandchild subbranch %q does not descend from PR parent branch %q", branch, parent),
			}}
		}
	}
	return nil
}

// ValidateCommitOperationPurity enforces strict separation between .c (modification)
// and .d (addition) subbranches: a .c modification subbranch MUST NOT add net-new
// production Go source files outside *_test.go.
func ValidateCommitOperationPurity(branch, label string, entries []diffEntry) []Violation {
	_, op, _, ok := ParseSubbranch(branch)
	if !ok || op != "c" {
		return nil
	}
	var out []Violation
	for _, e := range entries {
		if !strings.HasPrefix(e.Status, "A") {
			continue
		}
		p := filepath.ToSlash(e.NewPath)
		if strings.HasSuffix(p, ".go") && !strings.HasSuffix(p, "_test.go") {
			out = append(out, Violation{
				Rule:    "guard.operation_purity",
				Reason:  diag.ReasonOperationPurity,
				Path:    p,
				Message: fmt.Sprintf("%s: modification (.c) subbranch %q cannot add new production Go file %q (use a .d addition subbranch)", label, branch, p),
			})
		}
	}
	return out
}

func checkSubbranchOperationPurity(ctx context.Context, git *gitx.GitRunner, branch, label, newRef string, entries []diffEntry) []Violation {
	parentSlug, op, _, ok := ParseSubbranch(branch)
	if !ok || op != "c" {
		return nil
	}
	if label == "staged" {
		return ValidateCommitOperationPurity(branch, label, entries)
	}
	if parent := resolveParentBranchName(ctx, git, parentSlug); parent != "" {
		target := newRef
		if target == "" || target == "INDEX" {
			target = "HEAD"
		}
		if out, err := git.Run(ctx, "diff", "-M", "--name-status", "-z", parent+".."+target); err == nil {
			return ValidateCommitOperationPurity(branch, "subbranch("+parent+".."+target+")", parseNameStatusZ(out))
		}
	}
	return ValidateCommitOperationPurity(branch, label, entries)
}
