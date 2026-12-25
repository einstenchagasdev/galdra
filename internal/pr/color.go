// Terminal color policy (clig.dev + no-color.org) and micro-inspired artifact palette.
package pr

import (
	"fmt"
	"go/scanner"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/brontesiastudio/galdra/internal/diag"
)

// ColorMode controls ANSI color emission for terminal rendering.
type ColorMode string

const (
	ColorAuto   ColorMode = "auto"
	ColorAlways ColorMode = "always"
	ColorNever  ColorMode = "never"
)

// ArtifactKind classifies changed repository files for semantic terminal highlighting.
type ArtifactKind string

const (
	ArtifactDoc       ArtifactKind = "doc"
	ArtifactCode      ArtifactKind = "code"
	ArtifactTest      ArtifactKind = "test"
	ArtifactProof     ArtifactKind = "proof"
	ArtifactSensitive ArtifactKind = "sensitive"
	ArtifactOther     ArtifactKind = "other"
)

const (
	ansiReset     = "\x1b[0m"
	ansiDim       = "\x1b[2m"
	ansiRed       = "\x1b[31m"
	ansiGreen     = "\x1b[32m"
	ansiYellow    = "\x1b[33m"
	ansiMagenta   = "\x1b[35m"
	ansiCyan      = "\x1b[36m"
	ansiBrightCyn = "\x1b[96m"
	ansiAmber     = "\x1b[38;5;180m"
	ansiOrange    = "\x1b[38;5;208m"
)

var ansiEscapeRe = regexp.MustCompile(`\x1b\[[0-9;]*m`)

// ValidateColorMode validates --color flag values (auto, always, never).
func ValidateColorMode(mode string) (ColorMode, error) {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "", string(ColorAuto):
		return ColorAuto, nil
	case string(ColorAlways):
		return ColorAlways, nil
	case string(ColorNever):
		return ColorNever, nil
	default:
		return "", diag.Contract("pr", diag.ReasonInvalidFlag, fmt.Sprintf("unsupported color mode %q (expected auto, always, or never)", mode)).
			WithHint("Pass --color=auto, --color=always, or --color=never.")
	}
}

// ResolveColorEnabled determines whether ANSI color is enabled obeying strict
// clig.dev and no-color.org precedence:
//  1. explicit --color=always -> true, --color=never -> false
//  2. NO_COLOR present and non-empty (even "0") -> false
//  3. FORCE_COLOR or CLICOLOR_FORCE non-empty and != "0" -> true
//  4. TERM == "dumb" -> false
//  5. isTTY
func ResolveColorEnabled(mode string, isTTY bool, lookupEnv func(string) (string, bool)) bool {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case string(ColorAlways):
		return true
	case string(ColorNever):
		return false
	}
	if lookupEnv == nil {
		lookupEnv = os.LookupEnv
	}
	if v, ok := lookupEnv("NO_COLOR"); ok && v != "" {
		return false
	}
	for _, key := range []string{"FORCE_COLOR", "CLICOLOR_FORCE"} {
		if v, ok := lookupEnv(key); ok && v != "" && v != "0" {
			return true
		}
	}
	if v, ok := lookupEnv("TERM"); ok && strings.EqualFold(strings.TrimSpace(v), "dumb") {
		return false
	}
	return isTTY
}

// ClassifyArtifactKind maps a repository-relative path to its semantic artifact kind.
func ClassifyArtifactKind(path string) ArtifactKind {
	p := strings.TrimPrefix(filepath.ToSlash(strings.ReplaceAll(path, "\\", "/")), "./")
	low := strings.ToLower(p)
	if strings.HasSuffix(low, "_test.go") || (strings.HasPrefix(low, "scripts/test-") && strings.HasSuffix(low, ".sh")) {
		return ArtifactTest
	}
	if strings.HasPrefix(p, ".github/") || strings.HasPrefix(p, ".githooks/") || strings.HasPrefix(p, "scripts/") || p == "SECURITY.md" || strings.HasSuffix(p, "/SECURITY.md") {
		return ArtifactSensitive
	}
	if strings.HasSuffix(low, ".lean") {
		return ArtifactProof
	}
	if strings.HasSuffix(low, ".go") {
		return ArtifactCode
	}
	if strings.HasSuffix(low, ".md") || strings.HasPrefix(p, "docs/") || strings.HasPrefix(p, "skills/") || strings.HasPrefix(p, "stg-prx-graphs/") {
		return ArtifactDoc
	}
	return ArtifactOther
}

func artifactColor(kind ArtifactKind) string {
	switch kind {
	case ArtifactDoc:
		return ansiAmber
	case ArtifactCode:
		return ansiCyan
	case ArtifactTest:
		return ansiMagenta
	case ArtifactProof:
		return ansiBrightCyn
	case ArtifactSensitive:
		return ansiOrange
	default:
		return ""
	}
}

func statusColor(status string) string {
	switch status {
	case "+", "A":
		return ansiGreen
	case "-", "D":
		return ansiRed
	case "~", "M", "R", "C", "T":
		return ansiYellow
	default:
		return ""
	}
}

func colorize(enabled bool, code, s string) string {
	if !enabled || code == "" || s == "" {
		return s
	}
	return code + s + ansiReset
}

func stripANSI(s string) string {
	return ansiEscapeRe.ReplaceAllString(s, "")
}

// HighlightGoDiffLine applies micro-style Go syntax highlighting to a literal diff line
// while strictly preserving every byte so stripANSI(HighlightGoDiffLine(s, true)) == s.
func HighlightGoDiffLine(line string, colorEnabled bool) string {
	if !colorEnabled || line == "" {
		return line
	}
	var b strings.Builder
	body := line
	if c := line[0]; c == '+' || c == '-' || c == ' ' {
		b.WriteString(colorize(true, statusColor(line[:1]), line[:1]))
		body = line[1:]
	}
	fset := token.NewFileSet()
	file := fset.AddFile("", fset.Base(), len(body))
	var sc scanner.Scanner
	sc.Init(file, []byte(body), nil, scanner.ScanComments)
	cursor := 0
	for pos, tok, lit := sc.Scan(); tok != token.EOF; pos, tok, lit = sc.Scan() {
		off, tlen := file.Offset(pos), len(lit)
		if tlen == 0 {
			tlen = len(tok.String())
		}
		if (tok == token.SEMICOLON && lit == "\n") || off < cursor || off+tlen > len(body) {
			continue
		}
		col := ""
		switch tok {
		case token.COMMENT:
			col = ansiDim
		case token.STRING, token.CHAR:
			col = ansiAmber
		case token.INT, token.FLOAT, token.IMAG:
			col = ansiBrightCyn
		case token.FOR, token.RANGE, token.IF, token.ELSE, token.SWITCH, token.CASE, token.DEFAULT, token.SELECT, token.GO, token.DEFER, token.RETURN, token.BREAK, token.CONTINUE, token.FALLTHROUGH, token.GOTO:
			col = ansiMagenta
		case token.FUNC, token.TYPE, token.STRUCT, token.INTERFACE, token.MAP, token.CHAN, token.CONST, token.VAR, token.PACKAGE, token.IMPORT:
			col = ansiCyan
		}
		b.WriteString(body[cursor:off] + colorize(true, col, body[off:off+tlen]))
		cursor = off + tlen
	}
	return b.String() + body[cursor:]
}
