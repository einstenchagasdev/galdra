package hook

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func seedSurfaceRepo(t *testing.T, gitignore, stignore string, withStfolder bool) string {
	t.Helper()
	dir := t.TempDir()
	hookDir := filepath.Join(dir, "internal", "hook")
	if err := os.MkdirAll(hookDir, 0o755); err != nil {
		t.Fatalf("mkdir internal/hook: %v", err)
	}
	if err := os.WriteFile(filepath.Join(hookDir, "sample.go"), []byte("package hook\n"), 0o644); err != nil {
		t.Fatalf("write sample.go: %v", err)
	}
	if gitignore != "" {
		if err := os.WriteFile(filepath.Join(dir, ".gitignore"), []byte(gitignore), 0o644); err != nil {
			t.Fatalf("write .gitignore: %v", err)
		}
	}
	if withStfolder {
		if err := os.MkdirAll(filepath.Join(dir, ".stfolder"), 0o755); err != nil {
			t.Fatalf("mkdir .stfolder: %v", err)
		}
	}
	if stignore != "" {
		if err := os.WriteFile(filepath.Join(dir, ".stignore"), []byte(stignore), 0o644); err != nil {
			t.Fatalf("write .stignore: %v", err)
		}
	}
	return dir
}

func TestStignoreTopToBottomPrecedence(t *testing.T) {
	blockedRules := "*.md\n!security-surfaces.md\n!PENDENCES.md\n"
	if !IsPathIgnoredByStignore(blockedRules, "security-surfaces.md") {
		t.Fatal("expected security-surfaces.md to be IGNORED when *.md precedes negation")
	}

	safeRules := "!security-surfaces.md\n!PENDENCES.md\n*.md\n"
	if IsPathIgnoredByStignore(safeRules, "security-surfaces.md") {
		t.Fatal("expected security-surfaces.md to be ALLOWED when negation precedes *.md")
	}
	if IsPathIgnoredByStignore(safeRules, "PENDENCES.md") {
		t.Fatal("expected PENDENCES.md to be ALLOWED when negation precedes *.md")
	}
	if !IsPathIgnoredByStignore(safeRules, "notes.md") {
		t.Fatal("expected notes.md to be IGNORED by *.md")
	}

	parentIgnore := "ops\n!ops/security-surfaces.md\n"
	if !IsPathIgnoredByStignore(parentIgnore, "ops/security-surfaces.md") {
		t.Fatal("expected ignored parent directory ops/ to block ops/security-surfaces.md")
	}
}

func TestSyncSecuritySurfacesGitIgnoreAndMobileSync(t *testing.T) {
	t.Run("missing_gitignore_quarantine", func(t *testing.T) {
		dir := seedSurfaceRepo(t, "security-surfaces.md\n", "", false)
		rep, err := SyncSecuritySurfaces(dir, false)
		if err != nil {
			t.Fatalf("SyncSecuritySurfaces error: %v", err)
		}
		if rep.OK || rep.GitIgnored {
			t.Fatalf("expected failure when PENDENCES.md is missing from .gitignore: %+v", rep)
		}
		if rep.MobileSyncActive || !rep.CriticalSyncSafe {
			t.Fatalf("expected inactive mobile sync to stay CriticalSyncSafe=true: %+v", rep)
		}
	})

	t.Run("mobile_sync_blocked_by_bad_stignore_order", func(t *testing.T) {
		dir := seedSurfaceRepo(t, "security-surfaces.md\nPENDENCES.md\n", "*.md\n!security-surfaces.md\n!PENDENCES.md\n", true)
		rep, err := SyncSecuritySurfaces(dir, false)
		if err != nil {
			t.Fatalf("SyncSecuritySurfaces error: %v", err)
		}
		if rep.OK || !rep.MobileSyncActive || rep.CriticalSyncSafe {
			t.Fatalf("expected critical_mobile_sync_blocked violation, got %+v", rep)
		}
		if !strings.Contains(strings.Join(rep.Violations, "\n"), "sec.critical_mobile_sync_blocked") {
			t.Fatalf("missing sec.critical_mobile_sync_blocked violation: %v", rep.Violations)
		}
	})

	t.Run("mobile_sync_safe_and_atomic_write", func(t *testing.T) {
		dir := seedSurfaceRepo(t, "security-surfaces.md\nPENDENCES.md\n", "!security-surfaces.md\n!PENDENCES.md\n*.md\n", true)
		rep, err := SyncSecuritySurfaces(dir, true)
		if err != nil {
			t.Fatalf("SyncSecuritySurfaces error: %v", err)
		}
		if !rep.OK || !rep.GitIgnored || !rep.MobileSyncActive || !rep.CriticalSyncSafe {
			t.Fatalf("expected clean report, got %+v", rep)
		}
		if len(rep.Surfaces) != 1 || rep.Surfaces[0].Path != "internal/hook/sample.go" {
			t.Fatalf("unexpected surfaces: %+v", rep.Surfaces)
		}
		content, err := os.ReadFile(filepath.Join(dir, "security-surfaces.md"))
		if err != nil {
			t.Fatalf("read security-surfaces.md: %v", err)
		}
		if text := string(content); !strings.Contains(text, rep.Surfaces[0].SHA256) || strings.Contains(text, "| --- |") {
			t.Fatalf("unexpected security-surfaces.md content:\n%s", text)
		}
		entries, _ := os.ReadDir(dir)
		for _, e := range entries {
			if strings.HasPrefix(e.Name(), ".security-surfaces-") {
				t.Fatalf("leftover temp file after atomic rename: %s", e.Name())
			}
		}
	})
}
