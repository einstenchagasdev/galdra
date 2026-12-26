package hook

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// HookInstallReport summarizes non-destructive Antigravity hooks.json upsert and verification.
type HookInstallReport struct {
	OK               bool     `json:"ok"`
	Command          string   `json:"command"`
	HooksFile        string   `json:"hooks_file"`
	GaldraBin        string   `json:"galdra_bin"`
	PreservedSibling []string `json:"preserved_siblings,omitempty"`
}

// UpsertAntigravityHooksJSON atomically merges the canonical "galdra-pr-review" hook block
// into <targetDir>/hooks.json without overwriting or deleting sibling hook entries.
func UpsertAntigravityHooksJSON(targetDir, galdraBin string) (*HookInstallReport, error) {
	if strings.TrimSpace(targetDir) == "" || strings.TrimSpace(galdraBin) == "" {
		return nil, fmt.Errorf("targetDir and galdraBin are required")
	}
	if err := os.MkdirAll(targetDir, 0o755); err != nil {
		return nil, err
	}
	hooksPath := filepath.Join(targetDir, "hooks.json")
	top := map[string]any{}
	var siblings []string
	if raw, err := os.ReadFile(hooksPath); err == nil && len(bytes.TrimSpace(raw)) > 0 {
		if jErr := json.Unmarshal(raw, &top); jErr != nil {
			return nil, fmt.Errorf("existing %s is not valid JSON: %w", hooksPath, jErr)
		}
		for k := range top {
			if k != "galdra-pr-review" {
				siblings = append(siblings, k)
			}
		}
	}
	top["galdra-pr-review"] = map[string]any{
		"enabled": true,
		"PreInvocation": []map[string]any{{
			"type":    "command",
			"command": galdraBin + " hook pre-invocation",
			"timeout": 10,
		}},
		"PreToolUse": []map[string]any{{
			"matcher": "run_command|call_mcp_tool",
			"hooks": []map[string]any{{
				"type":    "command",
				"command": galdraBin + " hook pre-tool-use",
				"timeout": 10,
			}},
		}},
		"Stop": []map[string]any{{
			"type":    "command",
			"command": galdraBin + " hook stop",
			"timeout": 10,
		}},
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(top); err != nil {
		return nil, err
	}
	tmp, err := os.CreateTemp(targetDir, ".hooks.json.tmp.*")
	if err != nil {
		return nil, err
	}
	if _, wErr := tmp.Write(buf.Bytes()); wErr != nil || tmp.Chmod(0o644) != nil || tmp.Close() != nil {
		_ = os.Remove(tmp.Name())
		return nil, fmt.Errorf("atomic write failed for %s", hooksPath)
	}
	if err := os.Rename(tmp.Name(), hooksPath); err != nil {
		_ = os.Remove(tmp.Name())
		return nil, err
	}
	return &HookInstallReport{OK: true, Command: "galdra hook install", HooksFile: hooksPath, GaldraBin: galdraBin, PreservedSibling: siblings}, nil
}
