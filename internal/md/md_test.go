package md

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestReadSections(t *testing.T) {
	p := filepath.Join(t.TempDir(), "r.md")
	if m, ok, err := ReadSections(p, "galdra:wave"); m != nil || ok || err != nil {
		t.Fatal("missing file")
	}
	doc := "# h\n\n<!-- galdra:wave:W0:start -->\n## W0\n\n```text\nrepo: a/b\ndefault_branch: main\n```\n<!-- galdra:wave:W0:end -->\n"
	os.WriteFile(p, []byte(doc), 0o644)
	m, ok, err := ReadSections(p, "galdra:wave")
	if err != nil || !ok || m["W0"]["default_branch"] != "main" || m["W0"]["repo"] != "a/b" {
		t.Fatal(m, ok, err)
	}
}

func TestRequirePhaseInitEng(t *testing.T) {
	err := RequirePhaseInit(t.TempDir(), "engagement")
	if err == nil || !strings.Contains(err.Error(), "galdra init eng") {
		t.Fatal(err)
	}
}
