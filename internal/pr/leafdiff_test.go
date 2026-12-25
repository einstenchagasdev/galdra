package pr

import (
	"strings"
	"testing"
)

func TestDiffSemanticLeavesGoDeclarationsAndNegativeControls(t *testing.T) {
	t.Parallel()
	base := `package sample

const MaxRetries = 3

var DefaultTimeout = 5

type Worker struct {
	ID int
}

func (w *Worker) Run(x int) int {
	return x + w.ID
}

func helper() string { return "old" }
`
	t.Run("pure_gofmt_and_blank_lines_produce_zero_leaves", func(t *testing.T) {
		t.Parallel()
		reformatted := `package sample


// Comment-only noise must not emit a semantic leaf.
const   MaxRetries   =   3


var DefaultTimeout=5

type Worker struct{
ID int
}

func (w *Worker) Run( x int ) int {

	return x+w.ID

}

func helper() string {
	return "old"
}
`
		if leaves := DiffSemanticLeaves("pkg/sample.go", base, reformatted); len(leaves) != 0 {
			t.Fatalf("expected 0 semantic leaves for gofmt/blank-line/comment-only edits, got: %+v", leaves)
		}
	})

	t.Run("detects_added_removed_modified_func_type_var_const", func(t *testing.T) {
		t.Parallel()
		head := `package sample

const MaxRetries = 5

type Worker struct {
	ID   int
	Name string
}

func (w *Worker) Run(x int) int {
	if x < 0 {
		return 0
	}
	return x + w.ID
}

func addedFunc() bool { return true }
`
		leaves := DiffSemanticLeaves("pkg/sample.go", base, head)
		want := map[string]string{
			"const:MaxRetries":   "~",
			"var:DefaultTimeout": "-",
			"type:Worker":        "~",
			"func:(*Worker).Run": "~",
			"func:helper":        "-",
			"func:addedFunc":     "+",
		}
		if len(leaves) != len(want) {
			t.Fatalf("expected %d leaves, got %d: %+v", len(want), len(leaves), leaves)
		}
		for _, lf := range leaves {
			if st, ok := want[lf.Kind+":"+lf.Name]; !ok || lf.Status != st {
				t.Fatalf("unexpected leaf %+v", lf)
			}
		}
	})
}

func TestDiffSemanticLeavesMarkdownAndTreeRendering(t *testing.T) {
	t.Parallel()
	baseMD := "# Doc\n\n## Architecture\nInitial design.\n\n### Edge Cases\nNone.\n\n<!-- meta:start -->\nversion: 1\n<!-- meta:end -->\n"
	headMD := "# Doc\n\n## Architecture\nInitial design with AST diffing.\n\n## Security\nFail-closed.\n\n<!-- meta:start -->\nversion: 2\n<!-- meta:end -->\n"
	if leaves := DiffSemanticLeaves("docs/design.md", baseMD, headMD); len(leaves) != 4 {
		t.Fatalf("expected 4 markdown leaves, got %+v", leaves)
	}
	wsMD := "# Doc\n\n\n## Architecture\nInitial design.   \n\n\n### Edge Cases\nNone.\n\n<!-- meta:start -->\nversion: 1\n<!-- meta:end -->\n\n"
	if got := DiffSemanticLeaves("docs/design.md", baseMD, wsMD); len(got) != 0 {
		t.Fatalf("expected 0 markdown leaves on whitespace-only edit, got %+v", got)
	}
	tree := BuildBlastRadiusTree([]ChangedFile{
		{
			Path: "internal/pr/leafdiff.go", Status: "M", Comment: "Semantic leaf diffing",
			AddedChars: 711, RemovedChars: 268,
			Leaves: []SemanticLeaf{{Kind: "func", Name: "isAllowedRemoteUncertified", Status: "~", AddedChars: 711, RemovedChars: 268}},
		},
	})
	if !strings.Contains(tree, "└── ~ func isAllowedRemoteUncertified (+711c / -268c)") {
		t.Fatalf("missing leaf line in tree:\n%s", tree)
	}
}

