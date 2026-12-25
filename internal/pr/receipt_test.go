package pr

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestRenderRoboticReceiptAndHistoryWidth(t *testing.T) {
	t.Parallel()
	rec := MergeReceipt{
		PRNumber:         17,
		PRURL:            "https://github.com/brontesiastudio/galdra/pull/17",
		SourceBranch:     "release/1.2",
		TargetBranch:     "main",
		CASHeadSHA:       "abcdef1234567890",
		MergeSHA:         "1234567890abcdef",
		ParentSHA:        "0000111122223333",
		CommitsMerged:    5,
		ChecksSummary:    "8/8 PASS",
		SignatureSummary: "5/5 verified",
		APIMs:            420,
		TotalMs:          1180,
		HistoryLines: []string{
			"◆ 1234567 [merge] Merge release/1.2 into main with an excessively long trailing description",
			"|\\",
			"| o abcdef1 [1.2.0.26] feat(pr): native short summary with formal equations and diff highlight",
			"|/",
		},
	}

	out := RenderRoboticReceipt(rec)
	for _, want := range []string{
		"RECEIPT: ALAKAZAM MERGE COMPLETE",
		"pr: #17 (https://github.com/brontesiastudio/galdra/pull/17)",
		"route: release/1.2 -> main",
		"cas_head_sha: abcdef123456",
		"merge_sha: 1234567890ab",
		"commits_merged: 5",
		"checks: 8/8 PASS",
		"signatures: 5/5 verified",
		"timing: api=420ms total=1180ms",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q in receipt:\n%s", want, out)
		}
	}
	if strings.Contains(out, "| ---") {
		t.Fatalf("receipt must not contain Markdown tables:\n%s", out)
	}

	inHistory := false
	for _, line := range strings.Split(strings.TrimRight(out, "\n"), "\n") {
		if line == "history:" {
			inHistory = true
			continue
		}
		if inHistory {
			if w := utf8.RuneCountInString(line); w > maxDAGCols {
				t.Fatalf("history line exceeded %d cols (got %d): %q", maxDAGCols, w, line)
			}
		}
	}
}
