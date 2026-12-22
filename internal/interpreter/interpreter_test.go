package interpreter

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestGoldenFixtures(t *testing.T) {
	tests := []struct {
		name       string
		fixture    string
		wantReason ErrorReason
	}{
		{
			name:       "valid_oss_intelligence",
			fixture:    "valid_oss_intelligence.galdra",
			wantReason: "",
		},
		{
			name:       "valid_dual_graph",
			fixture:    "valid_dual_graph.galdra",
			wantReason: "",
		},
		{
			name:       "invalid_cycle",
			fixture:    "invalid_cycle.galdra",
			wantReason: ErrCycleDetected,
		},
		{
			name:       "invalid_undefined_symbol",
			fixture:    "invalid_undefined_symbol.galdra",
			wantReason: ErrUndefinedSymbol,
		},
		{
			name:       "invalid_template_arg",
			fixture:    "invalid_template_arg.galdra",
			wantReason: ErrInvalidTemplateArg,
		},
		{
			name:       "invalid_syntax",
			fixture:    "invalid_syntax.galdra",
			wantReason: ErrSyntaxInvalid,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join("testdata", tc.fixture))
			if err != nil {
				t.Fatalf("failed to read fixture %s: %v", tc.fixture, err)
			}

			ast, err := Parse(string(data))
			if err == nil {
				err = Typecheck(ast)
			}

			if tc.wantReason == "" {
				if err != nil {
					t.Fatalf("expected valid parse+typecheck, got error: %v", err)
				}
				return
			}

			if err == nil {
				t.Fatalf("expected error %q, got nil", tc.wantReason)
			}
			var ce *CompileError
			if !errors.As(err, &ce) {
				t.Fatalf("expected *CompileError, got %T: %v", err, err)
			}
			if ce.Reason != tc.wantReason {
				t.Fatalf("expected reason %q, got %q (%s)", tc.wantReason, ce.Reason, ce.Message)
			}
			if ce.Line <= 0 || ce.Column <= 0 {
				t.Fatalf("expected positive line/column, got %d:%d", ce.Line, ce.Column)
			}
		})
	}
}

func TestHardenedCompilerAndEvaluator(t *testing.T) {
	t.Run("dir_preserves_kind", func(t *testing.T) {
		src := `script s() { pure_container eng { dir codebase {} vault inf {} } }`
		ast, err := Parse(src)
		if err != nil {
			t.Fatalf("ParseSource: %v", err)
		}
		if err := Typecheck(ast); err != nil {
			t.Fatalf("Typecheck: %v", err)
		}
		plan, err := EvaluateScript(ast, "s", nil)
		if err != nil {
			t.Fatalf("EvaluateScript: %v", err)
		}
		if len(plan.Nodes) != 3 {
			t.Fatalf("expected 3 nodes, got %d", len(plan.Nodes))
		}
		if plan.Nodes[1].Kind != "dir" || plan.Nodes[2].Kind != "vault" {
			t.Fatalf("expected dir then vault, got %q then %q", plan.Nodes[1].Kind, plan.Nodes[2].Kind)
		}
	})

	t.Run("eval_params_and_missing_arg", func(t *testing.T) {
		src := `script s(name: string) { vault "v-${name}" { first_leaf: "${name}-00" } }`
		ast, err := Parse(src)
		if err != nil {
			t.Fatalf("ParseSource: %v", err)
		}
		if err := Typecheck(ast); err != nil {
			t.Fatalf("Typecheck: %v", err)
		}
		plan, err := EvaluateScript(ast, "s", map[string]string{"name": "alpha"})
		if err != nil {
			t.Fatalf("EvaluateScript: %v", err)
		}
		if plan.Nodes[0].RelPath != "v-alpha" || plan.Nodes[0].FirstLeaf != "alpha-00" {
			t.Fatalf("unexpected interpolation: %+v", plan.Nodes[0])
		}
		_, err = EvaluateScript(ast, "s", map[string]string{})
		var ce *CompileError
		if !errors.As(err, &ce) || ce.Reason != ErrMissingRequiredArg {
			t.Fatalf("expected ErrMissingRequiredArg, got %v", err)
		}
	})

	t.Run("single_pass_interpolation_no_double_expand", func(t *testing.T) {
		src := `script s(a: string, b: string) { vault "${a}-${b}" {} }`
		ast, err := Parse(src)
		if err != nil {
			t.Fatalf("ParseSource: %v", err)
		}
		plan, err := EvaluateScript(ast, "s", map[string]string{"a": "${b}", "b": "x"})
		if err != nil {
			t.Fatalf("EvaluateScript: %v", err)
		}
		if plan.Nodes[0].RelPath != "${b}-x" {
			t.Fatalf("expected single-pass '${b}-x', got %q", plan.Nodes[0].RelPath)
		}
	})

	t.Run("path_traversal_rejected", func(t *testing.T) {
		src := `script s(p: string) { vault "${p}" {} }`
		ast, err := Parse(src)
		if err != nil {
			t.Fatalf("ParseSource: %v", err)
		}
		for _, bad := range []string{"../escape", "/abs/path"} {
			_, err := EvaluateScript(ast, "s", map[string]string{"p": bad})
			var ce *CompileError
			if !errors.As(err, &ce) || ce.Reason != ErrInvalidTemplateArg {
				t.Fatalf("expected ErrInvalidTemplateArg for %q, got %v", bad, err)
			}
		}
	})

	t.Run("duplicate_symbols_rejected", func(t *testing.T) {
		cases := []string{
			`script s() {} script s() {}`,
			`script s() { pure_container c {} pure_container c {} }`,
			`script s() { pure_container c { vault v {} dir v {} } }`,
		}
		for _, src := range cases {
			ast, err := Parse(src)
			if err != nil {
				t.Fatalf("Parse(%s): %v", src, err)
			}
			err = Typecheck(ast)
			var ce *CompileError
			if !errors.As(err, &ce) || ce.Reason != ErrInvalidTemplateArg {
				t.Fatalf("expected ErrInvalidTemplateArg for %q, got %v", src, err)
			}
		}
	})

	t.Run("container_cycle_rejected", func(t *testing.T) {
		src := `script s() {
			pure_container a { requires: b == done }
			pure_container b { requires: a == done }
		}`
		ast, err := Parse(src)
		if err != nil {
			t.Fatalf("ParseSource: %v", err)
		}
		err = Typecheck(ast)
		var ce *CompileError
		if !errors.As(err, &ce) || ce.Reason != ErrCycleDetected {
			t.Fatalf("expected ErrCycleDetected, got %v", err)
		}
	})

	t.Run("pipeline_arrow_without_spaces", func(t *testing.T) {
		src := `script s() { vault v { pipeline: W0->W1->W2 } }`
		ast, err := Parse(src)
		if err != nil {
			t.Fatalf("ParseSource: %v", err)
		}
		if err := Typecheck(ast); err != nil {
			t.Fatalf("Typecheck: %v", err)
		}
		if len(ast.Scripts[0].Vaults[0].Pipeline) != 3 {
			t.Fatalf("expected 3 pipeline stages, got %v", ast.Scripts[0].Vaults[0].Pipeline)
		}
	})
}
