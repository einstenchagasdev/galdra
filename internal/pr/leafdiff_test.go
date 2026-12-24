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
