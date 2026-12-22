// Implements kernel-confined (os.OpenRoot) two-pass workspace scaffolding and pure read-only Diff.
package engine

import (
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"syscall"

	"github.com/brontesiastudio/galdra/internal/interpreter"
)

// ErrPhaseAlreadyExists is returned when all requested directories already exist on disk.
var ErrPhaseAlreadyExists = errors.New("all requested phase directories already exist")

// ErrSymlinkEscape is returned when a workspace root or any ancestor/target path is a symlink.
var ErrSymlinkEscape = errors.New("symlink escape detected inside workspace")

// DiffResult describes the read-only delta between a compiled ResolvedPlan and disk state.
type DiffResult struct {
	OK         bool     `json:"ok"`
	Command    string   `json:"command"`
	DryRun     bool     `json:"dry_run,omitempty"`
	Target     string   `json:"target"`
	ScriptName string   `json:"script_name"`
	Missing    []string `json:"missing"`
	Existing   []string `json:"existing"`
}

// InitResult is returned on stdout by `galdra init <tipo> <project>`.
type InitResult struct {
	OK         bool     `json:"ok"`
	Command    string   `json:"command"`
	Target     string   `json:"target"`
	ScriptName string   `json:"script_name"`
	Created    []string `json:"created"`
}

// Diff performs a pure read-only preflight over targetDir using os.OpenRoot (when targetDir exists),
// validating every ancestor and leaf via Lstat so symlinks and non-directory collisions fail closed
// before any disk mutation occurs.
func Diff(targetDir string, plan *interpreter.ResolvedPlan) (*DiffResult, error) {
	res := &DiffResult{
		OK:         true,
		Command:    "init",
		DryRun:     true,
		Target:     targetDir,
		ScriptName: plan.ScriptName,
		Missing:    []string{},
		Existing:   []string{},
	}

	targetInfo, err := os.Lstat(targetDir)
	if err != nil {
		if os.IsNotExist(err) {
			for _, n := range plan.Nodes {
				res.Missing = append(res.Missing, filepath.ToSlash(filepath.Clean(n.RelPath)))
			}
			slices.Sort(res.Missing)
			return res, nil
		}
		return nil, err
	}
	if targetInfo.Mode()&os.ModeSymlink != 0 {
		return nil, fmt.Errorf("%w: %s", ErrSymlinkEscape, targetDir)
	}
	if !targetInfo.IsDir() {
		return nil, &os.PathError{Op: "init", Path: targetDir, Err: syscall.ENOTDIR}
	}

	root, err := os.OpenRoot(targetDir)
	if err != nil {
		return nil, err
	}
	defer root.Close()

	for _, n := range plan.Nodes {
		rel := path.Clean(filepath.ToSlash(n.RelPath))
		if err := inspectAncestorsAndLeaf(root, targetDir, rel); err != nil {
			if os.IsNotExist(err) {
				res.Missing = append(res.Missing, rel)
				continue
			}
			return nil, err
		}
		res.Existing = append(res.Existing, rel)
	}

	slices.Sort(res.Missing)
	slices.Sort(res.Existing)
	return res, nil
}

// inspectAncestorsAndLeaf walks every prefix of rel via root.Lstat.
// Returns os.ErrNotExist if rel (or an uncreated parent) does not exist yet,
// ErrSymlinkEscape if any prefix is a symlink, and ENOTDIR if any existing prefix is not a directory.
func inspectAncestorsAndLeaf(root *os.Root, targetDir, rel string) error {
	segs := strings.Split(rel, "/")
	cur := ""
	for i, seg := range segs {
		if i == 0 {
			cur = seg
		} else {
			cur = cur + "/" + seg
		}
		info, err := root.Lstat(cur)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				return os.ErrNotExist
			}
			return err
		}
		if info.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("%w: %s", ErrSymlinkEscape, filepath.Join(targetDir, filepath.FromSlash(cur)))
		}
		if !info.IsDir() {
			return &os.PathError{Op: "init", Path: filepath.Join(targetDir, filepath.FromSlash(cur)), Err: syscall.ENOTDIR}
		}
	}
	return nil
}

// Init executes a two-pass atomic preflight (Diff) followed by kernel-confined directory
// creation via os.OpenRoot. If any node has a symlink escape or non-directory conflict,
// zero directories are created.
func Init(targetDir string, plan *interpreter.ResolvedPlan) (*InitResult, error) {
	diff, err := Diff(targetDir, plan)
	if err != nil {
		return nil, err
	}
	if len(diff.Missing) == 0 {
		return nil, ErrPhaseAlreadyExists
	}

	if err := os.MkdirAll(targetDir, 0o755); err != nil {
		return nil, err
	}
	root, err := os.OpenRoot(targetDir)
	if err != nil {
		return nil, err
	}
	defer root.Close()

	for _, rel := range diff.Missing {
		if err := root.MkdirAll(rel, 0o755); err != nil {
			return nil, err
		}
	}

	return &InitResult{
		OK:         true,
		Command:    "init",
		Target:     targetDir,
		ScriptName: plan.ScriptName,
		Created:    diff.Missing,
	}, nil
}
