package hook

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestUpsertAntigravityHooksJSONPreservesSiblingsAndVerifiesDoctor(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "galdra")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\necho '{}'\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	existing := `{
  "no-tables-prose-guard": {
    "enabled": true,
    "Stop": [{"type": "command", "command": "` + bin + `", "timeout": 5}]
  }
}`
	hooksPath := filepath.Join(dir, "hooks.json")
	if err := os.WriteFile(hooksPath, []byte(existing), 0o644); err != nil {
		t.Fatal(err)
	}

	rep, err := UpsertAntigravityHooksJSON(dir, bin)
	if err != nil || !rep.OK || len(rep.PreservedSibling) != 1 || rep.PreservedSibling[0] != "no-tables-prose-guard" {
		t.Fatalf("unexpected upsert report: err=%v rep=%+v", err, rep)
	}
	raw, _ := os.ReadFile(hooksPath)
	var parsed map[string]any
	if err := json.Unmarshal(raw, &parsed); err != nil {
		t.Fatal(err)
	}
	if _, ok := parsed["no-tables-prose-guard"]; !ok {
		t.Fatal("sibling hook was clobbered by UpsertAntigravityHooksJSON")
	}
	if _, ok := parsed["galdra-pr-review"]; !ok {
		t.Fatal("galdra-pr-review entry missing after UpsertAntigravityHooksJSON")
	}
	doc, err := VerifyHooksJSON(hooksPath, "")
	if err != nil || !doc.OK {
		t.Fatalf("VerifyHooksJSON failed after non-destructive upsert: err=%v doc=%+v", err, doc)
	}
}
