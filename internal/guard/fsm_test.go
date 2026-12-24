package guard

import (
	"crypto/sha256"
	"fmt"
	"strings"
	"testing"
)

func TestValidateOdometerTransition(t *testing.T) {
	valid := []struct {
		name     string
		from, to SemVer4
		kind     OdometerKind
	}{
		{"step_d_from_0", SemVer4{1, 2, 0, 0}, SemVer4{1, 2, 0, 1}, OdometerStepD},
		{"step_d_inc", SemVer4{1, 2, 0, 7}, SemVer4{1, 2, 0, 8}, OdometerStepD},
		{"seal_d", SemVer4{1, 2, 0, 8}, SemVer4{1, 2, 0, 0}, OdometerSealD},
		{"patch_c_zero", SemVer4{1, 2, 0, 0}, SemVer4{1, 2, 1, 0}, OdometerPatchC},
		{"patch_c_hotfix_slice", SemVer4{1, 2, 0, 0}, SemVer4{1, 2, 1, 1}, OdometerPatchC},
		{"minor_b_zero", SemVer4{1, 2, 3, 0}, SemVer4{1, 3, 0, 0}, OdometerMinorB},
		{"minor_b_slice", SemVer4{1, 2, 3, 0}, SemVer4{1, 3, 0, 1}, OdometerMinorB},
		{"major_a", SemVer4{1, 2, 3, 0}, SemVer4{2, 0, 0, 0}, OdometerMajorA},
	}
	for _, tc := range valid {
		if err := ValidateOdometerTransition(tc.from, tc.to, tc.kind); err != nil {
			t.Errorf("%s: unexpected error: %v", tc.name, err)
		}
	}

	invalid := []struct {
		name     string
		from, to SemVer4
		kind     OdometerKind
	}{
		{"step_d_skip", SemVer4{1, 2, 0, 1}, SemVer4{1, 2, 0, 3}, OdometerStepD},
		{"step_d_mutates_b", SemVer4{1, 2, 0, 1}, SemVer4{1, 3, 0, 2}, OdometerStepD},
		{"seal_d_from_zero", SemVer4{1, 2, 0, 0}, SemVer4{1, 2, 0, 0}, OdometerSealD},
		{"patch_c_unsealed", SemVer4{1, 2, 0, 2}, SemVer4{1, 2, 1, 0}, OdometerPatchC},
		{"minor_b_unsealed", SemVer4{1, 2, 0, 1}, SemVer4{1, 3, 0, 0}, OdometerMinorB},
		{"major_a_dirty_minor", SemVer4{1, 2, 0, 0}, SemVer4{2, 1, 0, 0}, OdometerMajorA},
		{"negative_coord", SemVer4{1, -1, 0, 0}, SemVer4{1, -1, 0, 1}, OdometerStepD},
		{"unknown_kind", SemVer4{1, 2, 0, 0}, SemVer4{1, 2, 0, 1}, OdometerKind("bogus")},
	}
	for _, tc := range invalid {
		if err := ValidateOdometerTransition(tc.from, tc.to, tc.kind); err == nil {
			t.Errorf("%s: expected error for illegal transition %v -> %v", tc.name, tc.from, tc.to)
		}
	}
}

func TestPhiScoreAndShouldPreempt(t *testing.T) {
	if got := PhiScore(PhiInput{Value: 10, Effort: 0}); got != 0 {
		t.Fatalf("expected 0 for zero effort, got %v", got)
	}
	high := PhiInput{Value: 12, Urgency: 6, RiskReduction: 2, Effort: 2, DAGReady: true}
	low := PhiInput{Value: 4, Urgency: 2, RiskReduction: 2, Effort: 2, DAGReady: true}
	blocked := PhiInput{Value: 50, Urgency: 10, Effort: 1, DAGReady: false}
	if !ShouldPreempt(high, low, 1.5) {
		t.Error("expected high to preempt low")
	}
	if ShouldPreempt(low, high, 1.5) || ShouldPreempt(high, high, 0.1) || ShouldPreempt(high, low, 0) || ShouldPreempt(blocked, low, 1.0) {
		t.Error("hysteresis / DAGReady / asymmetry invariant violated")
	}
}

