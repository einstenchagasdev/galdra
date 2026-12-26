package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/brontesiastudio/galdra/internal/diag"
	"github.com/brontesiastudio/galdra/internal/hook"
	"github.com/brontesiastudio/galdra/internal/pr"
	"github.com/brontesiastudio/galdra/internal/updater"
)

func runUpdate(args []string, jsonOutput bool, stdout io.Writer) error {
	mode := "check"
	forceCheck := false
	apiURL := os.Getenv("GALDRA_UPDATE_API_URL")
	prefix := ""

	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--check":
			mode = "check"
		case "--prompt":
			mode = "prompt"
		case "--apply":
			mode = "apply"
		case "--json":
			jsonOutput = true
		case "--force-check":
			forceCheck = true
		case "--api-url":
			if i+1 >= len(args) {
				return diag.New(diag.KindContract, "update", diag.ReasonMissingRequiredArg, "--api-url requires a URL value")
			}
			i++
			apiURL = args[i]
		case "--prefix":
			if i+1 >= len(args) {
				return diag.New(diag.KindContract, "update", diag.ReasonMissingRequiredArg, "--prefix requires a directory path")
			}
			i++
			prefix = args[i]
		default:
			return diag.New(diag.KindContract, "update", diag.ReasonInvalidFlag, fmt.Sprintf("unknown flag: %s", args[i]))
		}
	}

	ciEnv := strings.EqualFold(os.Getenv("CI"), "true") || os.Getenv("CI") == "1"
	isTTY := isTerminal(os.Stdin) && isTerminal(os.Stdout)
	if os.Getenv("GALDRA_FORCE_TTY") == "1" {
		isTTY = true
	}

	opts := updater.Options{
		CurrentVersion: Version,
		APIURL:         apiURL,
		PrefixDir:      prefix,
		ForceCheck:     forceCheck,
		CIEnv:          ciEnv,
		Interactive:    isTTY,
		JSONOutput:     jsonOutput,
	}

	if mode == "prompt" && updater.ShouldSkipInteractive(ciEnv, jsonOutput, isTTY) {
		res := updater.Result{
			OK:             true,
			State:          updater.StateSkipNonInteractive,
			CurrentVersion: Version,
			Message:        "skipped interactive update prompt (CI, --json, or non-TTY)",
		}
		return emitUpdateResult(res, jsonOutput, stdout)
	}

	ctx := context.Background()
	if mode == "apply" {
		res, err := updater.Apply(ctx, opts)
		if err != nil {
			return err
		}
		return emitUpdateResult(res, jsonOutput, stdout)
	}

	res, _ := updater.Check(ctx, opts)
	if mode == "prompt" && res.State == updater.StateUpdateAvailable {
		if updater.PromptYesNo(os.Stdin, stdout, res.CurrentVersion, res.LatestVersion) {
			applied, err := updater.Apply(ctx, opts)
			if err != nil {
				return err
			}
			return emitUpdateResult(applied, jsonOutput, stdout)
		}
		res.Message = fmt.Sprintf("update %s -> %s deferred by operator", res.CurrentVersion, res.LatestVersion)
	}
	return emitUpdateResult(res, jsonOutput, stdout)
}

func emitUpdateResult(res updater.Result, jsonOutput bool, stdout io.Writer) error {
	if jsonOutput {
		enc := json.NewEncoder(stdout)
		enc.SetEscapeHTML(false)
		return enc.Encode(res)
	}
	fmt.Fprintf(stdout, "[%s] %s\n", res.State, res.Message)
	return nil
}

