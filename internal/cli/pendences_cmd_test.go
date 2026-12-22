// Unit tests for `galdra pendences list|done` deterministic ledger parsing and atomic removal.
package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPendencesListAndDone(t *testing.T) {
	tmp := t.TempDir()
	ledger := filepath.Join(tmp, "PENDENCES.md")
	initial := "# Pendences\n\n- **P-01** | First problem\n- **P-02** | Second problem\n"
	if err := os.WriteFile(ledger, []byte(initial), 0o644); err != nil {
		t.Fatal(err)
	}

	var out bytes.Buffer
	if err := Run([]string{"pendences", "list", "--file", ledger, "--json"}, &out); err != nil {
		t.Fatalf("pendences list failed: %v", err)
	}
	var listed pendencesListPayload
	if err := json.Unmarshal(out.Bytes(), &listed); err != nil {
		t.Fatalf("unmarshal list: %v", err)
	}
	if listed.Count != 2 || listed.Items[0].ID != "P-01" {
		t.Fatalf("unexpected list payload: %+v", listed)
	}

	out.Reset()
	if err := Run([]string{"pendences", "done", "P-01", "--file", ledger, "--json"}, &out); err != nil {
		t.Fatalf("pendences done failed: %v", err)
	}
	raw, _ := os.ReadFile(ledger)
	if strings.Contains(string(raw), "P-01") || !strings.Contains(string(raw), "P-02") {
		t.Fatalf("expected P-01 removed and P-02 preserved, got:\n%s", string(raw))
	}

	out.Reset()
	if err := Run([]string{"pendences", "done", "P-99", "--file", ledger}, &out); err == nil {
		t.Fatalf("expected fail-closed error for missing ID P-99")
	}
}
