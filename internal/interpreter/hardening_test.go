// Adversarial tests for Maxwell path-collision detection, canonical sorting, and Euler MaxNodes/MaxDepth budget caps.
package interpreter

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestCaseInsensitivePathCollisionRejected(t *testing.T) {
	src := `script demo() {
  pure_container Docs {
  }
  pure_container docs {
  }
}`
	ast, err := Parse(src)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	_, err = EvaluateScript(ast, "demo", map[string]string{})
	var ce *CompileError
	if !errors.As(err, &ce) || ce.Reason != ErrPathCollision {
		t.Fatalf("expected ErrPathCollision, got %v", err)
	}
}

func TestMaxNodesBudgetExceededRejected(t *testing.T) {
	var b strings.Builder
	b.WriteString("script boom() {\n")
	for i := 0; i <= MaxNodes; i++ {
		fmt.Fprintf(&b, "  pure_container c%03d {\n  }\n", i)
	}
	b.WriteString("}\n")

	ast, err := Parse(b.String())
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	_, err = EvaluateScript(ast, "boom", map[string]string{})
	var ce *CompileError
	if !errors.As(err, &ce) || ce.Reason != ErrBudgetExceeded {
		t.Fatalf("expected ErrBudgetExceeded, got %v", err)
	}
}

func TestMaxDepthBudgetExceededRejected(t *testing.T) {
	deep := strings.Repeat("a/", MaxDepth) + "leaf"
	src := fmt.Sprintf("script deep() {\n  pure_container %q {\n  }\n}\n", deep)
	ast, err := Parse(src)
	if err != nil {
		t.Fatalf("parse failed: %v", err)
	}
	_, err = EvaluateScript(ast, "deep", map[string]string{})
	var ce *CompileError
	if !errors.As(err, &ce) || ce.Reason != ErrBudgetExceeded {
		t.Fatalf("expected ErrBudgetExceeded for deep path, got %v", err)
	}
}
