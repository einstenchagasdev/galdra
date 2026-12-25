package hook

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

// SurfaceEntry records a DeltaSigma security surface file and its SHA-256 digest.
type SurfaceEntry struct {
	Path     string `json:"path"`
	SHA256   string `json:"sha256"`
	Category string `json:"category"`
}

// SecSurfaceReport summarizes DeltaSigma inventory, .gitignore quarantine, and Syncthing sync safety.
type SecSurfaceReport struct {
	OK               bool           `json:"ok"`
	Command          string         `json:"command"`
	RepoDir          string         `json:"repo_dir"`
	OutputPath       string         `json:"output_path"`
	GitIgnored       bool           `json:"git_ignored"`
	MobileSyncActive bool           `json:"mobile_sync_active"`
	CriticalSyncSafe bool           `json:"critical_sync_safe"`
	Surfaces         []SurfaceEntry `json:"surfaces"`
	Violations       []string       `json:"violations,omitempty"`
}

var deltaSigmaRoots = [][2]string{
	{".github/workflows", "ci-workflow"}, {".githooks", "git-hook"}, {"scripts", "script"},
	{"internal/guard", "guard"}, {"internal/hook", "hook"}, {"internal/updater", "updater"}, {"proofs", "proof"},
}

// IsPathIgnoredByStignore evaluates Syncthing .stignore rules top-to-bottom
// (first-match-wins) with '!' negation and parent-directory short-circuiting.
func IsPathIgnoredByStignore(stignoreContent, relPath string) bool {
	rel := strings.TrimPrefix(strings.TrimPrefix(path.Clean(filepath.ToSlash(relPath)), "./"), "/")
	if rel == "" || rel == "." {
		return false
	}
	globRep := strings.NewReplacer(`\*\*`, `.*`, `\*`, `[^/]*`, `\?`, `[^/]`)
	eval := func(tgt string) bool {
		for _, raw := range strings.Split(stignoreContent, "\n") {
			l := strings.TrimSpace(strings.TrimSuffix(raw, "\r"))
			if l == "" || strings.HasPrefix(l, "//") || strings.HasPrefix(l, "#include") {
				continue
			}
			neg, ci := false, false
			for strings.HasPrefix(l, "!") || strings.HasPrefix(l, "(?i)") || strings.HasPrefix(l, "(?d)") {
				neg, ci = neg || strings.HasPrefix(l, "!"), ci || strings.HasPrefix(l, "(?i)")
				l = strings.TrimPrefix(strings.TrimPrefix(strings.TrimPrefix(l, "!"), "(?i)"), "(?d)")
			}
			p := strings.TrimSuffix(strings.TrimSpace(l), "/")
			if p == "" {
				continue
			}
			prefix := map[bool]string{true: `(?i)`}[ci] + map[bool]string{true: `^`, false: `(?:^|/)`}[strings.HasPrefix(p, "/") || strings.Contains(p, "/")]
			if re, err := regexp.Compile(prefix + globRep.Replace(regexp.QuoteMeta(strings.TrimPrefix(p, "/"))) + `$`); err == nil && re.MatchString(tgt) {
				return !neg
			}
		}
		return false
	}
	for parts, i := strings.Split(rel, "/"), 1; i < len(parts); i++ {
		if eval(strings.Join(parts[:i], "/")) {
			return true
		}
	}
	return eval(rel)
}

// SyncSecuritySurfaces inventories DeltaSigma files, verifies .gitignore quarantine
// and Syncthing .stignore mobile-sync safety, and optionally writes security-surfaces.md atomically.
func SyncSecuritySurfaces(repoDir string, updateFile bool) (*SecSurfaceReport, error) {
	outPath := filepath.Join(repoDir, "security-surfaces.md")
	rep := &SecSurfaceReport{Command: "galdra sec sync-surfaces", RepoDir: repoDir, OutputPath: outPath, CriticalSyncSafe: true, Surfaces: []SurfaceEntry{}}
	for _, root := range deltaSigmaRoots {
		if err := filepath.WalkDir(filepath.Join(repoDir, filepath.FromSlash(root[0])), func(p string, d fs.DirEntry, wErr error) error {
			if wErr != nil || d.IsDir() {
				return nil
			}
			sum, err := fileSHA256(p)
			if err == nil {
				rel, _ := filepath.Rel(repoDir, p)
				rep.Surfaces = append(rep.Surfaces, SurfaceEntry{Path: filepath.ToSlash(rel), SHA256: sum, Category: root[1]})
			}
			return err
		}); err != nil {
			return nil, err
		}
	}
	sort.Slice(rep.Surfaces, func(i, j int) bool { return rep.Surfaces[i].Path < rep.Surfaces[j].Path })
	gitRaw, _ := os.ReadFile(filepath.Join(repoDir, ".gitignore"))
	gitSet := map[string]bool{}
	for _, l := range strings.Split(string(gitRaw), "\n") {
		gitSet[strings.TrimPrefix(strings.TrimSpace(strings.TrimSuffix(l, "\r")), "/")] = true
	}
	rep.GitIgnored = gitSet["security-surfaces.md"] && gitSet["PENDENCES.md"]
	_, errDir := os.Stat(filepath.Join(repoDir, ".stfolder"))
	stRaw, errIgn := os.ReadFile(filepath.Join(repoDir, ".stignore"))
	rep.MobileSyncActive = errDir == nil || errIgn == nil
	for _, f := range []string{"security-surfaces.md", "PENDENCES.md"} {
		if !gitSet[f] {
			rep.Violations = append(rep.Violations, "sec.gitignore_missing_quarantine: "+f)
		}
		if rep.MobileSyncActive && IsPathIgnoredByStignore(string(stRaw), f) {
			rep.CriticalSyncSafe = false
			rep.Violations = append(rep.Violations, "sec.critical_mobile_sync_blocked: "+f)
		}
	}
	if updateFile {
		var b strings.Builder
		fmt.Fprintf(&b, "# Security Surfaces Inventory\n\n- Generated (UTC): `%s`\n- Quarantine `.gitignore`: `%v`\n- Mobile Sync Active: `%v` (Safe: `%v`)\n\n## DeltaSigma Surfaces\n\n",
			time.Now().UTC().Format(time.RFC3339), rep.GitIgnored, rep.MobileSyncActive, rep.CriticalSyncSafe)
		for _, s := range rep.Surfaces {
			fmt.Fprintf(&b, "- `%s` (`%s`): `%s`\n", s.Path, s.Category, s.SHA256)
		}
		tmp, err := os.CreateTemp(repoDir, ".security-surfaces-*.tmp")
		if err != nil {
			return nil, err
		}
		if _, wErr := tmp.WriteString(b.String()); wErr != nil || tmp.Close() != nil {
			_ = os.Remove(tmp.Name())
			return nil, fmt.Errorf("atomic write failed")
		}
		if err := os.Rename(tmp.Name(), outPath); err != nil {
			return nil, err
		}
	}
	rep.OK = len(rep.Violations) == 0
	return rep, nil
}

func fileSHA256(p string) (string, error) {
	b, err := os.ReadFile(p)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:]), nil
}
