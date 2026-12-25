// Unit tests for deterministic Blast-Radius Tree rendering and header comment extraction.
package pr

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf8"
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

func TestCompactIndexedTreeAndAdaptiveLeafCards(t *testing.T) {
	t.Parallel()
	files := []ChangedFile{
		{
			Path: "internal/pr/leafdiff.go", Status: "M",
			Leaves: []SemanticLeaf{
				{
					Kind: "func", Name: "DiffSemanticLeaves", Status: "~",
					AddedLines: 1, RemovedLines: 1, ChangedLines: 2, RenderMode: "literal",
					LiteralDiff: []string{"- return nil", "+ return extractFallbackHunk(path, src)"},
				},
				{
					Kind: "func", Name: "LargeRender", Status: "+",
					AddedLines: 12, RemovedLines: 0, ChangedLines: 12, RenderMode: "synthesize",
					SummaryHint: "func LargeRender(files []ChangedFile) string",
				},
			},
		},
		{Path: "stg-prx-graphs/v1/1.2/1.2.0.17-stg.md", Status: "A", Comment: "Wave 17 contract"},
		{Path: ".github/workflows/ci.yml", Status: "M"},
	}

	plainTree := BuildCompactIndexedTree(files, 52, false)
	if strings.Contains(plainTree, "\x1b[") {
		t.Fatalf("plain compact tree leaked ANSI:\n%s", plainTree)
	}
	if err := ValidateUnabbreviatedTree(plainTree, files); err != nil {
		t.Fatalf("compact tree failed unabbreviated check: %v\n%s", err, plainTree)
	}
	for _, line := range strings.Split(strings.TrimRight(plainTree, "\n"), "\n") {
		if cols := utf8.RuneCountInString(line); cols > 52 {
			t.Fatalf("compact tree line exceeds 52 cols (%d): %q", cols, line)
		}
	}
	for _, want := range []string{"[#1]", "[#2]", "[#3]", "├─ ", "└─ "} {
		if !strings.Contains(plainTree, want) {
			t.Fatalf("compact tree missing %q:\n%s", want, plainTree)
		}
	}

	// Negative controls on compact 2-space tree abbreviations
	for _, bad := range []string{".\n└─ docs/{a,b}.md [M] [#1]\n", ".\n└─ ...\n"} {
		if err := ValidateUnabbreviatedTree(bad, files); err == nil {
			t.Fatalf("expected abbreviated compact tree to fail closed:\n%s", bad)
		}
	}

	coloredTree := BuildCompactIndexedTree(files, 52, true)
	if !strings.Contains(coloredTree, "\x1b[36m") || !strings.Contains(coloredTree, "\x1b[38;5;208m") {
		t.Fatalf("colored compact tree missing code/sensitive ANSI codes:\n%q", coloredTree)
	}
	if err := ValidateUnabbreviatedTree(coloredTree, files); err != nil {
		t.Fatalf("colored compact tree failed unabbreviated check: %v", err)
	}

	plainCards := RenderAdaptiveLeafCards(files, false)
	if strings.Contains(plainCards, "\x1b[") {
		t.Fatalf("plain leaf cards leaked ANSI:\n%s", plainCards)
	}
	for _, want := range []string{
		"[#1] .github/workflows/ci.yml [M]",
		"[#2] internal/pr/leafdiff.go [M]",
		"```diff\n- return nil\n+ return extractFallbackHunk(path, src)\n```",
		"[SYNTHESIS REQUIRED: >5L]",
		"hint: func LargeRender(files []ChangedFile) string",
		"[#3] stg-prx-graphs/v1/1.2/1.2.0.17-stg.md [A]",
	} {
		if !strings.Contains(plainCards, want) {
			t.Fatalf("plain leaf cards missing %q:\n%s", want, plainCards)
		}
	}

	coloredCards := RenderAdaptiveLeafCards(files, true)
	if !strings.Contains(coloredCards, "\x1b[32m+\x1b[0m \x1b[35mreturn\x1b[0m extractFallbackHunk") || !strings.Contains(coloredCards, "\x1b[31m-\x1b[0m \x1b[35mreturn\x1b[0m nil") {
		t.Fatalf("colored leaf cards missing ANSI green/red literal diff:\n%q", coloredCards)
	}
}

func TestRenderAdaptiveLeafCardsLongLineReason(t *testing.T) {
	t.Parallel()
	files := []ChangedFile{{
		Path:   "docs/adr-graph/sample.md",
		Status: "M",
		Leaves: []SemanticLeaf{{
			Kind:         "section",
			Name:         "Context",
			Status:       "~",
			AddedLines:   1,
			RemovedLines: 1,
			ChangedLines: 2,
			RenderMode:   "synthesize",
			SummaryHint:  "## Context",
		}},
	}}
	out := RenderAdaptiveLeafCards(files, false)
	if !strings.Contains(out, "[SYNTHESIS REQUIRED: >240c]") {
		t.Fatalf("expected [SYNTHESIS REQUIRED: >240c] for <=5L long-line fallback, got:\n%s", out)
	}
}
