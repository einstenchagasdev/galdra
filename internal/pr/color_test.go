package pr

import (
	"strings"
	"testing"
)

func TestResolveColorEnabledPrecedence(t *testing.T) {
	t.Parallel()
	envOf := func(m map[string]string) func(string) (string, bool) {
		return func(k string) (string, bool) {
			v, ok := m[k]
			return v, ok
		}
	}

	cases := []struct {
		name  string
		mode  string
		isTTY bool
		env   map[string]string
		want  bool
	}{
		{name: "always_overrides_no_color_and_dumb_non_tty", mode: "always", isTTY: false, env: map[string]string{"NO_COLOR": "1", "TERM": "dumb"}, want: true},
		{name: "never_overrides_force_color_and_tty", mode: "never", isTTY: true, env: map[string]string{"FORCE_COLOR": "1", "CLICOLOR_FORCE": "1"}, want: false},
		{name: "no_color_zero_disables_color", mode: "auto", isTTY: true, env: map[string]string{"NO_COLOR": "0", "FORCE_COLOR": "1"}, want: false},
		{name: "no_color_empty_does_not_disable_color", mode: "auto", isTTY: true, env: map[string]string{"NO_COLOR": ""}, want: true},
		{name: "force_color_enables_on_non_tty", mode: "auto", isTTY: false, env: map[string]string{"FORCE_COLOR": "1"}, want: true},
		{name: "clicolor_force_enables_on_non_tty", mode: "auto", isTTY: false, env: map[string]string{"CLICOLOR_FORCE": "1"}, want: true},
		{name: "force_color_zero_does_not_enable", mode: "auto", isTTY: false, env: map[string]string{"FORCE_COLOR": "0", "CLICOLOR_FORCE": "0"}, want: false},
		{name: "force_color_beats_term_dumb", mode: "auto", isTTY: false, env: map[string]string{"FORCE_COLOR": "1", "TERM": "dumb"}, want: true},
		{name: "term_dumb_disables_tty", mode: "auto", isTTY: true, env: map[string]string{"TERM": "dumb"}, want: false},
		{name: "auto_tty_enabled", mode: "auto", isTTY: true, env: nil, want: true},
		{name: "auto_non_tty_disabled", mode: "auto", isTTY: false, env: nil, want: false},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := ResolveColorEnabled(tc.mode, tc.isTTY, envOf(tc.env)); got != tc.want {
				t.Fatalf("ResolveColorEnabled(%q, %v, %v) = %v, want %v", tc.mode, tc.isTTY, tc.env, got, tc.want)
			}
		})
	}
}

func TestValidateColorModeAndClassifyArtifactKind(t *testing.T) {
	t.Parallel()
	if got, err := ValidateColorMode(""); err != nil || got != ColorAuto {
		t.Fatalf("ValidateColorMode(\"\") = (%q, %v), want (auto, nil)", got, err)
	}
	if _, err := ValidateColorMode("rainbow"); err == nil {
		t.Fatal("expected invalid color mode to fail closed")
	}

	cases := []struct {
		path string
		want ArtifactKind
	}{
		{"internal/pr/tree.go", ArtifactCode},
		{"internal/pr/tree_test.go", ArtifactTest},
		{"scripts/test-install.sh", ArtifactTest},
		{`scripts\test-hooks.sh`, ArtifactTest},
		{"scripts/check-invariants.sh", ArtifactSensitive},
		{".github/workflows/ci.yml", ArtifactSensitive},
		{".githooks/pre-commit", ArtifactSensitive},
		{"SECURITY.md", ArtifactSensitive},
		{"./SECURITY.md", ArtifactSensitive},
		{"formal/Galdra/Invariants.lean", ArtifactProof},
		{"docs/adr-graph/ADR-001.md", ArtifactDoc},
		{"skills/pr-review/SKILL.md", ArtifactDoc},
		{"stg-prx-graphs/v1/1.2/1.2.0.17-stg.md", ArtifactDoc},
		{"docs/security_notes.md", ArtifactDoc},
		{"Makefile", ArtifactOther},
	}
	for _, tc := range cases {
		if got := ClassifyArtifactKind(tc.path); got != tc.want {
			t.Errorf("ClassifyArtifactKind(%q) = %q, want %q", tc.path, got, tc.want)
		}
	}

	colored := colorize(true, artifactColor(ArtifactCode), "tree.go")
	if !strings.Contains(colored, "\x1b[36m") || stripANSI(colored) != "tree.go" {
		t.Fatalf("unexpected colorize/stripANSI result: %q", colored)
	}
	if plain := colorize(false, artifactColor(ArtifactCode), "tree.go"); strings.Contains(plain, "\x1b[") {
		t.Fatalf("disabled colorize leaked ANSI: %q", plain)
	}
}

func TestHighlightGoDiffLineRoundTripAndTokens(t *testing.T) {
	t.Parallel()
	lines := []string{
		`+ func Run(n int) string { // comment`,
		`- 	for i := range items { return "ok" }`,
		`  	const max = 42`,
		`+ 	if x != 'a' { defer cleanup() }`,
	}
	for _, raw := range lines {
		if plain := HighlightGoDiffLine(raw, false); plain != raw {
			t.Fatalf("colorEnabled=false mutated line: got %q want %q", plain, raw)
		}
		hi := HighlightGoDiffLine(raw, true)
		if stripANSI(hi) != raw {
			t.Fatalf("round-trip mismatch:\n got: %q\nwant: %q", stripANSI(hi), raw)
		}
		if !strings.Contains(hi, "\x1b[") {
			t.Fatalf("expected ANSI sequences in highlighted Go line: %q", hi)
		}
	}
	hiLoop := HighlightGoDiffLine(`+ for i := 0; i < 10; i++ { return "hi" } // end`, true)
	for _, code := range []string{ansiGreen, ansiMagenta, ansiBrightCyn, ansiAmber, ansiDim} {
		if !strings.Contains(hiLoop, code) {
			t.Fatalf("expected ANSI token color %q in %q", code, hiLoop)
		}
	}
}
