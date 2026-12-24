package guard

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
)

// FlowState represents a discrete state in the Galdra end-to-end pipeline automaton (Q0..Q7).
type FlowState string

const (
	Q0Captured              FlowState = "Q0_captured"
	Q1Classified            FlowState = "Q1_classified"
	Q2Refracted             FlowState = "Q2_refracted"
	Q3ExecutingGrandchild   FlowState = "Q3_executing_grandchild"
	Q4IntermediateConverged FlowState = "Q4_intermediate_converged"
	Q5CIGreenIntermediate   FlowState = "Q5_ci_green_intermediate"
	Q6ReadyForAlakazam      FlowState = "Q6_ready_for_alakazam"
	Q7CanonicalMain         FlowState = "Q7_canonical_main"
)

// FlowSnapshot captures observable pipeline invariants for deterministic state evaluation.
type FlowSnapshot struct {
	CompiledStgCount     int
	SealedPrxCount       int
	CausalOrderValid     bool
	OperationPurityValid bool
	MainIsAncestor       bool
	IntermediateCIGreen  bool
	CISha                string
	HeadSha              string
	PRReviewVerified     bool
	HasAlakazam          bool
}

// IntermediateCommit models a first-parent integration node on an intermediate PR/release branch,
// representing either a linear .c/.d commit or a --no-ff grandchild merge commit.
type IntermediateCommit struct {
	SHA             string
	IsMerge         bool
	Operation       string
	Coord           string
	NewProdGo       int
	SemanticFiles   int
	SemanticLOC     int
	BoundsException string
	Tier1Pass       bool
}