func TestValidateStgPrxFSM(t *testing.T) {
	frozenStg := "# Contract\n<!-- meta:start -->\n```yaml\nmutability: frozen\n```\n<!-- meta:end -->\n"
	draftStg := "# Contract\n<!-- meta:start -->\n```yaml\nmutability: mutable\n```\n<!-- meta:end -->\n"
	goodHex := fmt.Sprintf("%x", sha256.Sum256([]byte(frozenStg)))
	badHex := strings.Repeat("a", 64)

	validPrx := fmt.Sprintf("## Critic Verdict Log\n```yaml\n- attempt: 1\n  stg_sha256: %q\n  verdict: FAIL_IMPL\n- attempt: 2\n  stg_sha256: %q\n  verdict: PASS\n```\n", goodHex, goodHex)
	if vs := validateStgPrxFSM("staged", "stg-prx-graphs/v1/1.2/1.2.0.8-prx.md", validPrx, frozenStg, true); len(vs) != 0 {
		t.Fatalf("expected valid dyad to pass, got %v", vs)
	}
	legacyPrx := "## Critic Verdict Log\n```yaml\nattempt: 1\nstg_sha256_match: true\nverdict: PASS\n```\n"
	if vs := validateStgPrxFSM("staged", "stg-prx-graphs/v1/1.2/1.2.0.2-prx.md", legacyPrx, frozenStg, true); len(vs) != 0 {
		t.Fatalf("expected legacy receipt to pass, got %v", vs)
	}
	if vs := validateStgPrxFSM("staged", "stg-prx-graphs/v1/1.2/1.2.0.8-prx.md", validPrx, "", false); len(vs) == 0 {
		t.Error("expected violation when sibling -stg.md is missing")
	}
	if vs := validateStgPrxFSM("staged", "stg-prx-graphs/v1/1.2/1.2.0.8-prx.md", validPrx, draftStg, true); len(vs) == 0 {
		t.Error("expected violation when sibling -stg.md is not frozen")
	}
	mismatchPrx := fmt.Sprintf("## Critic Verdict Log\n```yaml\nattempt: 1\nstg_sha256: %s\nverdict: PASS\n```\n", badHex)
	if vs := validateStgPrxFSM("staged", "stg-prx-graphs/v1/1.2/1.2.0.8-prx.md", mismatchPrx, frozenStg, true); len(vs) == 0 {
		t.Error("expected violation on stg_sha256 mismatch")
	}
	skipPrx := "## Critic Verdict Log\n```yaml\n- attempt: 1\n  verdict: FAIL_IMPL\n- attempt: 3\n  verdict: PASS\n```\n"
	if vs := validateStgPrxFSM("staged", "stg-prx-graphs/v1/1.2/1.2.0.8-prx.md", skipPrx, frozenStg, true); len(vs) == 0 {
		t.Error("expected violation on non-monotonic attempt jump")
	}
	fourPrx := "## Critic Verdict Log\n```yaml\n- attempt: 1\n  verdict: FAIL_IMPL\n- attempt: 2\n  verdict: FAIL_IMPL\n- attempt: 3\n  verdict: FAIL_IMPL\n- attempt: 4\n  verdict: PASS\n```\n"
	if vs := validateStgPrxFSM("staged", "stg-prx-graphs/v1/1.2/1.2.0.8-prx.md", fourPrx, frozenStg, true); len(vs) == 0 {
		t.Error("expected violation on attempt > 3")
	}
	postPassPrx := "## Critic Verdict Log\n```yaml\n- attempt: 1\n  verdict: PASS\n- attempt: 2\n  verdict: PASS\n```\n"
	if vs := validateStgPrxFSM("staged", "stg-prx-graphs/v1/1.2/1.2.0.8-prx.md", postPassPrx, frozenStg, true); len(vs) == 0 {
		t.Error("expected violation when an attempt follows terminal PASS")
	}
}

func TestSubbranchTopologyAndOperationPurity(t *testing.T) {
	parent, op, coord, ok := ParseSubbranch("sub/release-1.2/d/1.2.0.14-tree-no-abbrev")
	if !ok || parent != "release-1.2" || op != "d" || coord != "1.2.0.14" {
		t.Fatalf("ParseSubbranch(.d) = (%q,%q,%q,%v)", parent, op, coord, ok)
	}
	parentC, opC, coordC, okC := ParseSubbranch("sub/release-1.2/c/1.2.1-fix-fpr")
	if !okC || parentC != "release-1.2" || opC != "c" || coordC != "1.2.1" {
		t.Fatalf("ParseSubbranch(.c) = (%q,%q,%q,%v)", parentC, opC, coordC, okC)
	}
	if _, _, _, bad := ParseSubbranch("sub/release-1.2/x/1.2.0.1-bad"); bad {
		t.Fatal("expected invalid op 'x' to fail ParseSubbranch")
	}

	// .c modification branch adding new production Go file MUST fail closed
	entries := []diffEntry{{Status: "A", NewPath: "internal/pr/newfeature.go"}}
	if vs := ValidateCommitOperationPurity("sub/release-1.2/c/1.2.1-fix-fpr", "staged", entries); len(vs) != 1 || vs[0].Rule != "guard.operation_purity" {
		t.Fatalf("expected operation_purity violation on .c adding new .go, got %+v", vs)
	}
	// .c modification branch modifying .go and adding *_test.go MUST pass
	okEntries := []diffEntry{{Status: "M", NewPath: "internal/pr/preview.go"}, {Status: "A", NewPath: "internal/pr/regression_test.go"}}
	if vs := ValidateCommitOperationPurity("sub/release-1.2/c/1.2.1-fix-fpr", "staged", okEntries); len(vs) != 0 {
		t.Fatalf("expected .c modification + test file to pass, got %+v", vs)
	}
	// .d addition branch adding new production Go file MUST pass
	if vs := ValidateCommitOperationPurity("sub/release-1.2/d/1.2.0.14-tree-hook", "staged", entries); len(vs) != 0 {
		t.Fatalf("expected .d addition branch to allow new .go, got %+v", vs)
	}
}
