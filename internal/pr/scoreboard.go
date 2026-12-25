// Pure-projection problem scoreboard and local PENDENCES.md synchronization.
package pr

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/brontesiastudio/galdra/internal/diag"
	"github.com/brontesiastudio/galdra/internal/guard"
)

const (
	scoreboardStartMarker = "<!-- scoreboard:start -->"
	scoreboardEndMarker   = "<!-- scoreboard:end -->"
)

type ScoreboardEntry struct {
	ProblemID  string              `json:"problem_id"`
	Coord      string              `json:"coord,omitempty"`
	Origin     guard.ProblemOrigin `json:"origin"`
	SliceCount int                 `json:"slice_count"`
	Receipts   []string            `json:"receipts"`
}

type ScoreboardReport struct {
	OK                    bool              `json:"ok"`
	Command               string            `json:"command"`
	OwnCount              int               `json:"own_count"`
	ThirdPartyCount       int               `json:"third_party_count"`
	UpstreamCount         int               `json:"upstream_count"`
	TotalDistinctProblems int               `json:"total_distinct_problems"`
	TotalReceipts         int               `json:"total_receipts"`
	Entries               []ScoreboardEntry `json:"entries"`
	Warnings              []string          `json:"warnings,omitempty"`
}

// BuildScoreboard walks stg-prx-graphs/ for sealed *-prx.md receipts, validates
// problem origins fail-closed, and deduplicates strictly by problem_id.
func BuildScoreboard(repoDir string, maintainers []string) (*ScoreboardReport, error) {
	report := &ScoreboardReport{OK: true, Command: "pr scoreboard", Entries: []ScoreboardEntry{}}
	var files []string
	err := filepath.WalkDir(filepath.Join(repoDir, "stg-prx-graphs"), func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr == nil && !d.IsDir() && strings.HasSuffix(d.Name(), "-prx.md") {
			files = append(files, path)
		}
		return walkErr
	})
	if errors.Is(err, os.ErrNotExist) {
		return report, nil
	}
	if err != nil {
		return nil, diag.Runtime("pr scoreboard", diag.ReasonIO, fmt.Sprintf("walk stg-prx-graphs: %v", err))
	}
	slices.Sort(files)

	byID, ids := make(map[string]*ScoreboardEntry), []string{}
	for _, fullPath := range files {
		raw, readErr := os.ReadFile(fullPath)
		if readErr != nil {
			return nil, diag.Runtime("pr scoreboard", diag.ReasonIO, fmt.Sprintf("read %s: %v", fullPath, readErr))
		}
		bm, ok := guard.ParseFooterBackmatter(string(raw))
		if !ok || !strings.EqualFold(strings.TrimSpace(bm.Fields["mutability"]), "sealed") {
			continue
		}
		rel, _ := filepath.Rel(repoDir, fullPath)
		rel = filepath.ToSlash(rel)
		problemID := strings.TrimSpace(bm.Fields["problem_id"])
		if problemID == "" {
			problemID = strings.TrimSuffix(filepath.Base(fullPath), "-prx.md")
		}
		rawKind := strings.TrimSpace(bm.Fields["problem_origin"])
		if rawKind == "" {
			rawKind = string(guard.OriginOwn)
		}
		origin, originErr := guard.ParseProblemOrigin(rawKind, bm.Fields["origin_witness"], bm.Fields["origin_reporter"], maintainers)
		if originErr != nil {
			return nil, diag.Contract("pr scoreboard", diag.ReasonOriginUnwitnessed, fmt.Sprintf("%s: %v", rel, originErr))
		}
		report.TotalReceipts++
		if existing, seen := byID[problemID]; seen {
			existing.SliceCount++
			existing.Receipts = append(existing.Receipts, rel)
			if existing.Origin.Kind != origin.Kind {
				report.Warnings = append(report.Warnings, fmt.Sprintf("problem %s has conflicting origins (%s vs %s in %s)", problemID, existing.Origin.Kind, origin.Kind, rel))
			}
			continue
		}
		byID[problemID] = &ScoreboardEntry{ProblemID: problemID, Coord: coordTokenRe.FindString(rel), Origin: origin, SliceCount: 1, Receipts: []string{rel}}
		ids = append(ids, problemID)
	}
	slices.SortFunc(ids, func(a, b string) int {
		ca, cb := byID[a].Coord, byID[b].Coord
		if ca != "" && cb != "" {
			if cmp := compareCoordStrings(ca, cb); cmp != 0 {
				return cmp
			}
		}
		return strings.Compare(a, b)
	})
	for _, id := range ids {
		e := *byID[id]
		report.Entries = append(report.Entries, e)
		switch e.Origin.Kind {
		case guard.OriginOwn:
			report.OwnCount++
		case guard.OriginThirdParty:
			report.ThirdPartyCount++
		case guard.OriginUpstream:
			report.UpstreamCount++
		}
	}
	report.TotalDistinctProblems = len(report.Entries)
	return report, nil
}

