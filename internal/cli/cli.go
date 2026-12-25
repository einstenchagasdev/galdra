package cli

import (
	"bytes"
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
	"github.com/brontesiastudio/galdra/internal/substrate"
	"github.com/brontesiastudio/galdra/internal/updater"
)

func findCommand(name string) (Command, bool) {
	for _, cmd := range Commands() {
		if cmd.Name == name {
			return cmd, true
		}
	}
	return Command{}, false
}

func findSubcommand(cmd Command, name string) (Command, bool) {
	for _, sub := range cmd.Subcommands {
		if sub.Name == name {
			return sub, true
		}
	}
	return Command{}, false
}

// Run dispatches args against the single declarative command registry and writes output to stdout.
// On any contract error (exit 2), zero bytes are written to stdout.
func scanHelpFlag(args []string, initialJSON bool) (help, jsonOut bool) {
	jsonOut = initialJSON
	for _, a := range args {
		if a == "-h" || a == "--help" {
			help = true
		} else if a == "--json" {
			jsonOut = true
		}
	}
	return help, jsonOut
}

func emitAllHelp(jsonOutput bool, stdout io.Writer) error {
	cmds := Commands()
	if jsonOutput {
		return writeJSONLine("help", stdout, helpListPayload{OK: true, Name: AppName, Version: Version, Commands: cmds})
	}
	return writeBytes("help", stdout, []byte(renderAllHelp(cmds)))
}

func emitCommandHelp(cmd Command, jsonOutput bool, stdout io.Writer) error {
	if jsonOutput {
		return writeJSONLine("help", stdout, helpTopicPayload{OK: true, Name: AppName, Version: Version, Command: cmd})
	}
	return writeBytes("help", stdout, []byte(renderCommandHelp(cmd)))
}

func Run(args []string, stdout io.Writer) error {
	jsonOutput, wantHelp := false, false
	idx := 0
	for idx < len(args) && strings.HasPrefix(args[idx], "-") {
		switch args[idx] {
		case "--json":
			jsonOutput = true
		case "-h", "--help":
			wantHelp = true
		default:
			return diag.Contract("", diag.ReasonInvalidFlag, fmt.Sprintf("unknown flag: %s", args[idx])).
				WithHint("Run 'galdra --help' to list valid global flags (--json, -h, --help).")
		}
		idx++
	}
	if wantHelp {
		if idx < len(args) {
			if cmd, ok := findCommand(args[idx]); ok {
				_, jsonOutput = scanHelpFlag(args[idx+1:], jsonOutput)
				return emitCommandHelp(cmd, jsonOutput, stdout)
			}
		}
		return emitAllHelp(jsonOutput, stdout)
	}
	if idx >= len(args) {
		return diag.Contract("", diag.ReasonMissingRequiredArg, "missing command; run 'galdra help' for available commands").
			WithHint("Run 'galdra --help' to list available commands.")
	}

	cmdName := args[idx]
	cmd, ok := findCommand(cmdName)
	if !ok {
		return diag.Contract(cmdName, diag.ReasonUnknownCommand, fmt.Sprintf("unknown command: %s", cmdName)).
			WithHint("Run 'galdra --help' to list available commands.")
	}
	rest := args[idx+1:]
	if help, hj := scanHelpFlag(rest, jsonOutput); help {
		target := cmd
		if len(cmd.Subcommands) > 0 {
			for _, a := range rest {
				if !strings.HasPrefix(a, "-") {
					if sub, sok := findSubcommand(cmd, a); sok {
						target = sub
					}
					break
				}
			}
		}
		return emitCommandHelp(target, hj, stdout)
	}
	return cmd.run(rest, jsonOutput, stdout)
}

func parseCommonFlags(command string, args []string, initialJSON bool) (positional []string, jsonOutput bool, err error) {
	jsonOutput = initialJSON
	for _, arg := range args {
		if arg == "--json" {
			jsonOutput = true
			continue
		}
		if strings.HasPrefix(arg, "-") {
			return nil, false, diag.Contract(command, diag.ReasonInvalidFlag, fmt.Sprintf("unknown flag: %s", arg))
		}
		positional = append(positional, arg)
	}
	return positional, jsonOutput, nil
}

