package interpreter

import "testing"

func TestNormalizeTargetPath(t *testing.T) {
	ok := map[string]string{`/palantir\go-githubapp/`: "palantir/go-githubapp", `a\b\`: "a/b", "x": "x"}
	for in, want := range ok {
		if got, err := NormalizeTargetPath(in); err != nil || got != want {
			t.Fatalf("%q: %q %v", in, got, err)
		}
	}
	for _, in := range []string{"", ".", "/", `\\`, "../etc", "a/../b", "a//b", "a/./b"} {
		if _, err := NormalizeTargetPath(in); err == nil {
			t.Fatalf("%q should fail", in)
		}
	}
}
