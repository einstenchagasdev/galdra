package hook

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func setupAntigravityHookInstall(t *testing.T, scriptBody string, executable bool) (string, string, string) {
	t.Helper()
	prefix := t.TempDir()
	binDir := filepath.Join(prefix, "bin")
	shareDir := filepath.Join(prefix, "share", "galdra")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(shareDir, 0o755); err != nil {
		t.Fatal(err)
	}
	binPath := filepath.Join(binDir, "galdra")
	mode := os.FileMode(0o755)
	if !executable {
		mode = 0o644
	}
	if err := os.WriteFile(binPath, []byte(scriptBody), mode); err != nil {
		t.Fatal(err)
	}
	hooksPath := filepath.Join(shareDir, "hooks.json")
	hooksJSON := fmt.Sprintf(`{
  "galdra-pr-review": {
    "enabled": true,
    "PreInvocation": [{"type": "command", "command": "%s hook pre-invocation", "timeout": 10}],
    "Stop": [{"type": "command", "command": "%s hook stop", "timeout": 10}]
  }
}`, binPath, binPath)
	if err := os.WriteFile(hooksPath, []byte(hooksJSON), 0o644); err != nil {
		t.Fatal(err)
	}
	binSum, _ := fileSHA256(binPath)
	hooksSum, _ := fileSHA256(hooksPath)
	manifestPath := filepath.Join(shareDir, "manifest.sha256")
	manifest := fmt.Sprintf("%s  bin/galdra\n%s  share/galdra/hooks.json\n", binSum, hooksSum)
	if err := os.WriteFile(manifestPath, []byte(manifest), 0o644); err != nil {
		t.Fatal(err)
	}
	return hooksPath, manifestPath, binPath
}

func checkStatus(rep *HookDoctorReport, name string) string {
	for _, c := range rep.Checks {
		if c.Name == name {
			return c.Status
		}
	}
	return ""
}

func TestVerifyHooksJSONDualSchemaAndSabotageControls(t *testing.T) {
	const healthyScript = "#!/bin/sh\necho '{}'\n"

	t.Run("valid_antigravity_prefix_manifest_pass", func(t *testing.T) {
		hooksPath, manifestPath, _ := setupAntigravityHookInstall(t, healthyScript, true)
		rep, err := VerifyHooksJSON(hooksPath, manifestPath)
		if err != nil || !rep.OK || rep.Client != "antigravity" || len(rep.Checks) != 7 {
			t.Fatalf("expected healthy 7-check Antigravity report, got err=%v rep=%+v", err, rep)
		}
	})

	t.Run("valid_claude_nested_hooks_pass", func(t *testing.T) {
		_, _, binPath := setupAntigravityHookInstall(t, healthyScript, true)
		hooksPath := filepath.Join(t.TempDir(), "hooks.json")
		claudeJSON := fmt.Sprintf(`{
  "hooks": {
    "PreInvocation": [{"matcher": "*", "hooks": [{"type": "command", "command": "%s hook pre-invocation"}]}],
    "Stop": [{"matcher": "*", "hooks": [{"type": "command", "command": "%s hook stop"}]}]
  }
}`, binPath, binPath)
		_ = os.WriteFile(hooksPath, []byte(claudeJSON), 0o644)
		rep, err := VerifyHooksJSON(hooksPath, "")
		if err != nil || !rep.OK || rep.Client != "claude" {
			t.Fatalf("expected healthy Claude nested report, got err=%v rep=%+v", err, rep)
		}
	})

	t.Run("sabotage_invalid_json", func(t *testing.T) {
		hooksPath := filepath.Join(t.TempDir(), "hooks.json")
		_ = os.WriteFile(hooksPath, []byte(`{"galdra": {invalid`), 0o644)
		rep, err := VerifyHooksJSON(hooksPath, "")
		if err != nil || rep.OK || checkStatus(rep, "hooks_json_exists_and_valid") != "fail" {
			t.Fatalf("expected invalid json failure, got err=%v rep=%+v", err, rep)
		}
	})

	t.Run("sabotage_non_executable_binary", func(t *testing.T) {
		hooksPath, manifestPath, _ := setupAntigravityHookInstall(t, healthyScript, false)
		rep, err := VerifyHooksJSON(hooksPath, manifestPath)
		if err != nil || rep.OK || checkStatus(rep, "command_binary_executable") != "fail" {
			t.Fatalf("expected executable check failure, got err=%v rep=%+v", err, rep)
		}
	})

	t.Run("sabotage_dead_wildcard_post_tool_use", func(t *testing.T) {
		_, _, binPath := setupAntigravityHookInstall(t, healthyScript, true)
		hooksPath := filepath.Join(t.TempDir(), "hooks.json")
		wild := fmt.Sprintf(`{
  "galdra-pr-review": {
    "PreInvocation": [{"type": "command", "command": "%s hook pre-invocation"}],
    "PostToolUse": [{"matcher": "*", "hooks": [{"type": "command", "command": "%s hook noop"}]}],
    "Stop": [{"type": "command", "command": "%s hook stop"}]
  }
}`, binPath, binPath, binPath)
		_ = os.WriteFile(hooksPath, []byte(wild), 0o644)
		rep, err := VerifyHooksJSON(hooksPath, "")
		if err != nil || rep.OK || checkStatus(rep, "zero_dead_wildcard_hooks") != "fail" {
			t.Fatalf("expected dead wildcard failure, got err=%v rep=%+v", err, rep)
		}
	})

	t.Run("sabotage_tampered_manifest_1byte", func(t *testing.T) {
		hooksPath, manifestPath, _ := setupAntigravityHookInstall(t, healthyScript, true)
		raw, _ := os.ReadFile(hooksPath)
		_ = os.WriteFile(hooksPath, append(raw, ' '), 0o644)
		rep, err := VerifyHooksJSON(hooksPath, manifestPath)
		if err != nil || rep.OK || checkStatus(rep, "manifest_sha256_integrity") != "fail" {
			t.Fatalf("expected 1-byte tamper failure, got err=%v rep=%+v", err, rep)
		}
	})

	t.Run("sabotage_broken_dry_run_stdout", func(t *testing.T) {
		hooksPath, manifestPath, _ := setupAntigravityHookInstall(t, "#!/bin/sh\necho 'not-json'\n", true)
		rep, err := VerifyHooksJSON(hooksPath, manifestPath)
		if err != nil || rep.OK || checkStatus(rep, "dry_run_protojson_probe") != "fail" {
			t.Fatalf("expected dry-run failure, got err=%v rep=%+v", err, rep)
		}
	})
}
