// Implements the `galdra init` command with kernel-confined scaffolding and pure read-only `--dry-run`.
package cli

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/brontesiastudio/galdra/builtin"
	"github.com/brontesiastudio/galdra/internal/diag"
	"github.com/brontesiastudio/galdra/internal/engine"
	"github.com/brontesiastudio/galdra/internal/hook"
	"github.com/brontesiastudio/galdra/internal/interpreter"
)

func runInit(args []string, initialJSON bool, stdout io.Writer) error {
	const cmdName = "init"
	jsonOutput, dryRun, sovereignKeys := initialJSON, false, false
	keyDir := ""
	var pos []string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		var err error
		switch {
		case arg == "--json":
			jsonOutput = true
		case arg == "--dry-run":
			dryRun = true
		case arg == "--sovereign-keys":
			sovereignKeys = true
		case arg == "--dir":
			keyDir, err = nextFlagVal(args, &i, cmdName, "--dir")
		case strings.HasPrefix(arg, "--dir="):
			keyDir = strings.TrimPrefix(arg, "--dir=")
		case strings.HasPrefix(arg, "-"):
			return diag.Contract(cmdName, diag.ReasonInvalidFlag, fmt.Sprintf("unknown flag: %s", arg))
		default:
			pos = append(pos, arg)
		}
		if err != nil {
			return err
		}
	}
	if sovereignKeys {
		if len(pos) > 0 {
			return diag.Contract(cmdName, diag.ReasonUnexpectedArg, "unexpected positional arguments with --sovereign-keys").WithHint("Run 'galdra init --sovereign-keys [--dir <repo>] [--json]'.")
		}
		return runInitSovereignKeys(keyDir, dryRun, jsonOutput, os.Stdin, os.Stderr, stdout)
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

func runInitSovereignKeys(dir string, dryRun, jsonOutput bool, in io.Reader, promptOut, stdout io.Writer) error {
	const cmdName = "init"
	if strings.TrimSpace(dir) == "" {
		var err error
		dir, err = os.Getwd()
		if err != nil {
			return diag.Runtime(cmdName, diag.ReasonIO, err.Error())
		}
	}
	target := filepath.Join(dir, filepath.FromSlash(hook.SovereignKeysRelPath))
	if dryRun {
		rep := map[string]any{"ok": true, "command": "init", "dry_run": true, "sovereign_keys_path": target, "mode": "0600", "boundaries": []string{"git_release", "outbound_action"}}
		if jsonOutput {
			return writeJSONLine(cmdName, stdout, rep)
		}
		return writeBytes(cmdName, stdout, []byte(fmt.Sprintf("Galdra Init Sovereign Keys Dry-Run -> %s (mode 0600)\n", target)))
	}
	if strings.EqualFold(os.Getenv("CI"), "true") || os.Getenv("CI") == "1" {
		return diag.Contract(cmdName, diag.ReasonSovereignKeyRequired, "interactive sovereign key provisioning is disabled in CI; provision locally on operator workstation").WithHint("Run 'galdra init --sovereign-keys' interactively outside CI.")
	}
	reader := bufio.NewReader(in)
	readKey := func(label string) (string, error) {
		if promptOut != nil {
			_, _ = fmt.Fprintf(promptOut, "Enter %s (leave blank to auto-generate high-entropy key): ", label)
		}
		line, rErr := reader.ReadString('\n')
		if rErr != nil && len(strings.TrimSpace(line)) == 0 && rErr != io.EOF {
			return "", rErr
		}
		val := strings.TrimSpace(line)
		if val == "" {
			return hook.GenerateHighEntropyKey()
		}
		return val, nil
	}
	gitKey, err := readKey("Boundary 1 git_release_key (push/PR/release/main)")
	if err != nil {
		return diag.Runtime(cmdName, diag.ReasonIO, err.Error())
	}
	outKey, err := readKey("Boundary 2 outbound_action_key (MCP write/destructive/external)")
	if err != nil {
		return diag.Runtime(cmdName, diag.ReasonIO, err.Error())
	}
	savedPath, err := hook.SaveSovereignKeys(dir, hook.SovereignKeys{GitReleaseKey: gitKey, OutboundActionKey: outKey})
	if err != nil {
		return diag.Contract(cmdName, diag.ReasonSovereignKeyRequired, err.Error()).WithHint("Provide two distinct local keys of at least 6 characters (zero public defaults).")
	}
	gitIgnored := ensureSovereignGitIgnore(dir)
	if jsonOutput {
		return writeJSONLine(cmdName, stdout, map[string]any{
			"ok": true, "command": "init", "sovereign_keys_path": savedPath,
			"mode": "0600", "git_ignored": gitIgnored, "boundaries": []string{"git_release", "outbound_action"},
		})
	}
	return writeBytes(cmdName, stdout, []byte(fmt.Sprintf("Provisioned two-boundary sovereign keys -> %s (mode 0600, git_ignored=%t)\n", savedPath, gitIgnored)))
}

func ensureSovereignGitIgnore(dir string) bool {
	giPath := filepath.Join(dir, ".gitignore")
	raw, err := os.ReadFile(giPath)
	if err != nil {
		return false
	}
	return strings.Contains(string(raw), hook.SovereignKeysRelPath)
}