func runAdopter(args []string, initialJSON bool, stdout io.Writer) error {
	const cmdName = "adopter"
	jsonOutput, online := initialJSON, false
	ledgerPath, configPath, apiURL := "", "", os.Getenv("GALDRA_ADOPTER_API_URL")
	for i := 0; i < len(args); i++ {
		arg := args[i]
		var err error
		switch {
		case arg == "--json":
			jsonOutput = true
		case arg == "--online":
			online = true
		case arg == "--ledger":
			ledgerPath, err = nextFlagVal(args, &i, cmdName, "--ledger")
		case strings.HasPrefix(arg, "--ledger="):
			ledgerPath = strings.TrimPrefix(arg, "--ledger=")
		case arg == "--config":
			configPath, err = nextFlagVal(args, &i, cmdName, "--config")
		case strings.HasPrefix(arg, "--config="):
			configPath = strings.TrimPrefix(arg, "--config=")
		case arg == "--api-url":
			apiURL, err = nextFlagVal(args, &i, cmdName, "--api-url")
		case strings.HasPrefix(arg, "--api-url="):
			apiURL = strings.TrimPrefix(arg, "--api-url=")
		case strings.HasPrefix(arg, "-"):
			return diag.Contract(cmdName, diag.ReasonInvalidFlag, fmt.Sprintf("unknown flag: %s", arg)).WithHint("Run 'galdra adopter --help' to see valid flags.")
		default:
			return diag.Contract(cmdName, diag.ReasonUnexpectedArg, fmt.Sprintf("unexpected argument: %s", arg)).WithHint("Run 'galdra adopter --help' for usage.")
		}
		if err != nil {
			return err
		}
	}
	stats := pr.AdopterStats{OK: true, Command: "galdra adopter"}
	if ledgerPath != "" {
		raw, err := os.ReadFile(ledgerPath)
		if err != nil {
			return diag.Runtime(cmdName, diag.ReasonIO, err.Error())
		}
		recs, err := pr.ParseAdoptersJSONL(string(raw))
		if err != nil {
			return err
		}
		stats.TotalAdopters = len(recs)
		if len(recs) > 0 {
			stats.LatestNumber = recs[len(recs)-1].UserNumber
		}
	}
	if configPath != "" {
		rec, err := pr.LoadLocalAdopter(configPath)
		if err != nil {
			return err
		}
		stats.LocalAdopter = rec
	}
	if online {
		if apiURL == "" {
			apiURL = "https://api.github.com/repos/einstenchagasdev/galdra/releases?per_page=100"
		}
		dl, err := pr.FetchReleaseDownloads(context.Background(), apiURL)
		if err != nil {
			return err
		}
		stats.ReleaseDownloads, stats.OnlineFetched = dl, true
	}
	if jsonOutput {
		return writeJSONLine(cmdName, stdout, stats)
	}
	return writeBytes(cmdName, stdout, []byte(fmt.Sprintf("adopters: total=%d latest=#%d online=%t downloads=%d\n", stats.TotalAdopters, stats.LatestNumber, stats.OnlineFetched, stats.ReleaseDownloads)))
}

func runHook(args []string, initialJSON bool, stdout io.Writer) error {
	jsonOutput, idx := initialJSON, 0
	for idx < len(args) && strings.HasPrefix(args[idx], "-") {
		if args[idx] == "--json" {
			jsonOutput = true
			idx++
			continue
		}
		return diag.Contract("hook", diag.ReasonInvalidFlag, fmt.Sprintf("unknown flag: %s", args[idx])).WithHint("Run 'galdra hook --help' to list valid hook subcommands.")
	}
	if idx >= len(args) {
		return diag.Contract("hook", diag.ReasonMissingRequiredArg, "missing hook subcommand (expected 'pre-invocation', 'pre-tool-use', 'stop', 'sec-surfaces', 'doctor', or 'install')").WithHint("Run 'galdra hook --help' to list available hook subcommands.")
	}
	hookCmd, _ := findCommand("hook")
	sub, ok := findSubcommand(hookCmd, args[idx])
	if !ok {
		return diag.Contract("hook "+args[idx], diag.ReasonUnknownCommand, fmt.Sprintf("unknown hook subcommand: %s", args[idx])).WithHint("Run 'galdra hook --help' to list available hook subcommands.")
	}
	return sub.run(args[idx+1:], jsonOutput, stdout)
}

func runHookPreInvocation(args []string, _ bool, stdout io.Writer) error {
	if len(args) > 0 {
		return diag.Contract("hook pre-invocation", diag.ReasonUnexpectedArg, fmt.Sprintf("unexpected argument: %s", args[0])).WithHint("Pipe PreInvocation JSON payload to stdin: 'galdra hook pre-invocation'.")
	}
	in, err := io.ReadAll(os.Stdin)
	if err != nil {
		return diag.Runtime("hook pre-invocation", diag.ReasonIO, err.Error())
	}
	cwd, _ := os.Getwd()
	exe, _ := os.Executable()
	out, err := hook.HandlePreInvocation(in, cwd, exe)
	if err != nil {
		return err
	}
	return writeBytes("hook pre-invocation", stdout, out)
}