var (
	causalStageRank       = map[string]int{"stg": 0, "dev": 1, "critic": 2, "sec": 3}
	canonicalCausalStages = []string{"stg", "dev", "critic", "sec"}
	coord3or4Re           = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+(?:\.[0-9]+)?$`)
	coord4Re              = regexp.MustCompile(`^[0-9]+\.[0-9]+\.[0-9]+\.[0-9]+$`)
)

// EvaluateFlowState maps a FlowSnapshot deterministically onto the Q0..Q7 automaton.
func EvaluateFlowState(s FlowSnapshot) FlowState {
	if !s.OperationPurityValid {
		return Q0Captured
	}
	if s.CompiledStgCount <= 0 {
		return Q1Classified
	}
	if s.SealedPrxCount < 0 || (s.SealedPrxCount == 0 && !s.CausalOrderValid) {
		return Q2Refracted
	}
	if s.SealedPrxCount != s.CompiledStgCount || !s.CausalOrderValid || !s.MainIsAncestor {
		return Q3ExecutingGrandchild
	}
	ciSha, headSha := strings.TrimSpace(s.CISha), strings.TrimSpace(s.HeadSha)
	if !s.IntermediateCIGreen || ciSha == "" || ciSha != headSha {
		return Q4IntermediateConverged
	}
	if !s.PRReviewVerified {
		return Q5CIGreenIntermediate
	}
	if !s.HasAlakazam {
		return Q6ReadyForAlakazam
	}
	return Q7CanonicalMain
}

// CanPromoteToMain reports whether s satisfies every precondition for atomic promotion
// to canonical main, returning all blocking reasons when false.
func CanPromoteToMain(s FlowSnapshot) (bool, []string) {
	var reasons []string
	add := func(cond bool, msg string) {
		if cond {
			reasons = append(reasons, msg)
		}
	}
	ciSha, headSha := strings.TrimSpace(s.CISha), strings.TrimSpace(s.HeadSha)
	add(s.CompiledStgCount <= 0, "no compiled -stg.md contracts (CompiledStgCount <= 0)")
	add(s.SealedPrxCount != s.CompiledStgCount, fmt.Sprintf("unsealed receipts: SealedPrxCount (%d) != CompiledStgCount (%d)", s.SealedPrxCount, s.CompiledStgCount))
	add(!s.CausalOrderValid, "causal stage order invalid (stg -> dev -> critic -> sec required)")
	add(!s.OperationPurityValid, "operation purity invalid (.c modification cannot add net-new production Go files)")
	add(!s.MainIsAncestor, "canonical main is not an ancestor of intermediate HEAD")
	add(!s.IntermediateCIGreen, "intermediate branch CI is not green")
	add(ciSha == "", "CI SHA is empty")
	add(ciSha != "" && ciSha != headSha, fmt.Sprintf("stale CI SHA: CISha (%q) != HeadSha (%q)", ciSha, headSha))
	add(!s.PRReviewVerified, "PR review not verified on intermediate branch")
	add(!s.HasAlakazam, "missing sovereign human approval key (alakazam)")
	return len(reasons) == 0, reasons
}

// ValidateCausalOrder strictly enforces the monotonic causal sequence stg -> dev -> critic -> sec.
func ValidateCausalOrder(stages []string) error {
	if len(stages) == 0 {
		return errors.New("causal stage sequence is empty")
	}
	seen := make([]bool, len(canonicalCausalStages))
	prevRank := -1
	for i, raw := range stages {
		st := strings.TrimSpace(raw)
		rank, ok := causalStageRank[st]
		if !ok {
			return fmt.Errorf("unknown causal stage %q at position %d", raw, i)
		}
		if i > 0 && rank <= prevRank {
			return fmt.Errorf("causal order violation at position %d: %q cannot follow %q", i, st, canonicalCausalStages[prevRank])
		}
		seen[rank], prevRank = true, rank
	}
	for r, name := range canonicalCausalStages {
		if !seen[r] {
			return fmt.Errorf("missing required causal stage %q", name)
		}
	}
	return nil
}

// ValidateIntermediateAccumulation enforces the mathematical invariant for intermediate branch
// accumulation across both linear commits and --no-ff grandchild merges.
func ValidateIntermediateAccumulation(commits []IntermediateCommit) error {
	if len(commits) == 0 {
		return errors.New("intermediate branch accumulation cannot be empty")
	}
	for i, c := range commits {
		id := strings.TrimSpace(c.SHA)
		if id == "" {
			id = fmt.Sprintf("#%d", i)
		}
		if !c.Tier1Pass {
			return fmt.Errorf("commit %s: first-parent integration point is not Tier-1 green", id)
		}
		if !c.IsMerge {
			if err := validateNonMergeCommit(id, c); err != nil {
				return err
			}
		}
		if c.SemanticFiles < 0 || c.SemanticLOC < 0 {
			return fmt.Errorf("commit %s: negative empirical bounds (%d files, %d SLOC)", id, c.SemanticFiles, c.SemanticLOC)
		}
		if (c.SemanticFiles > MaxSemanticCodeFiles || c.SemanticLOC > MaxSemanticCodeLOC) && !isValidBoundsException(c.BoundsException) {
			return fmt.Errorf("commit %s: empirical PR bounds exceeded (%d/%d files, %d/%d SLOC) without typed exception", id, c.SemanticFiles, MaxSemanticCodeFiles, c.SemanticLOC, MaxSemanticCodeLOC)
		}
	}
	return nil
}

func validateNonMergeCommit(id string, c IntermediateCommit) error {
	if c.NewProdGo < 0 {
		return fmt.Errorf("commit %s: negative NewProdGo count %d", id, c.NewProdGo)
	}
	switch c.Operation {
	case "c":
		if !coord3or4Re.MatchString(c.Coord) {
			return fmt.Errorf("commit %s: invalid .c coordinate %q", id, c.Coord)
		}
		if c.NewProdGo > 0 {
			return fmt.Errorf("commit %s: .c modification violates operation purity (NewProdGo=%d > 0)", id, c.NewProdGo)
		}
	case "d":
		if !coord4Re.MatchString(c.Coord) {
			return fmt.Errorf("commit %s: .d addition requires 4-part coordinate a.b.c.d, got %q", id, c.Coord)
		}
	default:
		return fmt.Errorf("commit %s: invalid operation %q (must be \"c\" or \"d\")", id, c.Operation)
	}
	return nil
}

func isValidBoundsException(ex string) bool {
	return ex == ExceptionMechanicalLSC || ex == ExceptionFormalProof || ex == ExceptionReleaseBranch
}
