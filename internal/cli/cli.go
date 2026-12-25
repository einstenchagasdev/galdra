package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/brontesiastudio/galdra/internal/diag"
	"github.com/brontesiastudio/galdra/internal/substrate"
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

func splitCSV(raw string) []string {
	var out []string
	for _, part := range strings.Split(raw, ",") {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}
