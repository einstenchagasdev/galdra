package guard

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/brontesiastudio/galdra/internal/diag"
	"github.com/brontesiastudio/galdra/internal/gitx"
)

// PruneOptions configures guarded pre-main DAG pruning, resetting, or backup restoration.
type PruneOptions struct {
	RepoDir   string
	Branch    string
	ResetTo   string
	Restore   string
	TrunkRef  string
	BackupTag string
}

// PruneReport records the reversible backup ref and resulting branch state.
type PruneReport struct {
	OK        bool   `json:"ok"`
	Command   string `json:"command"`
	Action    string `json:"action"`
	Branch    string `json:"branch"`
	OldSHA    string `json:"old_sha"`
	NewSHA    string `json:"new_sha,omitempty"`
	BackupRef string `json:"backup_ref,omitempty"`
	TrunkRef  string `json:"trunk_ref,omitempty"`
}

func isProtectedTrunkName(name string) bool {
	b := strings.TrimPrefix(strings.TrimSpace(name), "refs/heads/")
	return b == "main" || b == "master" || b == "HEAD" || b == ""
}

func sanitizeBackupSlug(s string) string {
	var b strings.Builder
	for _, r := range strings.TrimSpace(s) {
		switch {
		case (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') || r == '-' || r == '_' || r == '.':
			b.WriteRune(r)
		default:
			b.WriteByte('-')
		}
	}
	if b.Len() == 0 {
		return "branch"
	}
	return b.String()
}

// PrunePreMainBranch safely prunes or resets an unmerged pre-main branch after writing an
// immutable backup ref under refs/galdra-backup/, refusing any mutation of protected trunk
// commits (exit 2, err_dag_immutability_violation). Supports 1-command restoration via Restore.
func PrunePreMainBranch(ctx context.Context, opts PruneOptions) (*PruneReport, error) {
	const cmd = "dag prune"
	git := gitx.NewGitRunner(opts.RepoDir)

	if strings.TrimSpace(opts.Restore) != "" {
		backupRef := strings.TrimSpace(opts.Restore)
		sha, err := git.Run(ctx, "rev-parse", "--verify", "--quiet", backupRef+"^{commit}")
		if err != nil {
			return nil, diag.Contract(cmd, diag.ReasonDAGAncestry, fmt.Sprintf("backup ref %q not found", backupRef)).
				WithHint("List backups with 'git for-each-ref refs/galdra-backup/'.")
		}
		target := strings.TrimSpace(opts.Branch)
		if isProtectedTrunkName(target) {
			return nil, diag.Contract(cmd, diag.ReasonDAGImmutability, fmt.Sprintf("cannot restore onto protected trunk branch %q", target)).
				WithHint("Provide a non-trunk target branch via --branch <name>.")
		}
		curBr, _ := git.Run(ctx, "symbolic-ref", "--short", "HEAD")
		if strings.TrimSpace(curBr) == target {
			if _, err := git.Run(ctx, "reset", "--hard", strings.TrimSpace(sha)); err != nil {
				return nil, diag.Runtime(cmd, diag.ReasonSubstrateFailed, err.Error())
			}
		} else if _, err := git.Run(ctx, "branch", "-f", target, strings.TrimSpace(sha)); err != nil {
			return nil, diag.Runtime(cmd, diag.ReasonSubstrateFailed, err.Error())
		}
		return &PruneReport{OK: true, Command: cmd, Action: "restore", Branch: target, OldSHA: strings.TrimSpace(sha), NewSHA: strings.TrimSpace(sha), BackupRef: backupRef}, nil
	}

	target := strings.TrimSpace(opts.Branch)
	if isProtectedTrunkName(target) {
		return nil, diag.Contract(cmd, diag.ReasonDAGImmutability, fmt.Sprintf("cannot prune or reset protected trunk branch %q", target)).
			WithHint("Pre-main DAG pruning is restricted strictly to unmerged non-main branches.")
	}
	oldSHA, err := git.Run(ctx, "rev-parse", "--verify", "--quiet", "refs/heads/"+target+"^{commit}")
	if err != nil {
		return nil, diag.Contract(cmd, diag.ReasonDAGAncestry, fmt.Sprintf("local branch %q does not exist", target)).
			WithHint("Check available branches with 'git branch --list'.")
	}
	oldSHA = strings.TrimSpace(oldSHA)

	trunkRef := strings.TrimSpace(opts.TrunkRef)
	if trunkRef == "" {
		for _, cand := range []string{"origin/main", "main", "origin/master", "master"} {
			if _, vErr := git.Run(ctx, "rev-parse", "--verify", "--quiet", cand+"^{commit}"); vErr == nil {
				trunkRef = cand
				break
			}
		}
	}
	if trunkRef != "" {
		if _, ancErr := git.Run(ctx, "merge-base", "--is-ancestor", oldSHA, trunkRef); ancErr == nil && strings.TrimSpace(opts.ResetTo) != "" {
			return nil, diag.Contract(cmd, diag.ReasonDAGImmutability, fmt.Sprintf("branch %q (%s) is already part of immutable trunk %q", target, oldSHA[:7], trunkRef)).
				WithHint("Never rewrite commits already promoted to main; open a new forward branch instead.")
		}
	}

	tag := strings.TrimSpace(opts.BackupTag)
	if tag == "" {
		tag = fmt.Sprintf("%s-%d", sanitizeBackupSlug(target), time.Now().UTC().UnixNano())
	}
	backupRef := "refs/galdra-backup/" + sanitizeBackupSlug(tag)
	if _, err := git.Run(ctx, "update-ref", backupRef, oldSHA); err != nil {
		return nil, diag.Runtime(cmd, diag.ReasonSubstrateFailed, fmt.Sprintf("failed to record backup ref %s: %v", backupRef, err))
	}

	if resetTo := strings.TrimSpace(opts.ResetTo); resetTo != "" {
		newSHA, rErr := git.Run(ctx, "rev-parse", "--verify", "--quiet", resetTo+"^{commit}")
		if rErr != nil {
			return nil, diag.Contract(cmd, diag.ReasonDAGAncestry, fmt.Sprintf("reset target %q is not a valid commit", resetTo)).
				WithHint("Pass a valid commit SHA or ref to --reset-to.")
		}
		newSHA = strings.TrimSpace(newSHA)
		if trunkRef != "" {
			if _, ancErr := git.Run(ctx, "merge-base", "--is-ancestor", trunkRef, newSHA); ancErr != nil {
				return nil, diag.Contract(cmd, diag.ReasonStaleBase, fmt.Sprintf("reset target %q (%s) does not contain immutable trunk %q", resetTo, newSHA[:7], trunkRef)).
					WithHint("Reset only to a commit descending from current trunk (or trunk itself).")
			}
		}
		curBr, _ := git.Run(ctx, "symbolic-ref", "--short", "HEAD")
		if strings.TrimSpace(curBr) == target {
			if _, err := git.Run(ctx, "reset", "--hard", newSHA); err != nil {
				return nil, diag.Runtime(cmd, diag.ReasonSubstrateFailed, err.Error())
			}
		} else if _, err := git.Run(ctx, "branch", "-f", target, newSHA); err != nil {
			return nil, diag.Runtime(cmd, diag.ReasonSubstrateFailed, err.Error())
		}
		return &PruneReport{OK: true, Command: cmd, Action: "reset", Branch: target, OldSHA: oldSHA, NewSHA: newSHA, BackupRef: backupRef, TrunkRef: trunkRef}, nil
	}

	curBr, _ := git.Run(ctx, "symbolic-ref", "--short", "HEAD")
	if strings.TrimSpace(curBr) == target {
		return nil, diag.Contract(cmd, diag.ReasonFSMTransitionInvalid, fmt.Sprintf("cannot delete currently checked-out branch %q", target)).
			WithHint("Checkout another branch first or pass --reset-to <ref>.")
	}
	if _, err := git.Run(ctx, "branch", "-D", target); err != nil {
		return nil, diag.Runtime(cmd, diag.ReasonSubstrateFailed, err.Error())
	}
	return &PruneReport{OK: true, Command: cmd, Action: "delete", Branch: target, OldSHA: oldSHA, BackupRef: backupRef, TrunkRef: trunkRef}, nil
}
