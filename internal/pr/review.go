// Offline-safe PR review aggregation (3-Layer Identity Card + git range-diff + optional gh pr view).
package pr

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/brontesiastudio/galdra/internal/diag"
	"github.com/brontesiastudio/galdra/internal/gitx"
)

// ReviewOptions configures a full PR review run.
type ReviewOptions struct {
	PreviewOptions
	PRRef         string
	RangeDiffRef  string
	DisableRemote bool
}

// RemoteCheck captures a single GitHub Actions / status check entry from statusCheckRollup.
type RemoteCheck struct {
	Name       string `json:"name,omitempty"`
	Context    string `json:"context,omitempty"`
	Status     string `json:"status,omitempty"`
	Conclusion string `json:"conclusion,omitempty"`
	DetailsURL string `json:"detailsUrl,omitempty"`
}

// RemotePRInfo captures optional GitHub PR review & CI state from `gh pr view --json`.
type RemotePRInfo struct {
	Number         int           `json:"number,omitempty"`
	Title          string        `json:"title,omitempty"`
	State          string        `json:"state,omitempty"`
	URL            string        `json:"url,omitempty"`
	ReviewDecision string        `json:"reviewDecision,omitempty"`
	MergeState     string        `json:"mergeStateStatus,omitempty"`
	Checks         []RemoteCheck `json:"statusCheckRollup,omitempty"`
}

// ReviewReport aggregates local Preview, optional range-diff, and optional remote GitHub review state.
type ReviewReport struct {
	Preview         *PreviewReport `json:"preview"`
	RangeDiff       string         `json:"range_diff,omitempty"`
	RemoteAvailable bool           `json:"remote_available"`
	RemotePR        *RemotePRInfo  `json:"remote_pr,omitempty"`
	RemoteError     string         `json:"remote_error,omitempty"`
}

// Review runs Preview, optional git range-diff, and offline-safe gh pr view inspection.
func Review(ctx context.Context, opts ReviewOptions) (*ReviewReport, error) {
	if opts.Layout == "" {
		opts.Layout = "cards"
	}
	prev, err := Preview(ctx, opts.PreviewOptions)
	if err != nil {
		return nil, err
	}
	repoDir := opts.RepoDir
	if repoDir == "" {
		repoDir, _ = os.Getwd()
	}
	rep := &ReviewReport{Preview: prev}
	if opts.RangeDiffRef != "" && prev.BaseRef != "" && prev.HeadRef != "" && !opts.Staged {
		oldRange := opts.RangeDiffRef
		if !strings.Contains(oldRange, "..") {
			oldRange = prev.BaseRef + ".." + oldRange
		}
		if rd, rdErr := gitx.NewGitRunner(repoDir).Run(ctx, "range-diff", "--no-dual-color", "--no-color", oldRange, prev.BaseRef+".."+prev.HeadRef); rdErr == nil {
			rep.RangeDiff = strings.TrimRight(rd, "\n")
		}
	}
	if !opts.DisableRemote {
		if info, rErr := queryRemotePR(ctx, repoDir, opts.PRRef); rErr == nil && info != nil {
			rep.RemoteAvailable, rep.RemotePR = true, info
		} else if rErr != nil {
			rep.RemoteError = rErr.Error()
		}
	}
	return rep, nil
}

func queryRemotePR(ctx context.Context, repoDir, prRef string) (*RemotePRInfo, error) {
	ghPath, err := exec.LookPath("gh")
	if err != nil {
		return nil, err
	}
	tctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	args := []string{"pr", "view"}
	if prRef != "" {
		args = append(args, prRef)
	}
	cmd := exec.CommandContext(tctx, ghPath, append(args, "--json", "number,title,state,url,reviewDecision,mergeStateStatus,statusCheckRollup")...)
	cmd.Dir = repoDir
	out, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("gh pr view unavailable: %w", err)
	}
	var info RemotePRInfo
	if err := json.Unmarshal(out, &info); err != nil {
		return nil, err
	}
	return &info, nil
}

// RenderReview renders the 3-Layer PR Review Report: Local Identity & Contract Problem first,
// followed by Validation/Scope Leaf Diff, optional range-diff, and separated Remote Review State.
func RenderReview(r *ReviewReport) (string, error) {
	if r == nil || r.Preview == nil {
		return "", diag.Runtime("pr review", diag.ReasonInternal, "nil review report")
	}
	var b strings.Builder
	b.WriteString("# Galdra PR Review Report\n\n")
	useColor := r.Preview.ColorEnabled && r.Preview.Format == "terminal"
	b.WriteString(renderSummaryWithColor(r.Preview, useColor))
	b.WriteString("\n#### Remote Review & CI State (`[REMOTE — GitHub]`)\n\n")
	if r.RemoteAvailable && r.RemotePR != nil {
		fmt.Fprintf(&b, "- **Remote PR:** #%d %s (`%s`, merge: `%s`, review: `%s`) — %s\n", r.RemotePR.Number, r.RemotePR.Title, r.RemotePR.State, r.RemotePR.MergeState, r.RemotePR.ReviewDecision, r.RemotePR.URL)
		for _, ck := range r.RemotePR.Checks {
			name := ck.Name
			if name == "" {
				name = ck.Context
			}
			fmt.Fprintf(&b, "  - `%s`: %s (%s)\n", name, ck.Conclusion, ck.Status)
		}
	} else {
		b.WriteString("- **Remote PR:** offline / unavailable (`remote_available=false`; GitHub checks and review decision not queried)\n")
	}
	if r.RangeDiff != "" {
		fmt.Fprintf(&b, "\n#### Patch-Series Evolution (`git range-diff`)\n\n```diff\n%s\n```\n", r.RangeDiff)
	}
	return b.String(), nil
}