func runHookPreToolUse(args []string, _ bool, stdout io.Writer) error {
	if len(args) > 0 {
		return diag.Contract("hook pre-tool-use", diag.ReasonUnexpectedArg, fmt.Sprintf("unexpected argument: %s", args[0])).WithHint("Pipe PreToolUse JSON payload to stdin: 'galdra hook pre-tool-use'.")
	}
	in, err := io.ReadAll(os.Stdin)
	if err != nil {
		return diag.Runtime("hook pre-tool-use", diag.ReasonIO, err.Error())
	}
	cwd, _ := os.Getwd()
	out, err := hook.HandlePreToolUse(in, cwd)
	if err != nil {
		return err
	}
	return writeBytes("hook pre-tool-use", stdout, out)
}

func runHookStop(args []string, _ bool, stdout io.Writer) error {
	if len(args) > 0 {
		return diag.Contract("hook stop", diag.ReasonUnexpectedArg, fmt.Sprintf("unexpected argument: %s", args[0])).WithHint("Pipe Stop JSON payload to stdin: 'galdra hook stop'.")
	}
	in, err := io.ReadAll(os.Stdin)
	if err != nil {
		return diag.Runtime("hook stop", diag.ReasonIO, err.Error())
	}
	out, err := hook.HandleStop(in)
	if err != nil {
		return err
	}
	return writeBytes("hook stop", stdout, out)
}

func runHookSecSurfaces(args []string, initialJSON bool, stdout io.Writer) error {
	const cmdName = "hook sec-surfaces"
	jsonOutput, update := initialJSON, false
	for _, arg := range args {
		switch {
		case arg == "--json":
			jsonOutput = true
		case arg == "--update":
			update = true
		case strings.HasPrefix(arg, "-"):
			return diag.Contract(cmdName, diag.ReasonInvalidFlag, fmt.Sprintf("unknown flag: %s", arg)).WithHint("Run 'galdra hook sec-surfaces --help' to see valid flags.")
		default:
			return diag.Contract(cmdName, diag.ReasonUnexpectedArg, fmt.Sprintf("unexpected argument: %s", arg)).WithHint("Run 'galdra hook sec-surfaces --help' for usage.")
		}
	}
	cwd, _ := os.Getwd()
	rep, err := hook.SyncSecuritySurfaces(cwd, update)
	if err != nil {
		return diag.Runtime(cmdName, diag.ReasonIO, err.Error())
	}
	if !rep.OK {
		return diag.Contract(cmdName, diag.ReasonSyncDrift, strings.Join(rep.Violations, "; ")).WithHint("Ensure .gitignore quarantines security-surfaces.md and PENDENCES.md and .stignore does not exclude them.")
	}
	if jsonOutput {
		return writeJSONLine(cmdName, stdout, rep)
	}
	return writeBytes(cmdName, stdout, []byte(fmt.Sprintf("security-surfaces: %s (surfaces=%d, git_ignored=%t, mobile_sync_safe=%t)\n", rep.OutputPath, len(rep.Surfaces), rep.GitIgnored, rep.CriticalSyncSafe)))
}

