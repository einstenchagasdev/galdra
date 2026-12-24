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
