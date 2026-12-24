// Unit tests for deterministic Blast-Radius Tree rendering and header comment extraction.
package pr

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBuildBlastRadiusTreeWithComments(t *testing.T) {
	tmp := t.TempDir()
	mdPath := filepath.Join(tmp, "docs", "note.md")
	goPath := filepath.Join(tmp, "internal", "pr", "tree.go")
	if err := os.MkdirAll(filepath.Dir(mdPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(goPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(mdPath, []byte("# Canonical Blast-Radius Rule\n\nBody.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(goPath, []byte("// Deterministic PR tree renderer.\npackage pr\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	files := annotateChangedFiles(tmp, []ChangedFile{
		{Path: "docs/note.md", Status: "A"},
		{Path: "internal/pr/tree.go", Status: "M"},
		{Path: "old.md", Status: "D"},
	})
	tree := BuildBlastRadiusTree(files)
	for _, want := range []string{
		"note.md [A]  # Canonical Blast-Radius Rule",
		"tree.go [M]  # Deterministic PR tree renderer.",
		"old.md [D]  # deleted file",
	} {
		if !strings.Contains(tree, want) {
			t.Fatalf("expected tree to contain %q, got:\n%s", want, tree)
		}
	}
}

func TestParseNameStatusZHandlesRenames(t *testing.T) {
	raw := "A\x00internal/pr/tree.go\x00M\x00internal/pr/preview.go\x00R100\x00old/a.md\x00new/b.md\x00"
	got := parseNameStatusZ(raw)
	if len(got) != 3 {
		t.Fatalf("expected 3 changed files, got %d: %+v", len(got), got)
	}
	if got[2].Path != "new/b.md" || got[2].Status != "R" {
		t.Fatalf("expected renamed path new/b.md [R], got %+v", got[2])
	}
}

func TestValidateUnabbreviatedTreeAndOperationCounts(t *testing.T) {
	files := []ChangedFile{
		{Path: "internal/pr/leafdiff.go", Status: "A"},
		{Path: "internal/pr/tree.go", Status: "M", Leaves: []SemanticLeaf{{Kind: "func", Name: "(*Error).WithHint", Status: "~", AddedChars: 10, RemovedChars: 5}}},
	}
	add, mod := CountOperations(files)
	if add != 1 || mod != 1 {
		t.Fatalf("CountOperations = (%d,%d), want (1,1)", add, mod)
	}
	tree := BuildBlastRadiusTree(files)
	if err := ValidateUnabbreviatedTree(tree, files); err != nil {
		t.Fatalf("expected valid unabbreviated tree with (*Error).WithHint to pass, got %v", err)
	}
	for _, bad := range []string{
		".\n└── docs/{a,b}.md [M]\n",
		".\n└── skills/* [M]\n",
		".\n├── internal/pr/tree.go [M]\n└── ...\n",
		".\n└── skills/ (10 arquivos [M])\n",
		".\n└── internal/pr/tree.go [M]\n", // omits leafdiff.go
	} {
		if err := ValidateUnabbreviatedTree(bad, files); err == nil {
			t.Fatalf("expected abbreviated/incomplete tree to fail closed:\n%s", bad)
		}
	}
}