// RenderScoreboard formats the scoreboard as prose and lists with zero Markdown tables.
func RenderScoreboard(r *ScoreboardReport) string {
	var b strings.Builder
	fmt.Fprintf(&b, "## Pure-Projection Problem Scoreboard\n\n- **Distinct Problems:** %d (%d receipts)\n- **Own:** %d · **3P:** %d · **Upstream:** %d\n",
		r.TotalDistinctProblems, r.TotalReceipts, r.OwnCount, r.ThirdPartyCount, r.UpstreamCount)
	if len(r.Entries) > 0 {
		b.WriteString("\n### Distinct Problem Ledger\n\n")
		for _, e := range r.Entries {
			fmt.Fprintf(&b, "- `%s` (`%s`, %dx)\n  %s\n", e.ProblemID, e.Origin.Kind, e.SliceCount, strings.Join(e.Receipts, ", "))
		}
	}
	if len(r.Warnings) > 0 {
		b.WriteString("\n### Warnings\n\n")
		for _, w := range r.Warnings {
			fmt.Fprintf(&b, "- %s\n", w)
		}
	}
	return b.String()
}

// SyncPendencesScoreboard updates strictly the marker-delimited scoreboard block
// in a local untracked PENDENCES.md without altering surrounding content.
func SyncPendencesScoreboard(pendencesPath string, r *ScoreboardReport) error {
	block := scoreboardStartMarker + "\n" + strings.TrimSpace(RenderScoreboard(r)) + "\n" + scoreboardEndMarker
	raw, err := os.ReadFile(pendencesPath)
	updated := "# Pendences\n\n> Local untracked operational scoreboard.\n\n" + block + "\n"
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return diag.Runtime("pr scoreboard", diag.ReasonIO, fmt.Sprintf("read %s: %v", pendencesPath, err))
	}
	if err == nil {
		content := string(raw)
		if s, e := strings.Index(content, scoreboardStartMarker), strings.Index(content, scoreboardEndMarker); s >= 0 && e > s {
			updated = content[:s] + block + content[e+len(scoreboardEndMarker):]
		} else {
			lines, at := strings.Split(content, "\n"), 0
			for i, line := range lines {
				if strings.HasPrefix(line, "# ") {
					for at = i + 1; at < len(lines) && (strings.TrimSpace(lines[at]) == "" || strings.HasPrefix(strings.TrimSpace(lines[at]), ">")); at++ {
					}
					break
				}
			}
			updated = strings.TrimSpace(strings.TrimRight(strings.Join(lines[:at], "\n"), "\n")+"\n\n"+block+"\n\n"+strings.TrimLeft(strings.Join(lines[at:], "\n"), "\n")) + "\n"
		}
	}
	if writeErr := os.WriteFile(pendencesPath, []byte(updated), 0o600); writeErr != nil {
		return diag.Runtime("pr scoreboard", diag.ReasonIO, fmt.Sprintf("write %s: %v", pendencesPath, writeErr))
	}
	return nil
}