func TestSemanticLeafLiteralThresholdDedentAndFallbackHunks(t *testing.T) {
	t.Parallel()

	t.Run("L1_and_L5_literal_vs_L6_synthesize_boundary", func(t *testing.T) {
		t.Parallel()
		// L=1: single added line
		l1 := DiffSemanticLeaves("pkg/one.go", "package pkg\n", "package pkg\nconst One = 1\n")
		if len(l1) != 1 || l1[0].ChangedLines != 1 || l1[0].RenderMode != "literal" || len(l1[0].LiteralDiff) != 1 || l1[0].SummaryHint != "" {
			t.Fatalf("L=1 want literal with 1 line and empty hint, got: %+v", l1)
		}

		// L=5: exact threshold (5 added lines in func)
		fiveSrc := "package pkg\nfunc Five(x int) int {\n\tx++\n\tx++\n\treturn x\n}\n"
		l5 := DiffSemanticLeaves("pkg/five.go", "package pkg\n", fiveSrc)
		if len(l5) != 1 || l5[0].ChangedLines != 5 || l5[0].RenderMode != "literal" || len(l5[0].LiteralDiff) != 5 || l5[0].SummaryHint != "" {
			t.Fatalf("L=5 want literal with 5 lines and empty hint, got: %+v", l5)
		}

		// L=6: exceeds default literalMax=5 -> synthesize
		sixSrc := "package pkg\nfunc Six(x int) int {\n\tx++\n\tx++\n\tx++\n\treturn x\n}\n"
		l6 := DiffSemanticLeaves("pkg/six.go", "package pkg\n", sixSrc)
		if len(l6) != 1 || l6[0].ChangedLines != 6 || l6[0].RenderMode != "synthesize" || len(l6[0].LiteralDiff) != 0 || l6[0].SummaryHint == "" {
			t.Fatalf("L=6 want synthesize with empty LiteralDiff and non-empty SummaryHint, got: %+v", l6)
		}
		if !strings.Contains(l6[0].SummaryHint, "func Six(x int) int") {
			t.Fatalf("unexpected SummaryHint: %q", l6[0].SummaryHint)
		}
	})

	t.Run("dedents_shared_leading_tabs_in_literal_diff", func(t *testing.T) {
		t.Parallel()
		base := "package pkg\nfunc Deep(x int) int {\n\tif x > 0 {\n\t\tif x > 1 {\n\t\t\treturn x\n\t\t}\n\t}\n\treturn 0\n}\n"
		head := "package pkg\nfunc Deep(x int) int {\n\tif x > 0 {\n\t\tif x > 1 {\n\t\t\treturn x + 1\n\t\t}\n\t}\n\treturn 0\n}\n"
		leaves := DiffSemanticLeaves("pkg/deep.go", base, head)
		if len(leaves) != 1 || leaves[0].RenderMode != "literal" {
			t.Fatalf("expected 1 literal leaf, got %+v", leaves)
		}
		want := []string{"- return x", "+ return x + 1"}
		if len(leaves[0].LiteralDiff) != 2 || leaves[0].LiteralDiff[0] != want[0] || leaves[0].LiteralDiff[1] != want[1] {
			t.Fatalf("dedented LiteralDiff = %q, want %q", leaves[0].LiteralDiff, want)
		}
	})

	t.Run("fallback_hunks_for_sh_yml_lean_py_and_negative_controls", func(t *testing.T) {
		t.Parallel()
		for _, path := range []string{"scripts/check.sh", ".github/workflows/ci.yml", "formal/Proof.lean", "tools/gen.py"} {
			leaves := DiffSemanticLeaves(path, "line1\nline2\n", "line1\nline2_changed\n")
			if len(leaves) != 1 || leaves[0].Kind != "hunk" || leaves[0].Status != "~" || leaves[0].RenderMode != "literal" || leaves[0].ChangedLines != 2 {
				t.Fatalf("fallback hunk for %s failed: %+v", path, leaves)
			}
			if ws := DiffSemanticLeaves(path, "line1\nline2\n", "line1   \n\nline2\t\n"); len(ws) != 0 {
				t.Fatalf("whitespace-only edit in %s should emit 0 leaves, got %+v", path, ws)
			}
		}
		if bin := DiffSemanticLeaves("assets/blob.bin", "", "PNG\x00\x01\x02"); len(bin) != 0 {
			t.Fatalf("binary file with NUL byte must emit 0 leaves, got %+v", bin)
		}
	})

	t.Run("leaf_mode_code_and_modified_filters_added_deleted_docs", func(t *testing.T) {
		t.Parallel()
		if shouldExtractLeaves("docs/new.md", "A", "code-and-modified") {
			t.Fatal("added doc should be skipped in code-and-modified mode")
		}
		if shouldExtractLeaves("docs/old.md", "D", "code-and-modified") {
			t.Fatal("deleted doc should be skipped in code-and-modified mode")
		}
		if !shouldExtractLeaves("docs/edit.md", "M", "code-and-modified") {
			t.Fatal("modified doc must retain leaves in code-and-modified mode")
		}
		if !shouldExtractLeaves("internal/pr/color.go", "A", "code-and-modified") {
			t.Fatal("added code file must retain leaves in code-and-modified mode")
		}
	})
}

func TestSemanticLeafPreservesMultilineASTAndCapsOverwideLiteralLines(t *testing.T) {
	t.Parallel()
	base := "package pkg\nfunc List() []string {\n\treturn []string{\n\t\t\"a\",\n\t\t\"b\",\n\t}\n}\n"
	head := "package pkg\nfunc List() []string {\n\treturn []string{\n\t\t\"a\",\n\t\t\"c\",\n\t}\n}\n"
	leaves := DiffSemanticLeaves("pkg/list.go", base, head)
	if len(leaves) != 1 || leaves[0].RenderMode != "literal" || leaves[0].ChangedLines != 2 {
		t.Fatalf("multiline composite literal want 2 changed lines literal, got %+v", leaves)
	}
	if len(leaves[0].LiteralDiff) != 2 || leaves[0].LiteralDiff[0] != "- \"b\"," || leaves[0].LiteralDiff[1] != "+ \"c\"," {
		t.Fatalf("unexpected multiline literal diff: %q", leaves[0].LiteralDiff)
	}

	// Negative control: 1-line >240-char blob must route to synthesize, never dump giant line
	longLine := "package pkg\nconst Blob = \"" + strings.Repeat("x", 260) + "\"\n"
	over := DiffSemanticLeaves("pkg/blob.go", "package pkg\n", longLine)
	if len(over) != 1 || over[0].RenderMode != "synthesize" || len(over[0].LiteralDiff) != 0 {
		t.Fatalf("overwide >240c single-line leaf must route to synthesize, got %+v", over)
	}
}
