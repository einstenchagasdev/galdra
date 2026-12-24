// Implements the `galdra init` command with kernel-confined scaffolding and pure read-only `--dry-run`.
package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/brontesiastudio/galdra/builtin"
	"github.com/brontesiastudio/galdra/internal/diag"
	"github.com/brontesiastudio/galdra/internal/engine"
	"github.com/brontesiastudio/galdra/internal/interpreter"
)

func runInit(args []string, initialJSON bool, stdout io.Writer) error {
	const cmdName = "init"
	jsonOutput := initialJSON
	dryRun := false
	var pos []string
	for _, arg := range args {
		switch arg {
		case "--json":
			jsonOutput = true
		case "--dry-run":
			dryRun = true
		default:
			if strings.HasPrefix(arg, "-") {
				return diag.Contract(cmdName, diag.ReasonInvalidFlag, fmt.Sprintf("unknown flag: %s", arg))
			}
			pos = append(pos, arg)
		}
	}
	if len(pos) != 2 {
		return diag.Contract(cmdName, diag.ReasonMissingRequiredArg, "usage: galdra init <phase[,phase]|full> <enterprise>/<project> [--dry-run] [--json]")
	}
	tipo, project := pos[0], pos[1]
	if strings.TrimSpace(project) == "" {
		return diag.Contract(cmdName, diag.ReasonInvalidFlag, "project path must not be empty")
	}
	norm, nerr := interpreter.NormalizeTargetPath(project)
	if nerr != nil {
		return diag.Contract(cmdName, diag.ReasonInvalidFlag, nerr.Error())
	}
	home, herr := os.UserHomeDir()
	if herr != nil {
		return diag.Runtime(cmdName, diag.ReasonIO, herr.Error())
	}
	target := filepath.Join(home, filepath.FromSlash(norm))
	phases, perr := parseInitPhaseSpec(tipo)
	if perr != nil {
		return diag.Contract(cmdName, diag.ReasonInvalidFlag, perr.Error())
	}
	plan, berr := buildInitPhasePlan(phases, tipo)
	if berr != nil {
		var ce *interpreter.CompileError
		if errors.As(berr, &ce) {
			return diag.Contract(cmdName, string(ce.Reason), ce.Message)
		}
		return diag.Runtime(cmdName, diag.ReasonInternal, berr.Error())
	}

	if dryRun {
		diff, derr := engine.Diff(target, plan)
		if derr != nil {
			if errors.Is(derr, engine.ErrSymlinkEscape) {
				return diag.Contract(cmdName, diag.ReasonPathEscape, derr.Error())
			}
			return diag.Runtime(cmdName, diag.ReasonIO, derr.Error())
		}
		if jsonOutput {
			return writeJSONLine(cmdName, stdout, diff)
		}
		var b strings.Builder
		fmt.Fprintf(&b, "Galdra Init Dry-Run (%s -> %s)\n", tipo, target)
		fmt.Fprintf(&b, "  missing: %d, existing: %d\n", len(diff.Missing), len(diff.Existing))
		return writeBytes(cmdName, stdout, []byte(b.String()))
	}

	res, ierr := engine.Init(target, plan)
	if ierr != nil {
		if errors.Is(ierr, engine.ErrPhaseAlreadyExists) {
			return diag.Contract(cmdName, diag.ReasonPhaseAlreadyExists, ierr.Error())
		}
		if errors.Is(ierr, engine.ErrSymlinkEscape) {
			return diag.Contract(cmdName, diag.ReasonPathEscape, ierr.Error())
		}
		return diag.Runtime(cmdName, diag.ReasonIO, ierr.Error())
	}
	if jsonOutput {
		return writeJSONLine(cmdName, stdout, res)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Galdra Init (%s -> %s)\n", tipo, target)
	fmt.Fprintf(&b, "  created: %d path(s)\n", len(res.Created))
	return writeBytes(cmdName, stdout, []byte(b.String()))
}

func parseInitPhaseSpec(spec string) ([]string, error) {
	if spec == "full" {
		return []string{"recognition", "hierarchy", "engagement"}, nil
	}
	parts := strings.Split(spec, ",")
	seen := make(map[string]bool)
	var out []string
	for _, p := range parts {
		var canonical string
		switch p {
		case "rec":
			canonical = "recognition"
		case "hrc":
			canonical = "hierarchy"
		case "eng":
			canonical = "engagement"
		default:
			return nil, fmt.Errorf("unknown phase %q (expected full, rec, hrc, or eng)", p)
		}
		if seen[canonical] {
			return nil, fmt.Errorf("duplicate phase %q in %q", p, spec)
		}
		seen[canonical] = true
		out = append(out, canonical)
	}
	return out, nil
}

func buildInitPhasePlan(phases []string, specLabel string) (*interpreter.ResolvedPlan, error) {
	combined := &interpreter.ResolvedPlan{
		ScriptName: specLabel,
		Params:     map[string]string{},
	}
	for _, phase := range phases {
		specBytes, err := builtin.Scripts.ReadFile(phase + ".galdra")
		if err != nil {
			return nil, err
		}
		ast, err := interpreter.Parse(string(specBytes))
		if err == nil {
			err = interpreter.Typecheck(ast)
		}
		if err != nil {
			return nil, err
		}
		plan, err := interpreter.EvaluateScript(ast, phase, map[string]string{})
		if err != nil {
			return nil, err
		}
		combined.Nodes = append(combined.Nodes, plan.Nodes...)
	}
	return combined, nil
}
