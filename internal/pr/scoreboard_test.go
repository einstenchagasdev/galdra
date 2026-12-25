package pr

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/brontesiastudio/galdra/internal/diag"
	"github.com/brontesiastudio/galdra/internal/guard"
)

func writeReceipt(t *testing.T, repoDir, relPath, backmatterYAML string) {
	t.Helper()
	full := filepath.Join(repoDir, filepath.FromSlash(relPath))
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatalf("mkdir %s: %v", full, err)
	}
	body := "# Receipt\n\n<!-- meta:start -->\n```yaml\n" + strings.TrimSpace(backmatterYAML) + "\n```\n<!-- meta:end -->\n"
	if err := os.WriteFile(full, []byte(body), 0o600); err != nil {
		t.Fatalf("write %s: %v", full, err)
	}
}

func TestBuildScoreboardMixedOrigins(t *testing.T) {
	repo := t.TempDir()
	writeReceipt(t, repo, "stg-prx-graphs/v1/1.2/1.2.0.24-prx.md", `
id: PRX-1.2.0.24
mutability: sealed
status: active
`)
	writeReceipt(t, repo, "stg-prx-graphs/v1/1.2/1.2.0.25-prx.md", `
id: PRX-1.2.0.25
mutability: sealed
problem_id: PROB-10
problem_origin: own
`)
	writeReceipt(t, repo, "stg-prx-graphs/v1/1.2/1.2.0.26-prx.md", `
id: PRX-1.2.0.26
mutability: sealed
problem_id: PROB-20
problem_origin: third_party
origin_witness: "adopter:#7"
origin_reporter: ext-dev
`)
	writeReceipt(t, repo, "stg-prx-graphs/v1/1.2/1.2.0.27-prx.md", `
id: PRX-1.2.0.27
mutability: sealed
problem_id: PROB-30
problem_origin: upstream
origin_witness: CVE-2026-12345
`)
	writeReceipt(t, repo, "stg-prx-graphs/v1/1.2/1.2.0.28-prx.md", `
id: PRX-1.2.0.28
mutability: living
problem_id: PROB-UNSEALED
problem_origin: own
`)

	report, err := BuildScoreboard(repo, []string{"core-maint"})
	if err != nil {
		t.Fatalf("BuildScoreboard failed: %v", err)
	}
	if !report.OK || report.TotalDistinctProblems != 4 || report.TotalReceipts != 4 {
		t.Fatalf("unexpected totals: %+v", report)
	}
	if report.OwnCount != 2 || report.ThirdPartyCount != 1 || report.UpstreamCount != 1 {
		t.Fatalf("unexpected origin counts: own=%d third_party=%d upstream=%d", report.OwnCount, report.ThirdPartyCount, report.UpstreamCount)
	}

	rendered := RenderScoreboard(report)
	if strings.Contains(rendered, "|") || strings.Contains(rendered, "<table") {
		t.Fatalf("RenderScoreboard must never emit Markdown/HTML tables:\n%s", rendered)
	}
	if !strings.Contains(rendered, "PROB-20") || !strings.Contains(rendered, string(guard.OriginThirdParty)) {
		t.Fatalf("RenderScoreboard missing expected entries:\n%s", rendered)
	}
}

func TestBuildScoreboardSplitInvariance(t *testing.T) {
	repo := t.TempDir()
	for _, name := range []string{"1.2.0.25-prx.md", "1.2.0.26-prx.md", "1.2.0.27-prx.md"} {
		writeReceipt(t, repo, "stg-prx-graphs/v1/1.2/"+name, `
id: PRX-SPLIT
mutability: sealed
problem_id: PROB-99
problem_origin: third_party
origin_witness: "adopter:#7"
origin_reporter: ext-dev
`)
	}

	report, err := BuildScoreboard(repo, []string{"core-maint"})
	if err != nil {
		t.Fatalf("BuildScoreboard failed: %v", err)
	}
	if report.TotalDistinctProblems != 1 {
		t.Fatalf("expected 1 distinct problem under split invariance, got %d", report.TotalDistinctProblems)
	}
	if report.TotalReceipts != 3 {
		t.Fatalf("expected 3 total receipts, got %d", report.TotalReceipts)
	}
	if len(report.Entries) != 1 || report.Entries[0].SliceCount != 3 || len(report.Entries[0].Receipts) != 3 {
		t.Fatalf("expected SliceCount=3 for PROB-99, got %+v", report.Entries)
	}
}

