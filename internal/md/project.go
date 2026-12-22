package md

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/brontesiastudio/galdra/internal/gh"
	"github.com/brontesiastudio/galdra/internal/interpreter"
)

// ResolveProject normalizes <enterprise>/<project> and anchors it at $HOME.
func ResolveProject(spec string) (norm, dir string, err error) {
	norm, nerr := interpreter.NormalizeTargetPath(spec)
	if nerr != nil || len(strings.Split(norm, "/")) != 2 {
		return "", "", &gh.Error{Reason: "err_syntax_invalid", Message: "expected <enterprise>/<project>"}
	}
	home, herr := os.UserHomeDir()
	if herr != nil {
		return "", "", &gh.Error{Reason: "err_io", Message: herr.Error()}
	}
	return norm, filepath.Join(home, filepath.FromSlash(norm)), nil
}

// RequirePhaseInit fails closed unless <projectDir>/<phase>/inf is a directory.
func RequirePhaseInit(projectDir, phase string) error {
	fi, err := os.Stat(filepath.Join(projectDir, phase, "inf"))
	if err != nil || !fi.IsDir() {
		return &gh.Error{Reason: "err_not_initialized", Message: "$HOME/<enterprise>/<project>/" + phase + "/inf not found; run 'galdra init " + map[string]string{"recognition": "rec", "hierarchy": "hrc", "engagement": "eng"}[phase] + " <enterprise>/<project>' first"}
	}
	return nil
}
