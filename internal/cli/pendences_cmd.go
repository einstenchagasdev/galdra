// Implements `galdra pendences list|done <ID>` to inspect and deterministically remove completed technical debt items from PENDENCES.md.
package cli

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/brontesiastudio/galdra/internal/diag"
)

const reasonNotFound = "err_not_found"

type pendenceItem struct {
	ID          string `json:"id"`
	Description string `json:"description"`
}

type pendencesListPayload struct {
	OK    bool           `json:"ok"`
	File  string         `json:"file"`
	Count int            `json:"count"`
	Items []pendenceItem `json:"items"`
}

type pendencesDonePayload struct {
	OK        bool   `json:"ok"`
	File      string `json:"file"`
	RemovedID string `json:"removed_id"`
	Remaining int    `json:"remaining"`
}

func runPendences(args []string, initialJSON bool, stdout io.Writer) error {
	const cmdName = "pendences"
	filePath := "PENDENCES.md"
	jsonOutput := initialJSON
	var pos []string

	for i := 0; i < len(args); i++ {
		a := args[i]
		switch a {
		case "--json":
			jsonOutput = true
		case "--file":
			if i+1 >= len(args) {
				return diag.Contract(cmdName, diag.ReasonMissingRequiredArg, "--file requires a path")
			}
			i++
			filePath = args[i]
		default:
			if strings.HasPrefix(a, "-") {
				return diag.Contract(cmdName, diag.ReasonInvalidFlag, fmt.Sprintf("unknown flag: %s", a))
			}
			pos = append(pos, a)
		}
	}

	if len(pos) == 0 {
		return diag.Contract(cmdName, diag.ReasonMissingRequiredArg, "usage: galdra pendences <list|done> [ID] [--file PENDENCES.md] [--json]")
	}

	sub := pos[0]
	subArgs := pos[1:]

	switch sub {
	case "list":
		if len(subArgs) > 0 {
			return diag.Contract("pendences list", diag.ReasonUnexpectedArg, fmt.Sprintf("unexpected argument: %s", subArgs[0]))
		}
		raw, err := os.ReadFile(filePath)
		if err != nil {
			return diag.Runtime("pendences list", diag.ReasonIO, err.Error())
		}
		items := parsePendences(string(raw))
		if jsonOutput {
			return writeJSONLine("pendences list", stdout, pendencesListPayload{
				OK:    true,
				File:  filePath,
				Count: len(items),
				Items: items,
			})
		}
		var b strings.Builder
		fmt.Fprintf(&b, "Galdra Pendences (%s — %d open)\n", filePath, len(items))
		for _, it := range items {
			fmt.Fprintf(&b, "  - %s: %s\n", it.ID, it.Description)
		}
		return writeBytes("pendences list", stdout, []byte(b.String()))

	case "done":
		if len(subArgs) != 1 {
			return diag.Contract("pendences done", diag.ReasonMissingRequiredArg, "usage: galdra pendences done <ID> [--file PENDENCES.md] [--json]")
		}
		targetID := strings.TrimSpace(subArgs[0])
		raw, err := os.ReadFile(filePath)
		if err != nil {
			return diag.Runtime("pendences done", diag.ReasonIO, err.Error())
		}
		lines := strings.Split(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\n")
		var kept []string
		removed := false
		for _, line := range lines {
			if id, _, ok := parsePendenceLine(line); ok && strings.EqualFold(id, targetID) {
				removed = true
				continue
			}
			kept = append(kept, line)
		}
		if !removed {
			return diag.Contract("pendences done", reasonNotFound, fmt.Sprintf("pendence ID %q not found in %s", targetID, filePath))
		}
		updated := strings.Join(kept, "\n")
		if err := atomicWriteFile(filePath, []byte(updated)); err != nil {
			return diag.Runtime("pendences done", diag.ReasonIO, err.Error())
		}
		remaining := len(parsePendences(updated))
		if jsonOutput {
			return writeJSONLine("pendences done", stdout, pendencesDonePayload{
				OK:        true,
				File:      filePath,
				RemovedID: targetID,
				Remaining: remaining,
			})
		}
		return writeBytes("pendences done", stdout, []byte(fmt.Sprintf("Removed %s from %s (%d remaining)\n", targetID, filePath, remaining)))

	default:
		return diag.Contract(cmdName, diag.ReasonUnknownCommand, fmt.Sprintf("unknown pendences subcommand: %s (expected list or done)", sub))
	}
}

func parsePendences(content string) []pendenceItem {
	var items []pendenceItem
	for _, line := range strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n") {
		if id, desc, ok := parsePendenceLine(line); ok {
			items = append(items, pendenceItem{ID: id, Description: desc})
		}
	}
	return items
}

func parsePendenceLine(line string) (id, desc string, ok bool) {
	trimmed := strings.TrimSpace(line)
	if !strings.HasPrefix(trimmed, "- **") {
		return "", "", false
	}
	rest := strings.TrimPrefix(trimmed, "- **")
	idx := strings.Index(rest, "**")
	if idx <= 0 {
		return "", "", false
	}
	id = strings.TrimSpace(rest[:idx])
	after := strings.TrimSpace(rest[idx+2:])
	after = strings.TrimSpace(strings.TrimPrefix(after, "|"))
	return id, after, id != ""
}

func atomicWriteFile(path string, data []byte) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".pendences-*.tmp")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmpName, path)
}
