package guard

import (
	"strings"
	"testing"
)

func TestEvaluateFlowStateProgressionQ0ToQ7(t *testing.T) {
	s := FlowSnapshot{}
	if got := EvaluateFlowState(s); got != Q0Captured {
		t.Fatalf("expected %s, got %s", Q0Captured, got)
	}

	s.OperationPurityValid = true
	if got := EvaluateFlowState(s); got != Q1Classified {
		t.Fatalf("expected %s, got %s", Q1Classified, got)
	}

	s.CompiledStgCount = 2
	if got := EvaluateFlowState(s); got != Q2Refracted {
		t.Fatalf("expected %s, got %s", Q2Refracted, got)
	}

	s.SealedPrxCount = 1
	if got := EvaluateFlowState(s); got != Q3ExecutingGrandchild {
		t.Fatalf("expected %s, got %s", Q3ExecutingGrandchild, got)
	}

	s.SealedPrxCount = 2
	s.CausalOrderValid = true
	s.MainIsAncestor = true
	if got := EvaluateFlowState(s); got != Q4IntermediateConverged {
		t.Fatalf("expected %s, got %s", Q4IntermediateConverged, got)
	}

	s.IntermediateCIGreen = true
	s.CISha = "abc1234"
	s.HeadSha = "abc1234"
	if got := EvaluateFlowState(s); got != Q5CIGreenIntermediate {
		t.Fatalf("expected %s, got %s", Q5CIGreenIntermediate, got)
	}

	s.PRReviewVerified = true
	if got := EvaluateFlowState(s); got != Q6ReadyForAlakazam {
		t.Fatalf("expected %s, got %s", Q6ReadyForAlakazam, got)
	}

	s.HasAlakazam = true
	if got := EvaluateFlowState(s); got != Q7CanonicalMain {
		t.Fatalf("expected %s, got %s", Q7CanonicalMain, got)
	}
	ok, reasons := CanPromoteToMain(s)
	if !ok || len(reasons) != 0 {
		t.Fatalf("expected CanPromoteToMain=true with 0 reasons, got ok=%v reasons=%v", ok, reasons)
	}
}

func TestCIShaInvalidationDropsQ6ToQ4(t *testing.T) {
	s := FlowSnapshot{
		CompiledStgCount:     2,
		SealedPrxCount:       2,
		CausalOrderValid:     true,
		OperationPurityValid: true,
		MainIsAncestor:       true,
		IntermediateCIGreen:  true,
		CISha:                "deadbeef1",
		HeadSha:              "deadbeef1",
		PRReviewVerified:     true,
		HasAlakazam:          false,
	}
	if got := EvaluateFlowState(s); got != Q6ReadyForAlakazam {
		t.Fatalf("precondition failed: expected %s, got %s", Q6ReadyForAlakazam, got)
	}

	s.HeadSha = "deadbeef2"
	if got := EvaluateFlowState(s); got != Q4IntermediateConverged {
		t.Fatalf("expected SHA invalidation drop to %s, got %s", Q4IntermediateConverged, got)
	}
	s.HasAlakazam = true
	ok, reasons := CanPromoteToMain(s)
	if ok || len(reasons) == 0 || !strings.Contains(strings.Join(reasons, ";"), "stale CI SHA") {
		t.Fatalf("expected stale CI SHA block, got ok=%v reasons=%v", ok, reasons)
	}
}

func TestNoPrematureAlakazamNegativeControls(t *testing.T) {
	base := FlowSnapshot{
		CompiledStgCount:     3,
		SealedPrxCount:       3,
		CausalOrderValid:     true,
		OperationPurityValid: true,
		MainIsAncestor:       true,
		IntermediateCIGreen:  true,
		CISha:                "aaa111",
		HeadSha:              "aaa111",
		PRReviewVerified:     true,
		HasAlakazam:          true,
	}

	cases := []struct {
		name       string
		mutate     func(*FlowSnapshot)
		wantSubstr string
	}{
		{"missing_stg", func(s *FlowSnapshot) { s.CompiledStgCount = 0; s.SealedPrxCount = 0 }, "CompiledStgCount"},
		{"unsealed_prx", func(s *FlowSnapshot) { s.SealedPrxCount = 2 }, "SealedPrxCount"},
		{"excess_prx", func(s *FlowSnapshot) { s.SealedPrxCount = 4 }, "SealedPrxCount"},
		{"invalid_causal", func(s *FlowSnapshot) { s.CausalOrderValid = false }, "causal stage order"},
		{"invalid_purity", func(s *FlowSnapshot) { s.OperationPurityValid = false }, "operation purity"},
		{"missing_main_ancestor", func(s *FlowSnapshot) { s.MainIsAncestor = false }, "ancestor"},
		{"red_ci", func(s *FlowSnapshot) { s.IntermediateCIGreen = false }, "CI is not green"},
		{"empty_ci_sha", func(s *FlowSnapshot) { s.CISha = "   " }, "CI SHA is empty"},
		{"stale_ci_sha", func(s *FlowSnapshot) { s.HeadSha = "bbb222" }, "stale CI SHA"},
		{"missing_pr_review", func(s *FlowSnapshot) { s.PRReviewVerified = false }, "PR review"},
		{"missing_alakazam", func(s *FlowSnapshot) { s.HasAlakazam = false }, "alakazam"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			s := base
			tc.mutate(&s)
			ok, reasons := CanPromoteToMain(s)
			if ok {
				t.Fatalf("case %s: expected CanPromoteToMain=false, got true", tc.name)
			}
			joined := strings.Join(reasons, "; ")
			if !strings.Contains(joined, tc.wantSubstr) {
				t.Fatalf("case %s: expected reason containing %q, got %q", tc.name, tc.wantSubstr, joined)
			}
			if got := EvaluateFlowState(s); got == Q7CanonicalMain {
				t.Fatalf("case %s: EvaluateFlowState must not reach Q7CanonicalMain", tc.name)
			}
		})
	}
}