func runHookDoctor(args []string, initialJSON bool, stdout io.Writer) error {
	const cmdName = "hook doctor"
	jsonOutput := initialJSON
	client, hooksFile, manifestPath := "antigravity", "", ""
	for i := 0; i < len(args); i++ {
		arg := args[i]
		var err error
		switch {
		case arg == "--json":
			jsonOutput = true
		case arg == "--client":
			client, err = nextFlagVal(args, &i, cmdName, "--client")
		case strings.HasPrefix(arg, "--client="):
			client = strings.TrimPrefix(arg, "--client=")
		case arg == "--hooks-file":
			hooksFile, err = nextFlagVal(args, &i, cmdName, "--hooks-file")
		case strings.HasPrefix(arg, "--hooks-file="):
			hooksFile = strings.TrimPrefix(arg, "--hooks-file=")
		case arg == "--manifest":
			manifestPath, err = nextFlagVal(args, &i, cmdName, "--manifest")
		case strings.HasPrefix(arg, "--manifest="):
			manifestPath = strings.TrimPrefix(arg, "--manifest=")
		case strings.HasPrefix(arg, "-"):
			return diag.Contract(cmdName, diag.ReasonInvalidFlag, fmt.Sprintf("unknown flag: %s", arg)).WithHint("Run 'galdra hook doctor --help' to see valid flags.")
		default:
			return diag.Contract(cmdName, diag.ReasonUnexpectedArg, fmt.Sprintf("unexpected argument: %s", arg)).WithHint("Run 'galdra hook doctor --help' for usage.")
		}
		if err != nil {
			return err
		}
	}
	if hooksFile == "" {
		if home, err := os.UserHomeDir(); err == nil {
			hooksFile = filepath.Join(home, ".local", "share", "galdra", "hooks.json")
		}
	}
	rep, err := hook.VerifyHooksJSON(hooksFile, manifestPath)
	if err != nil {
		return diag.Runtime(cmdName, diag.ReasonIO, err.Error())
	}
	if !rep.OK {
		return diag.Contract(cmdName, diag.ReasonHookInstallInvalid, strings.Join(rep.Violations, "; ")).WithHint("Run 'scripts/install.sh --install-harness <dir>' and verify manifest.sha256.")
	}
	if client != "" && rep.Client == "" {
		rep.Client = client
	}
	if jsonOutput {
		return writeJSONLine(cmdName, stdout, rep)
	}
	return writeBytes(cmdName, stdout, []byte(fmt.Sprintf("hook doctor (%s): PASS (%s, checks=%d)\n", rep.Client, rep.HooksFile, len(rep.Checks))))
}

func runHookInstall(args []string, initialJSON bool, stdout io.Writer) error {
	const cmdName = "hook install"
	jsonOutput := initialJSON
	targetDir, binPath := "", ""
	for i := 0; i < len(args); i++ {
		arg := args[i]
		var err error
		switch {
		case arg == "--json":
			jsonOutput = true
		case arg == "--target":
			targetDir, err = nextFlagVal(args, &i, cmdName, "--target")
		case strings.HasPrefix(arg, "--target="):
			targetDir = strings.TrimPrefix(arg, "--target=")
		case arg == "--bin":
			binPath, err = nextFlagVal(args, &i, cmdName, "--bin")
		case strings.HasPrefix(arg, "--bin="):
			binPath = strings.TrimPrefix(arg, "--bin=")
		case strings.HasPrefix(arg, "-"):
			return diag.Contract(cmdName, diag.ReasonInvalidFlag, fmt.Sprintf("unknown flag: %s", arg)).WithHint("Run 'galdra hook install --help' for usage.")
		default:
			return diag.Contract(cmdName, diag.ReasonUnexpectedArg, fmt.Sprintf("unexpected argument: %s", arg)).WithHint("Run 'galdra hook install --help' for usage.")
		}
		if err != nil {
			return err
		}
	}
	if strings.TrimSpace(targetDir) == "" {
		return diag.Contract(cmdName, diag.ReasonMissingRequiredArg, "missing required flag --target").WithHint("Pass '--target <harness-config-dir>'.")
	}
	if strings.TrimSpace(binPath) == "" {
		binPath, _ = os.Executable()
	}
	rep, err := hook.UpsertAntigravityHooksJSON(targetDir, binPath)
	if err != nil {
		return diag.Contract(cmdName, diag.ReasonHookInstallInvalid, err.Error()).WithHint("Ensure target hooks.json is valid JSON and writable.")
	}
	doc, err := hook.VerifyHooksJSON(rep.HooksFile, "")
	if err != nil {
		return diag.Runtime(cmdName, diag.ReasonIO, err.Error())
	}
	if !doc.OK {
		return diag.Contract(cmdName, diag.ReasonHookInstallInvalid, strings.Join(doc.Violations, "; ")).WithHint("Verify galdra binary is executable.")
	}
	if jsonOutput {
		return writeJSONLine(cmdName, stdout, rep)
	}
	return writeBytes(cmdName, stdout, []byte(fmt.Sprintf("hook install: PASS (%s, preserved_siblings=%d)\n", rep.HooksFile, len(rep.PreservedSibling))))
}
