package draft

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/brontesiastudio/galdra/internal/gh"
)

// Options configures Confirm; zero-value fields get safe defaults.
type Options struct {
	In        io.Reader
	PromptOut io.Writer
	IsTTY     func() bool
	Edit      func(initial string) (string, error)
	AutoYes   bool
}

// DefaultOptions wires stdin/stderr, a TTY check, and the real editor launcher.
func DefaultOptions() Options {
	return Options{In: os.Stdin, PromptOut: os.Stderr, IsTTY: stdinIsTTY, Edit: EditExternal}
}

// stdinIsTTY reports whether stdin is an interactive character device (/dev/null is not).
func stdinIsTTY() bool {
	fi, err := os.Stdin.Stat()
	if err != nil || fi.Mode()&os.ModeCharDevice == 0 {
		return false
	}
	if nul, err := os.Stat(os.DevNull); err == nil && os.SameFile(fi, nul) {
		return false
	}
	return true
}

func aborted(m string) error { return &gh.Error{Reason: "err_aborted", Message: m} }

// Clean strips comment lines ('#' not followed by '#', so Markdown "##" headings survive) and trims.
func Clean(s string) string {
	var out []string
	for _, ln := range strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n") {
		if strings.HasPrefix(ln, "#") && !strings.HasPrefix(ln, "##") {
			continue
		}
		out = append(out, ln)
	}
	return strings.TrimSpace(strings.Join(out, "\n"))
}

// Confirm shows initial, asks [Y/n/e] on PromptOut, and returns the approved cleaned text.
func Confirm(o Options, initial string) (string, error) {
	d := DefaultOptions()
	if o.In == nil {
		o.In = d.In
	}
	if o.PromptOut == nil {
		o.PromptOut = d.PromptOut
	}
	if o.IsTTY == nil {
		o.IsTTY = d.IsTTY
	}
	if o.Edit == nil {
		o.Edit = d.Edit
	}
	cur := initial
	approve := func() (string, error) {
		t := Clean(cur)
		if t == "" {
			return "", aborted("empty draft text; aborted")
		}
		return t + "\n", nil
	}
	if o.AutoYes {
		return approve()
	}
	if !o.IsTTY() {
		return "", &gh.Error{Reason: "err_non_interactive", Message: "interactive [Y/n/e] confirmation requires a TTY (or pass --yes)"}
	}
	r := reader(o.In)
	show := true
	for {
		if show {
			fmt.Fprintf(o.PromptOut, "\n----- draft -----\n%s-----------------\n", numbered(cur))
		}
		show = true
		fmt.Fprint(o.PromptOut, "Approve? [Y/n/e] (a/r/d/p) ")
		line, err := r.ReadString('\n')
		if err != nil && strings.TrimSpace(line) == "" {
			return "", aborted("input closed; aborted")
		}
		raw := strings.TrimSpace(line)
		f := strings.Fields(raw)
		cmd := strings.ToLower(raw)
		if len(f) > 0 {
			cmd = strings.ToLower(f[0])
		}
		switch cmd {
		case "", "y", "yes":
			return approve()
		case "n", "no":
			return "", aborted("aborted by operator")
		case "e", "edit":
			ed, eerr := o.Edit(cur)
			if eerr != nil {
				return "", eerr
			}
			cur = ed
			if Clean(cur) == "" {
				return "", aborted("empty draft text; aborted")
			}
		case "p":
		case "a", "r", "d":
			next, ok := editLines(cur, cmd, raw)
			if !ok {
				fmt.Fprintln(o.PromptOut, "hint: a <N> <text> | r <N> <text> | d <N>[-<M>] (line numbers must be in range)")
				show = false
				continue
			}
			cur = next
		}
	}
}

func numbered(s string) string {
	var b strings.Builder
	for i, ln := range strings.Split(strings.TrimRight(s, "\n"), "\n") {
		fmt.Fprintf(&b, "%d | %s\n", i+1, ln)
	}
	return b.String()
}

// editLines applies one inline edit command; ok is false on malformed input or bad bounds.
func editLines(cur, cmd, raw string) (string, bool) {
	lines := strings.Split(strings.TrimRight(cur, "\n"), "\n")
	rest := strings.TrimSpace(raw[1:])
	arg, text, _ := strings.Cut(rest, " ")
	text = strings.TrimLeft(text, " ")
	switch cmd {
	case "a", "r":
		n, err := strconv.Atoi(arg)
		if err != nil {
			return "", false
		}
		if cmd == "a" {
			if n < 0 || n > len(lines) {
				return "", false
			}
			lines = append(lines[:n], append([]string{text}, lines[n:]...)...)
		} else {
			if n < 1 || n > len(lines) {
				return "", false
			}
			lines[n-1] = text
		}
	case "d":
		lo, hi := arg, arg
		if a, b, ok := strings.Cut(arg, "-"); ok {
			lo, hi = a, b
		}
		n, e1 := strconv.Atoi(lo)
		m, e2 := strconv.Atoi(hi)
		if e1 != nil || e2 != nil || n < 1 || n > m || m > len(lines) || text != "" {
			return "", false
		}
		lines = append(lines[:n-1], lines[m:]...)
	}
	return strings.Join(lines, "\n") + "\n", true
}

// ConfirmYN warns on PromptOut and asks "Proceed anyway? [y/N]"; default is No (fail closed).
func ConfirmYN(o Options, warning string) error {
	d := DefaultOptions()
	if o.In == nil {
		o.In = d.In
	}
	if o.PromptOut == nil {
		o.PromptOut = d.PromptOut
	}
	if o.IsTTY == nil {
		o.IsTTY = d.IsTTY
	}
	if o.AutoYes {
		fmt.Fprintln(o.PromptOut, warning)
		return nil
	}
	if !o.IsTTY() {
		fmt.Fprintln(o.PromptOut, warning)
		return &gh.Error{Reason: "err_non_interactive", Message: warning + " (requires TTY or --yes)"}
	}
	fmt.Fprintf(o.PromptOut, "%s\nProceed anyway? [y/N]: ", warning)
	line, _ := reader(o.In).ReadString('\n')
	switch strings.ToLower(strings.TrimSpace(line)) {
	case "y", "yes":
		return nil
	}
	return aborted("aborted by operator")
}

// reader reuses an existing *bufio.Reader so consecutive prompts share buffered input.
func reader(in io.Reader) *bufio.Reader {
	if br, ok := in.(*bufio.Reader); ok {
		return br
	}
	return bufio.NewReader(in)
}
