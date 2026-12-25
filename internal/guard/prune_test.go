package guard

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/brontesiastudio/galdra/internal/diag"
	"github.com/brontesiastudio/galdra/internal/gitx"
)

func TestPrunePreMainBranchReversibleAndProtectsTrunk(t *testing.T) {
	repo := t.TempDir()
	git := gitx.NewGitRunner(repo)
	ctx := context.Background()
	must := func(args ...string) string {
		t.Helper()
		out, err := git.Run(ctx, args...)
		if err != nil {
			t.Fatalf("git %v: %v", args, err)
		}
		return strings.TrimSpace(out)
	}
	write := func(rel, body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(repo, rel), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	must("init", "-b", "main")
	must("config", "user.name", "Tester")
	must("config", "user.email", "tester@example.invalid")
	write("a.txt", "base\n")
	must("add", "a.txt")
	must("commit", "-m", "base")
	mainSHA := must("rev-parse", "HEAD")

	if _, err := PrunePreMainBranch(ctx, PruneOptions{RepoDir: repo, Branch: "main", ResetTo: mainSHA}); err == nil || diag.ExitCodeOf(err) != diag.ExitContract || diag.FromError("", err).Reason != diag.ReasonDAGImmutability {
		t.Fatalf("expected err_dag_immutability_violation on main, got %v", err)
	}

	must("checkout", "-b", "release/1.2")
	write("a.txt", "c1\n")
	must("add", "a.txt")
	must("commit", "-m", "c1")
	c1SHA := must("rev-parse", "HEAD")

	write("a.txt", "c2\n")
	must("add", "a.txt")
	must("commit", "-m", "c2")
	c2SHA := must("rev-parse", "HEAD")

	rep, err := PrunePreMainBranch(ctx, PruneOptions{RepoDir: repo, Branch: "release/1.2", ResetTo: c1SHA, TrunkRef: "main"})
	if err != nil || !rep.OK || rep.OldSHA != c2SHA || rep.NewSHA != c1SHA || !strings.HasPrefix(rep.BackupRef, "refs/galdra-backup/") {
		t.Fatalf("unexpected reset report: err=%v rep=%+v", err, rep)
	}
	if got := must("rev-parse", "release/1.2"); got != c1SHA {
		t.Fatalf("release/1.2 = %s, want %s", got, c1SHA)
	}

	rest, err := PrunePreMainBranch(ctx, PruneOptions{RepoDir: repo, Branch: "release/1.2", Restore: rep.BackupRef})
	if err != nil || !rest.OK || rest.NewSHA != c2SHA {
		t.Fatalf("unexpected restore report: err=%v rep=%+v", err, rest)
	}
	if got := must("rev-parse", "release/1.2"); got != c2SHA {
		t.Fatalf("restored release/1.2 = %s, want %s", got, c2SHA)
	}

	must("checkout", "main")
	del, err := PrunePreMainBranch(ctx, PruneOptions{RepoDir: repo, Branch: "release/1.2", TrunkRef: "main"})
	if err != nil || !del.OK || del.Action != "delete" || del.OldSHA != c2SHA {
		t.Fatalf("unexpected delete report: err=%v rep=%+v", err, del)
	}
	if _, err := git.Run(ctx, "rev-parse", "--verify", "refs/heads/release/1.2"); err == nil {
		t.Fatal("expected release/1.2 to be deleted")
	}
	if _, err := PrunePreMainBranch(ctx, PruneOptions{RepoDir: repo, Branch: "release/1.2", Restore: del.BackupRef}); err != nil {
		t.Fatalf("restore deleted branch failed: %v", err)
	}
}
