package pr

import (
	"context"
	"strings"
	"testing"
)

func TestReviewIdentityCardRangeDiffAndOfflineFallback(t *testing.T) {
	t.Parallel()
	repo := createFixtureRepo(t)

	runFixtureGit(t, repo, "checkout", "-q", "-b", "feat/v1")
	writeFixtureFile(t, repo, "pkg/calc.go", "package pkg\n\nfunc Add(a, b int) int { return a + b }\n")
	runFixtureGit(t, repo, "add", "pkg/calc.go")
	runFixtureGit(t, repo, "commit", "-q", "-m",
		"feat: add calc\n\nProblem: Missing arithmetic helper.\nApplied Solution: Added pkg.Add.\n\nSigned-off-by: Galdra Tester <tester@galdra.invalid>")

	runFixtureGit(t, repo, "checkout", "-q", "-b", "feat/v2", "main")
	writeFixtureFile(t, repo, "pkg/calc.go", "package pkg\n\nfunc Add(a, b int) int { return a + b + 1 }\n")
	runFixtureGit(t, repo, "add", "pkg/calc.go")
	runFixtureGit(t, repo, "commit", "-q", "-m",
		"feat: add calc v2\n\nProblem: Missing off-by-one arithmetic helper.\nApplied Solution: Added adjusted pkg.Add.\n\nSigned-off-by: Galdra Tester <tester@galdra.invalid>")

	rep, err := Review(context.Background(), ReviewOptions{
		PreviewOptions: PreviewOptions{RepoDir: repo, Base: "main", Head: "feat/v2", Format: "terminal"},
		RangeDiffRef:   "feat/v1",
		DisableRemote:  true,
	})
	if err != nil {
		t.Fatalf("Review failed: %v", err)
	}
	if rep.RemoteAvailable || rep.Preview.Branch != "feat/v2" || rep.Preview.Ahead != 1 || rep.Preview.Behind != 0 {
		t.Fatalf("unexpected identity card: remote=%v branch=%q +%d/-%d", rep.RemoteAvailable, rep.Preview.Branch, rep.Preview.Ahead, rep.Preview.Behind)
	}
	if rep.Preview.ProblemSummary != "Missing off-by-one arithmetic helper." || rep.Preview.SolutionSummary != "Added adjusted pkg.Add." {
		t.Fatalf("unexpected problem/solution: %q / %q", rep.Preview.ProblemSummary, rep.Preview.SolutionSummary)
	}
	if rep.Preview.MergeBase == "" || len(rep.Preview.DirStat) == 0 || !strings.Contains(rep.Preview.BlastRadiusTree, "+ func Add") || !strings.Contains(rep.RangeDiff, "feat: add calc") {
		t.Fatalf("missing merge-base/dirstat/leaf/range-diff: mb=%q ds=%v rd=%q tree=%s", rep.Preview.MergeBase, rep.Preview.DirStat, rep.RangeDiff, rep.Preview.BlastRadiusTree)
	}
	md, err := RenderReview(rep)
	if err != nil {
		t.Fatalf("RenderReview failed: %v", err)
	}
	for _, want := range []string{"# Galdra PR Review Report", "remote_available=false", "Missing off-by-one arithmetic helper.", "Patch-Series Evolution (`git range-diff`)"} {
		if !strings.Contains(md, want) {
			t.Fatalf("review markdown missing %q:\n%s", want, md)
		}
	}
}

func TestThreeLayerEpistemicIdentityCardAndThreeDotDiff(t *testing.T) {
	t.Parallel()
	repo := createFixtureRepo(t)

	runFixtureGit(t, repo, "checkout", "-q", "-b", "feat/stacked")
	writeFixtureFile(t, repo, "stg-prx-graphs/v1/1.2/1.2.0.99-stg.md",
		"# Step 1.2.0.99\n\n## 1. Objective\nPrevent silent stacked-PR base drift via three-dot merge-base comparison.\n")
	writeFixtureFile(t, repo, "pkg/stack.go", "package pkg\n\nfunc StackOK() bool { return true }\n")
	runFixtureGit(t, repo, "add", "stg-prx-graphs/v1/1.2/1.2.0.99-stg.md", "pkg/stack.go")
	runFixtureGit(t, repo, "commit", "-q", "-m",
		"feat: stacked fix\n\nProblem: Generic commit message.\n\nSigned-off-by: Galdra Tester <tester@galdra.invalid>")

	// Advance main independently after feat/stacked branched off; three-dot diff must NOT include main's unrelated file.
	runFixtureGit(t, repo, "checkout", "-q", "main")
	writeFixtureFile(t, repo, "unrelated_on_main.go", "package main\nfunc Unrelated() {}\n")
	runFixtureGit(t, repo, "add", "unrelated_on_main.go")
	runFixtureGit(t, repo, "commit", "-q", "-m", "chore: advance main\n\nSigned-off-by: Galdra Tester <tester@galdra.invalid>")
	runFixtureGit(t, repo, "checkout", "-q", "feat/stacked")

	rep, err := Review(context.Background(), ReviewOptions{
		PreviewOptions: PreviewOptions{RepoDir: repo, Base: "main", Head: "feat/stacked", Format: "terminal"},
		DisableRemote:  true,
	})
	if err != nil {
		t.Fatalf("Review failed: %v", err)
	}
	if len(rep.Preview.HeadSHA) != 40 || len(rep.Preview.MergeBase) != 40 {
		t.Fatalf("expected full 40-hex HeadSHA & MergeBase, got head=%q mb=%q", rep.Preview.HeadSHA, rep.Preview.MergeBase)
	}
	if rep.Preview.Title != "feat: stacked fix" || rep.Preview.Behind != 1 || rep.Preview.Ahead != 1 {
		t.Fatalf("unexpected identity metadata: title=%q +%d/-%d", rep.Preview.Title, rep.Preview.Ahead, rep.Preview.Behind)
	}
	if rep.Preview.ContractRef != "stg-prx-graphs/v1/1.2/1.2.0.99-stg.md" || rep.Preview.ProblemSource != "contract:stg-prx-graphs/v1/1.2/1.2.0.99-stg.md" {
		t.Fatalf("expected contract-derived provenance, got ref=%q src=%q", rep.Preview.ContractRef, rep.Preview.ProblemSource)
	}
	if !strings.Contains(rep.Preview.ProblemSummary, "three-dot merge-base comparison") {
		t.Fatalf("expected objective extracted from frozen -stg.md, got %q", rep.Preview.ProblemSummary)
	}
	for _, cf := range rep.Preview.ChangedFiles {
		if cf.Path == "unrelated_on_main.go" {
			t.Fatalf("three-dot diff leaked unrelated commit from advanced main: %+v", rep.Preview.ChangedFiles)
		}
	}
	if len(rep.Preview.Commits) != 1 || rep.Preview.Commits[0].Author == "" {
		t.Fatalf("expected commit author attribution, got %+v", rep.Preview.Commits)
	}
	md, err := RenderReview(rep)
	if err != nil {
		t.Fatalf("RenderReview failed: %v", err)
	}
	idxL1 := strings.Index(md, "Layer 1 — Change Identity")
	idxL2 := strings.Index(md, "Layer 2 — Problem Resolved")
	idxRemote := strings.Index(md, "Remote Review & CI State")
	if idxL1 < 0 || idxL2 <= idxL1 || idxRemote <= idxL2 {
		t.Fatalf("expected strict 3-layer ordering (Identity < Problem < Remote CI), got indices %d/%d/%d:\n%s", idxL1, idxL2, idxRemote, md)
	}
}