func runVersion(args []string, initialJSON bool, stdout io.Writer) error {
	pos, jsonOutput, err := parseCommonFlags("version", args, initialJSON)
	if err != nil {
		return err
	}
	if len(pos) > 0 {
		return diag.Contract("version", diag.ReasonUnexpectedArg, fmt.Sprintf("unexpected argument: %s", pos[0]))
	}

	if jsonOutput {
		return writeJSONLine("version", stdout, versionPayload{
			OK:        true,
			Name:      AppName,
			Version:   Version,
			Commit:    Commit,
			BuildDate: BuildDate,
		})
	}

	line := fmt.Sprintf("%s %s (commit %s, build_date %s)\n", AppName, Version, Commit, BuildDate)
	return writeBytes("version", stdout, []byte(line))
}

func runHelp(args []string, initialJSON bool, stdout io.Writer) error {
	pos, jsonOutput, err := parseCommonFlags("help", args, initialJSON)
	if err != nil {
		return err
	}
	if len(pos) > 1 {
		return diag.Contract("help", diag.ReasonUnexpectedArg, fmt.Sprintf("unexpected argument: %s", pos[1]))
	}

	if len(pos) == 1 {
		topic := pos[0]
		cmd, ok := findCommand(topic)
		if !ok {
			return diag.Contract("help", diag.ReasonUnknownCommand, fmt.Sprintf("unknown command: %s", topic))
		}
		if jsonOutput {
			return writeJSONLine("help", stdout, helpTopicPayload{
				OK:      true,
				Name:    AppName,
				Version: Version,
				Command: cmd,
			})
		}
		return writeBytes("help", stdout, []byte(renderCommandHelp(cmd)))
	}

	cmds := Commands()
	if jsonOutput {
		return writeJSONLine("help", stdout, helpListPayload{
			OK:       true,
			Name:     AppName,
			Version:  Version,
			Commands: cmds,
		})
	}
	return writeBytes("help", stdout, []byte(renderAllHelp(cmds)))
}

func runDoctor(args []string, initialJSON bool, stdout io.Writer) error {
	const cmdName = "doctor"
	pos, jsonOutput, err := parseCommonFlags(cmdName, args, initialJSON)
	if err != nil {
		return err
	}
	if len(pos) > 0 {
		return diag.Contract(cmdName, diag.ReasonUnexpectedArg, fmt.Sprintf("unexpected argument: %s", pos[0]))
	}
	report, err := substrate.Doctor(context.Background(), "", nil)
	if err != nil {
		return err
	}
	if jsonOutput {
		return writeJSONLine(cmdName, stdout, report)
	}
	var b strings.Builder
	b.WriteString("Galdra Doctor\n")
	fmt.Fprintf(&b, "  hooks_path: %q\n", report.HooksPath)
	fmt.Fprintf(&b, "  identity: %s <%s>\n", report.UserName, report.UserEmail)
	fmt.Fprintf(&b, "  signing: gpg.format=%q commit.gpgsign=%q key_configured=%t\n",
		report.GPGFormat, report.CommitGPGSign, report.SigningKeyConfigured)
	b.WriteString("  substrates:\n")
	for _, t := range report.Tools {
		status := "MISSING"
		if t.Available {
			status = t.Path
		}
		fmt.Fprintf(&b, "    - %-12s %s\n", t.Name, status)
	}
	return writeBytes(cmdName, stdout, []byte(b.String()))
}