func TestValidateCausalOrder(t *testing.T) {
	if err := ValidateCausalOrder([]string{"stg", "dev", "critic", "sec"}); err != nil {
		t.Fatalf("valid causal order rejected: %v", err)
	}

	negatives := []struct {
		name   string
		stages []string
	}{
		{"empty", nil},
		{"dev_before_stg", []string{"dev", "stg", "critic", "sec"}},
		{"sec_before_critic", []string{"stg", "dev", "sec", "critic"}},
		{"missing_critic", []string{"stg", "dev", "sec"}},
		{"missing_sec", []string{"stg", "dev", "critic"}},
		{"duplicate_regression", []string{"stg", "dev", "stg", "critic", "sec"}},
		{"duplicate_adjacent", []string{"stg", "dev", "dev", "critic", "sec"}},
		{"unknown_stage", []string{"stg", "dev", "audit", "critic", "sec"}},
	}

	for _, tc := range negatives {
		t.Run(tc.name, func(t *testing.T) {
			if err := ValidateCausalOrder(tc.stages); err == nil {
				t.Fatalf("case %s: expected error for stages %v, got nil", tc.name, tc.stages)
			}
		})
	}
}

func TestValidateIntermediateAccumulationLinearAndGrandchildMergeEquivalence(t *testing.T) {
	linear := []IntermediateCommit{
		{SHA: "c1", Operation: "c", Coord: "1.2.1", NewProdGo: 0, SemanticFiles: 2, SemanticLOC: 45, Tier1Pass: true},
		{SHA: "c2", Operation: "d", Coord: "1.2.1.1", NewProdGo: 1, SemanticFiles: 3, SemanticLOC: 120, Tier1Pass: true},
	}
	if err := ValidateIntermediateAccumulation(linear); err != nil {
		t.Fatalf("valid linear accumulation rejected: %v", err)
	}

	grandchildMerges := []IntermediateCommit{
		{SHA: "m1", IsMerge: true, SemanticFiles: 2, SemanticLOC: 45, Tier1Pass: true},
		{SHA: "m2", IsMerge: true, SemanticFiles: 12, SemanticLOC: 550, BoundsException: ExceptionReleaseBranch, Tier1Pass: true},
	}
	if err := ValidateIntermediateAccumulation(grandchildMerges); err != nil {
		t.Fatalf("valid --no-ff grandchild merge accumulation rejected: %v", err)
	}

	mixed := append(append([]IntermediateCommit(nil), linear...), grandchildMerges...)
	if err := ValidateIntermediateAccumulation(mixed); err != nil {
		t.Fatalf("valid mixed accumulation rejected: %v", err)
	}
}

func TestValidateIntermediateAccumulationNegativeControls(t *testing.T) {
	cases := []struct {
		name    string
		commits []IntermediateCommit
		want    string
	}{
		{
			name:    "empty_accumulation",
			commits: nil,
			want:    "empty",
		},
		{
			name: "patch_c_violates_purity",
			commits: []IntermediateCommit{
				{SHA: "bad1", Operation: "c", Coord: "1.2.1", NewProdGo: 1, SemanticFiles: 1, SemanticLOC: 30, Tier1Pass: true},
			},
			want: "operation purity",
		},
		{
			name: "broken_first_parent_tier1",
			commits: []IntermediateCommit{
				{SHA: "ok1", Operation: "d", Coord: "1.2.0.1", NewProdGo: 1, SemanticFiles: 2, SemanticLOC: 80, Tier1Pass: true},
				{SHA: "bad2", IsMerge: true, SemanticFiles: 2, SemanticLOC: 80, Tier1Pass: false},
			},
			want: "Tier-1 green",
		},
		{
			name: "bounds_exceeded_without_exception",
			commits: []IntermediateCommit{
				{SHA: "big1", Operation: "d", Coord: "1.2.0.2", NewProdGo: 2, SemanticFiles: 11, SemanticLOC: 401, Tier1Pass: true},
			},
			want: "empirical PR bounds exceeded",
		},
		{
			name: "bounds_exceeded_with_forged_exception",
			commits: []IntermediateCommit{
				{SHA: "big2", Operation: "d", Coord: "1.2.0.3", NewProdGo: 2, SemanticFiles: 11, SemanticLOC: 200, BoundsException: "ad_hoc_waiver", Tier1Pass: true},
			},
			want: "empirical PR bounds exceeded",
		},
		{
			name: "step_d_with_3_part_coord",
			commits: []IntermediateCommit{
				{SHA: "badcoord", Operation: "d", Coord: "1.2.0", NewProdGo: 1, SemanticFiles: 1, SemanticLOC: 20, Tier1Pass: true},
			},
			want: "4-part coordinate",
		},
		{
			name: "unknown_operation",
			commits: []IntermediateCommit{
				{SHA: "badop", Operation: "x", Coord: "1.2.0.1", NewProdGo: 0, SemanticFiles: 1, SemanticLOC: 20, Tier1Pass: true},
			},
			want: "invalid operation",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateIntermediateAccumulation(tc.commits)
			if err == nil {
				t.Fatalf("case %s: expected error containing %q, got nil", tc.name, tc.want)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("case %s: expected error containing %q, got %q", tc.name, tc.want, err.Error())
			}
		})
	}
}
