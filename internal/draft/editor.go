package draft

import (
	"os"
	"os/exec"
	"strings"

	"github.com/brontesiastudio/galdra/internal/gh"
)

func resolveEditor() ([]string, error) {
	for _, k := range []string{"VISUAL", "EDITOR"} {
		if f := strings.Fields(os.Getenv(k)); len(f) > 0 {
			return f, nil
		}
	}
	for _, e := range []string{"nano", "vi"} {
		if p, err := exec.LookPath(e); err == nil {
			return []string{p}, nil
		}
	}
	return nil, &gh.Error{Reason: "err_io", Message: "no editor found (set $VISUAL or $EDITOR)"}
}

// EditExternal opens initial in the resolved editor and returns the edited text.
func EditExternal(initial string) (string, error) {
	ed, err := resolveEditor()
	if err != nil {
		return "", err
	}
	tmp, err := os.CreateTemp("", "galdra-draft-*.txt")
	if err != nil {
		return "", &gh.Error{Reason: "err_io", Message: err.Error()}
	}
	defer os.Remove(tmp.Name())
	_, werr := tmp.WriteString(initial)
	tmp.Close()
	if werr != nil {
		return "", &gh.Error{Reason: "err_io", Message: werr.Error()}
	}
	cmd := exec.Command(ed[0], append(ed[1:], tmp.Name())...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		return "", &gh.Error{Reason: "err_io", Message: "editor: " + err.Error()}
	}
	b, err := os.ReadFile(tmp.Name())
	if err != nil {
		return "", &gh.Error{Reason: "err_io", Message: err.Error()}
	}
	return string(b), nil
}
