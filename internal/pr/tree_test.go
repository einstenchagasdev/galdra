package pr

import (
	"strings"
	"testing"
)

func TestBuildBlastRadiusTreeDeterministic(t *testing.T) {
	files := []ChangedFile{
		{Path: "stg-prx-graphs/goals.md", Status: "M"},
		{Path: "internal/pr/tree.go", Status: "A"},
		{Path: "internal/pr/preview.go", Status: "M"},
		{Path: "README.md", Status: "D"},
	}
	tree := BuildBlastRadiusTree(files)
	for _, want := range []string{
		".\n",
		"internal/",
		"pr/",
		"preview.go [M]",
		"tree.go [A]",
		"stg-prx-graphs/",
		"goals.md [M]",
		"README.md [D]",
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
