// Compact robotic merge receipt renderer for sovereign alakazam PR closures.
package pr

import (
	"fmt"
	"strings"
)

// MergeReceipt records deterministic post-merge telemetry and <= 50-col commit history.
type MergeReceipt struct {
	PRNumber         int      `json:"pr_number"`
	PRURL            string   `json:"pr_url,omitempty"`
	SourceBranch     string   `json:"source_branch"`
	TargetBranch     string   `json:"target_branch"`
	CASHeadSHA       string   `json:"cas_head_sha"`
	MergeSHA         string   `json:"merge_sha"`
	ParentSHA        string   `json:"parent_sha,omitempty"`
	CommitsMerged    int      `json:"commits_merged"`
	ChecksSummary    string   `json:"checks_summary"`
	SignatureSummary string   `json:"signature_summary"`
	APIMs            int64    `json:"api_ms"`
	TotalMs          int64    `json:"total_ms"`
	HistoryLines     []string `json:"history_lines,omitempty"`
}

// RenderRoboticReceipt renders a pragmatic, zero-table key-value receipt with <= 50-col history.
func RenderRoboticReceipt(r MergeReceipt) string {
	var b strings.Builder
	prLine := fmt.Sprintf("#%d", r.PRNumber)
	if r.PRURL != "" {
		prLine += " (" + r.PRURL + ")"
	}
	fmt.Fprintf(&b, "RECEIPT: ALAKAZAM MERGE COMPLETE\npr: %s\nroute: %s -> %s\ncas_head_sha: %s\nmerge_sha: %s\n",
		prLine, r.SourceBranch, r.TargetBranch, shortSHA(r.CASHeadSHA), shortSHA(r.MergeSHA))
	if r.ParentSHA != "" {
		fmt.Fprintf(&b, "parent_sha: %s\n", shortSHA(r.ParentSHA))
	}
	fmt.Fprintf(&b, "commits_merged: %d\nchecks: %s\nsignatures: %s\ntiming: api=%dms total=%dms\n",
		r.CommitsMerged, r.ChecksSummary, r.SignatureSummary, r.APIMs, r.TotalMs)
	if len(r.HistoryLines) > 0 {
		b.WriteString("history:\n")
		for _, l := range r.HistoryLines {
			b.WriteString(trimToCols(l, maxDAGCols) + "\n")
		}
	}
	return b.String()
}
