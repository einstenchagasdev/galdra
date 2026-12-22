package draft

import (
	"bufio"
	"bytes"
	"strings"
	"testing"

	"github.com/brontesiastudio/galdra/internal/gh"
)

func opts(in string, edit func(string) (string, error)) (Options, *bytes.Buffer) {
	var p bytes.Buffer
	return Options{In: strings.NewReader(in), PromptOut: &p, IsTTY: func() bool { return true }, Edit: edit}, &p
}

func reason(err error) string {
	if e, ok := err.(*gh.Error); ok {
		return e.Reason
	}
	return ""
}

func TestConfirm(t *testing.T) {
	o, p := opts("\n", nil)
	if s, err := Confirm(o, "feat: x\n\n# comment\n## Keep\n"); err != nil || s != "feat: x\n\n## Keep\n" || !strings.Contains(p.String(), "[Y/n/e]") {
		t.Fatalf("%q %v", s, err)
	}
	o, _ = opts("YES\n", nil)
	if _, err := Confirm(o, "a"); err != nil {
		t.Fatal(err)
	}
	for _, in := range []string{"n\n", "No\n", "", "bogus\n"} {
		o, _ = opts(in, nil)
		if _, err := Confirm(o, "a"); reason(err) != "err_aborted" {
			t.Fatal(in, err)
		}
	}
	o, _ = opts("what\ne\ny\n", func(s string) (string, error) { return "edited", nil })
	if s, err := Confirm(o, "a"); err != nil || s != "edited\n" {
		t.Fatal(s, err)
	}
	o, _ = opts("e\n", func(s string) (string, error) { return "# only comment", nil })
	if _, err := Confirm(o, "a"); reason(err) != "err_aborted" {
		t.Fatal("empty edit")
	}
	o, _ = opts("y\n", nil)
	if _, err := Confirm(o, "# nothing"); reason(err) != "err_aborted" {
		t.Fatal("empty")
	}
}

func TestGuardAndAutoYes(t *testing.T) {
	o, _ := opts("y\n", nil)
	o.IsTTY = func() bool { return false }
	if _, err := Confirm(o, "a"); reason(err) != "err_non_interactive" {
		t.Fatal(err)
	}
	o.AutoYes = true
	if s, err := Confirm(o, "a"); err != nil || s != "a\n" {
		t.Fatal(s, err)
	}
}

func TestProvider(t *testing.T) {
	var p Provider = FuncProvider(func(r Request) (string, error) { return r.Kind + r.Context["k"], nil })
	if s, _ := p.Suggest(Request{Kind: "x", Context: map[string]string{"k": "y"}}); s != "xy" {
		t.Fatal(s)
	}
}

func TestConfirmYN(t *testing.T) {
	mk := func(in string, tty, yes bool) Options {
		return Options{In: strings.NewReader(in), PromptOut: &bytes.Buffer{}, IsTTY: func() bool { return tty }, AutoYes: yes}
	}
	if err := ConfirmYN(mk("", false, true), "w"); err != nil {
		t.Fatal(err)
	}
	if err := ConfirmYN(mk("y\n", false, false), "w"); err == nil || err.(*gh.Error).Reason != "err_non_interactive" {
		t.Fatal(err)
	}
	if err := ConfirmYN(mk("YES\n", true, false), "w"); err != nil {
		t.Fatal(err)
	}
	for _, in := range []string{"\n", "n\n", "", "x\n"} {
		if err := ConfirmYN(mk(in, true, false), "w"); err == nil || err.(*gh.Error).Reason != "err_aborted" {
			t.Fatalf("%q: %v", in, err)
		}
	}
}

func TestInlineEditor(t *testing.T) {
	var pr bytes.Buffer
	o := Options{In: bufio.NewReader(strings.NewReader("a 0 top\nr 2 two\nd 3\nd 9\na 99 x\nr 0 x\nzz\nd 1-1\ny\n")), PromptOut: &pr, IsTTY: func() bool { return true }}
	got, err := Confirm(o, "l1\nl2\nl3\n")
	if err != nil || got != "two\nl3\n" {
		t.Fatalf("%q %v", got, err)
	}
	if strings.Count(pr.String(), "hint:") != 3 || !strings.Contains(pr.String(), "1 | l1") {
		t.Fatal(pr.String())
	}
}
