// Implements the `galdra init` command for deterministic phase workspace scaffolding.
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
	pos, jsonOutput, err := parseCommonFlags(cmdName, args, initialJSON)
	if err != nil {
		return err
	}
	if len(pos) != 2 {
		return diag.Contract(cmdName, diag.ReasonMissingRequiredArg, "usage: galdra init <phase[,phase]|full> <enterprise>/<project> [--json]")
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
		return diag.Runtime(cmdName, diag.ReasonInternal, berr.Error())
	}
	res, ierr := engine.Init(target, plan)
	if ierr != nil {
		if errors.Is(ierr, engine.ErrPhaseAlreadyExists) {
			return diag.Contract(cmdName, "err_phase_already_exists", ierr.Error())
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