func runAudit(args []string, initialJSON bool, stdout io.Writer) error {
	const cmdName = "audit"
	jsonOutput := initialJSON
	mode := "auto"
	var pos []string

	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--json":
			jsonOutput = true
		case arg == "--mode":
			if i+1 >= len(args) || strings.HasPrefix(args[i+1], "-") {
				return diag.Contract(cmdName, diag.ReasonMissingRequiredArg, "flag --mode requires a value (auto or normative)")
			}
			i++
			mode = args[i]
		case strings.HasPrefix(arg, "--mode="):
			mode = strings.TrimPrefix(arg, "--mode=")
		case strings.HasPrefix(arg, "-"):
			return diag.Contract(cmdName, diag.ReasonInvalidFlag, fmt.Sprintf("unknown flag: %s", arg))
		default:
			pos = append(pos, arg)
		}
	}

	if len(pos) == 0 {
		return diag.Contract(cmdName, diag.ReasonMissingRequiredArg, "missing required target directory argument")
	}
	if len(pos) > 1 {
		return diag.Contract(cmdName, diag.ReasonUnexpectedArg, fmt.Sprintf("unexpected argument: %s", pos[1]))
	}

	report, err := substrate.Audit(context.Background(), pos[0], mode)
	if err != nil {
		return err
	}
	if !report.OK {
		reason := diag.ReasonTopologyMismatch
		msgs := make([]string, 0, len(report.Violations))
		for idx, v := range report.Violations {
			if idx == 0 && v.Reason != "" {
				reason = v.Reason
			}
			msgs = append(msgs, v.Message)
		}
		return diag.Contract(cmdName, reason, strings.Join(msgs, "; "))
	}

	if jsonOutput {
		return writeJSONLine(cmdName, stdout, report)
	}
	line := fmt.Sprintf("audit (%s): PASS (%d file(s) checked, 0 violations)\n", report.Topology, report.FilesChecked)
	return writeBytes(cmdName, stdout, []byte(line))
}

func renderAllHelp(cmds []Command) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s %s\n\nUsage:\n  %s <command> [--json]\n\nCommands:\n", AppName, Version, AppName)
	for _, cmd := range cmds {
		fmt.Fprintf(&b, "  %-10s %s\n", cmd.Name, cmd.Summary)
	}
	return b.String()
}

func renderCommandHelp(cmd Command) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s — %s\n\nUsage:\n  %s\n", cmd.Name, cmd.Summary, cmd.Usage)
	if len(cmd.Subcommands) > 0 {
		b.WriteString("\nSubcommands:\n")
		for _, sub := range cmd.Subcommands {
			fmt.Fprintf(&b, "  %-10s %s\n", sub.Name, sub.Summary)
		}
	}
	if len(cmd.Flags) > 0 {
		b.WriteString("\nFlags:\n")
		for _, fl := range cmd.Flags {
			fmt.Fprintf(&b, "  %-10s %s\n", fl.Name, fl.Description)
		}
	}
	return b.String()
}

func writeJSONLine(command string, w io.Writer, payload any) error {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	if err := enc.Encode(payload); err != nil {
		return diag.Runtime(command, diag.ReasonInternal, fmt.Sprintf("failed to encode JSON output: %v", err))
	}
	return writeBytes(command, w, buf.Bytes())
}

func writeBytes(command string, w io.Writer, data []byte) error {
	if w == nil {
		return diag.Runtime(command, diag.ReasonIO, "output writer is nil")
	}
	if _, err := w.Write(data); err != nil {
		return diag.Runtime(command, diag.ReasonIO, fmt.Sprintf("failed to write output: %v", err))
	}
	return nil
}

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

func isTerminal(f *os.File) bool {
	if f == nil {
		return false
	}
	fi, err := f.Stat()
	if err != nil {
		return false
	}
	return (fi.Mode() & os.ModeCharDevice) != 0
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
		return diag.Contract("hook", diag.ReasonMissingRequiredArg, "missing hook subcommand (expected 'pre-invocation', 'stop', 'sec-surfaces', 'doctor', or 'install')").WithHint("Run 'galdra hook --help' to list available hook subcommands.")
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

func splitCSV(raw string) []string {
	var out []string
	for _, part := range strings.Split(raw, ",") {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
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
