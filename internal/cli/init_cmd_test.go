// Unit tests for `galdra init` full phase scaffolding and fail-closed traversal rejection.
package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestInitFullAndTraversalRejection(t *testing.T) {
	tmpHome := t.TempDir()
	t.Setenv("HOME", tmpHome)

	var out bytes.Buffer
	if err := Run([]string{"init", "full", "acme/demo", "--json"}, &out); err != nil {
		t.Fatalf("init full failed: %v", err)
	}
	var payload map[string]any
	if err := json.Unmarshal(out.Bytes(), &payload); err != nil {
		t.Fatalf("invalid json output: %v (%s)", err, out.String())
	}
	for _, phase := range []string{"recognition", "hierarchy", "engagement"} {
		dir := filepath.Join(tmpHome, "acme", "demo", phase)
		if st, err := os.Stat(dir); err != nil || !st.IsDir() {
			t.Fatalf("expected phase dir %s to exist", dir)
		}
	}

	out.Reset()
	if err := Run([]string{"init", "full", "../escape"}, &out); err == nil {
		t.Fatalf("expected path traversal rejection, got nil error")
	}
	if out.Len() != 0 {
		t.Fatalf("expected zero stdout bytes on contract error, got %q", out.String())
	}
}

func TestInitDryRunZeroDiskMutation(t *testing.T) {
	tmpHome := t.TempDir()
	t.Setenv("HOME", tmpHome)

	var out bytes.Buffer
	if err := Run([]string{"init", "full", "acme/dry", "--dry-run", "--json"}, &out); err != nil {
		t.Fatalf("init --dry-run failed: %v", err)
	}
	var payload map[string]any
	if err := json.Unmarshal(out.Bytes(), &payload); err != nil {
		t.Fatalf("invalid dry-run json: %v (%s)", err, out.String())
	}
	if payload["dry_run"] != true {
		t.Fatalf("expected dry_run=true, got %+v", payload)
	}
	if _, err := os.Stat(filepath.Join(tmpHome, "acme", "dry")); !os.IsNotExist(err) {
		t.Fatalf("dry-run mutated disk")
	}
}