func TestBuildScoreboardFailClosedNegativeControls(t *testing.T) {
	cases := []struct {
		name string
		yaml string
	}{
		{
			name: "unwitnessed_third_party",
			yaml: `
id: PRX-BAD-1
mutability: sealed
problem_id: PROB-BAD-1
problem_origin: third_party
origin_reporter: ext-dev
`,
		},
		{
			name: "maintainer_spoofed_third_party",
			yaml: `
id: PRX-BAD-2
mutability: sealed
problem_id: PROB-BAD-2
problem_origin: third_party
origin_witness: "adopter:#9"
origin_reporter: core-maint
`,
		},
		{
			name: "unwitnessed_upstream",
			yaml: `
id: PRX-BAD-3
mutability: sealed
problem_id: PROB-BAD-3
problem_origin: upstream
`,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			repo := t.TempDir()
			writeReceipt(t, repo, "stg-prx-graphs/v1/1.2/1.2.0.99-prx.md", tc.yaml)
			_, err := BuildScoreboard(repo, []string{"core-maint"})
			if err == nil {
				t.Fatalf("expected fail-closed error for %s, got nil", tc.name)
			}
			var de *diag.Error
			if !errors.As(err, &de) || de.Reason != diag.ReasonOriginUnwitnessed {
				t.Fatalf("expected ReasonOriginUnwitnessed, got %v", err)
			}
		})
	}
}

func TestSyncPendencesScoreboardIdempotent(t *testing.T) {
	dir := t.TempDir()
	pendencesPath := filepath.Join(dir, "PENDENCES.md")
	initial := "# Pendences\n\n> Local untracked workspace tracker.\n\n## Active Items\n\n- Keep this bullet verbatim.\n"
	if err := os.WriteFile(pendencesPath, []byte(initial), 0o600); err != nil {
		t.Fatalf("write initial PENDENCES.md: %v", err)
	}

	report := &ScoreboardReport{
		OK:                    true,
		Command:               "pr scoreboard",
		OwnCount:              1,
		ThirdPartyCount:       1,
		TotalDistinctProblems: 2,
		TotalReceipts:         3,
		Entries: []ScoreboardEntry{
			{ProblemID: "PROB-1", Origin: guard.ProblemOrigin{Kind: guard.OriginOwn}, SliceCount: 1, Receipts: []string{"stg-prx-graphs/v1/1.2/1.2.0.25-prx.md"}},
			{ProblemID: "PROB-2", Origin: guard.ProblemOrigin{Kind: guard.OriginThirdParty}, SliceCount: 2, Receipts: []string{"stg-prx-graphs/v1/1.2/1.2.0.26-prx.md", "stg-prx-graphs/v1/1.2/1.2.0.27-prx.md"}},
		},
	}

	if err := SyncPendencesScoreboard(pendencesPath, report); err != nil {
		t.Fatalf("first sync failed: %v", err)
	}
	firstBytes, err := os.ReadFile(pendencesPath)
	if err != nil {
		t.Fatalf("read after first sync: %v", err)
	}
	firstText := string(firstBytes)
	if !strings.Contains(firstText, scoreboardStartMarker) || !strings.Contains(firstText, scoreboardEndMarker) {
		t.Fatalf("markers missing after first sync:\n%s", firstText)
	}
	if !strings.Contains(firstText, "- Keep this bullet verbatim.") {
		t.Fatalf("surrounding content corrupted:\n%s", firstText)
	}
	quoteIdx := strings.Index(firstText, "> Local untracked workspace tracker.")
	startIdx := strings.Index(firstText, scoreboardStartMarker)
	activeIdx := strings.Index(firstText, "## Active Items")
	if !(quoteIdx < startIdx && startIdx < activeIdx) {
		t.Fatalf("scoreboard block not inserted between H1 quote and Active Items:\n%s", firstText)
	}

	// Idempotency: T(T(x)) == T(x).
	if err := SyncPendencesScoreboard(pendencesPath, report); err != nil {
		t.Fatalf("second sync failed: %v", err)
	}
	secondBytes, err := os.ReadFile(pendencesPath)
	if err != nil {
		t.Fatalf("read after second sync: %v", err)
	}
	if string(secondBytes) != firstText {
		t.Fatalf("SyncPendencesScoreboard is not idempotent:\n--- first ---\n%s\n--- second ---\n%s", firstText, string(secondBytes))
	}
}
