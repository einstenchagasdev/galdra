package engine

import (
	"errors"
	"os"
	"path/filepath"
	"syscall"

	"github.com/brontesiastudio/galdra/internal/interpreter"
)

// ErrPhaseAlreadyExists is returned when all requested directories already exist on disk.
var ErrPhaseAlreadyExists = errors.New("all requested phase directories already exist")

// InitResult is returned on stdout by `galdra init <tipo> <project>`.
type InitResult struct {
	OK         bool     `json:"ok"`
	Command    string   `json:"command"`
	Target     string   `json:"target"`
	ScriptName string   `json:"script_name"`
	Created    []string `json:"created"`
}

// Init computes delta = desired_directories - existing_directories and materializes only missing directories.
// If delta is empty, it fails closed with ErrPhaseAlreadyExists.
func Init(targetDir string, plan *interpreter.ResolvedPlan) (*InitResult, error) {
	var missing []string
	for _, n := range plan.Nodes {
		full := filepath.Join(targetDir, n.RelPath)
		info, err := os.Stat(full)
		if err == nil {
			if !info.IsDir() {
				return nil, &os.PathError{Op: "init", Path: full, Err: syscall.ENOTDIR}
			}
			continue
		}
		if os.IsNotExist(err) {
			missing = append(missing, n.RelPath)
			continue
		}
		return nil, err
	}

	if len(missing) == 0 {
		return nil, ErrPhaseAlreadyExists
	}

	if err := os.MkdirAll(targetDir, 0o755); err != nil {
		return nil, err
	}
	for _, rel := range missing {
		if err := os.MkdirAll(filepath.Join(targetDir, rel), 0o755); err != nil {
			return nil, err
		}
	}

	return &InitResult{
		OK:         true,
		Command:    "init",
		Target:     targetDir,
		ScriptName: plan.ScriptName,
		Created:    missing,
	}, nil
}
