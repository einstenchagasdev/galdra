package cli

import (
	"context"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/brontesiastudio/galdra/internal/diag"
	"github.com/brontesiastudio/galdra/internal/guard"
	"github.com/brontesiastudio/galdra/internal/substrate"
)

func runDAG(args []string, initialJSON bool, stdout io.Writer) error {
	jsonOutput := initialJSON
	idx := 0
	for idx < len(args) && strings.HasPrefix(args[idx], "-") {
		if args[idx] == "--json" {
			jsonOutput = true
			idx++
			continue
		}
		return diag.Contract("dag", diag.ReasonInvalidFlag, fmt.Sprintf("unknown flag: %s", args[idx]))
	}
	if idx >= len(args) {
		return diag.Contract("dag", diag.ReasonMissingRequiredArg, "missing dag subcommand (expected 'check', 'graph', or 'prune')")
	}
	dagCmd, _ := findCommand("dag")
	subName := args[idx]
	sub, ok := findSubcommand(dagCmd, subName)
	if !ok {
		return diag.Contract("dag "+subName, diag.ReasonUnknownCommand, fmt.Sprintf("unknown dag subcommand: %s", subName))
	}
	return sub.run(args[idx+1:], jsonOutput, stdout)
}

func runDAGCheck(args []string, initialJSON bool, stdout io.Writer) error {
	const cmdName = "dag check"
	jsonOutput := initialJSON
	var opts guard.CheckOptions

	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--json":
			jsonOutput = true
		case arg == "--staged":
			opts.Staged = true
		case arg == "--base":
			if i+1 >= len(args) || strings.HasPrefix(args[i+1], "-") {
				return diag.Contract(cmdName, diag.ReasonMissingRequiredArg, "flag --base requires a revision value")
			}
			i++
			opts.Base = args[i]
		case strings.HasPrefix(arg, "--base="):
			opts.Base = strings.TrimPrefix(arg, "--base=")
		case arg == "--head":
			if i+1 >= len(args) || strings.HasPrefix(args[i+1], "-") {
				return diag.Contract(cmdName, diag.ReasonMissingRequiredArg, "flag --head requires a revision value")
			}
			i++
			opts.Head = args[i]
		case strings.HasPrefix(arg, "--head="):
			opts.Head = strings.TrimPrefix(arg, "--head=")
		case strings.HasPrefix(arg, "-"):
			return diag.Contract(cmdName, diag.ReasonInvalidFlag, fmt.Sprintf("unknown flag: %s", arg))
		default:
			return diag.Contract(cmdName, diag.ReasonUnexpectedArg, fmt.Sprintf("unexpected argument: %s", arg))
		}
	}

	if opts.Staged && (opts.Base != "" || opts.Head != "") {
		return diag.Contract(cmdName, diag.ReasonInvalidFlag, "--staged cannot be combined with --base or --head")
	}

	report, err := guard.Check(context.Background(), opts)
	if err != nil {
		return err
	}

	if !report.OK {
		reason := diag.ReasonDAGImmutability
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
	return writeBytes(cmdName, stdout, []byte(fmt.Sprintf("dag check (%s): PASS (0 violations)\n", report.Mode)))
}

func runDAGGraph(args []string, initialJSON bool, stdout io.Writer) error {
	const cmdName = "dag graph"
	jsonOutput := initialJSON
	opts := guard.GraphOptions{
		Format: "ansi",
	}
	var outPath string

	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--json":
			jsonOutput = true
		case arg == "--format":
			if i+1 >= len(args) || strings.HasPrefix(args[i+1], "-") {
				return diag.Contract(cmdName, diag.ReasonMissingRequiredArg, "flag --format requires a value (ansi, mermaid, or d2)")
			}
			i++
			opts.Format = args[i]
		case strings.HasPrefix(arg, "--format="):
			opts.Format = strings.TrimPrefix(arg, "--format=")
		case arg == "--range":
			if i+1 >= len(args) || strings.HasPrefix(args[i+1], "-") {
				return diag.Contract(cmdName, diag.ReasonMissingRequiredArg, "flag --range requires a revision range")
			}
			i++
			opts.Range = args[i]
		case strings.HasPrefix(arg, "--range="):
			opts.Range = strings.TrimPrefix(arg, "--range=")
		case arg == "-o" || arg == "--output":
			if i+1 >= len(args) || strings.HasPrefix(args[i+1], "-") {
				return diag.Contract(cmdName, diag.ReasonMissingRequiredArg, "flag -o requires an output file path")
			}
			i++
			outPath = args[i]
		case strings.HasPrefix(arg, "-o="):
			outPath = strings.TrimPrefix(arg, "-o=")
		case strings.HasPrefix(arg, "--output="):
			outPath = strings.TrimPrefix(arg, "--output=")
		case strings.HasPrefix(arg, "-"):
			return diag.Contract(cmdName, diag.ReasonInvalidFlag, fmt.Sprintf("unknown flag: %s", arg))
		default:
			return diag.Contract(cmdName, diag.ReasonUnexpectedArg, fmt.Sprintf("unexpected argument: %s", arg))
		}
	}

	// Validate format before running git/filesystem work.
	if _, err := guard.RenderGraph(&guard.GraphData{}, opts.Format); err != nil {
		return err
	}

	data, err := guard.BuildGraph(context.Background(), opts)
	if err != nil {
		return err
	}
	rendered, err := guard.RenderGraph(data, opts.Format)
	if err != nil {
		return err
	}

	if outPath != "" {
		if err := os.WriteFile(outPath, []byte(rendered), 0o644); err != nil {
			return diag.Runtime(cmdName, diag.ReasonIO, fmt.Sprintf("write graph output %q: %v", outPath, err))
		}
		if jsonOutput {
			return writeJSONLine(cmdName, stdout, dagGraphPayload{
				OK:     true,
				Format: opts.Format,
				Output: outPath,
				Data:   data,
			})
		}
		return writeBytes(cmdName, stdout, []byte(fmt.Sprintf("wrote %s graph to %s\n", opts.Format, outPath)))
	}

	if jsonOutput {
		return writeJSONLine(cmdName, stdout, dagGraphPayload{
			OK:     true,
			Format: opts.Format,
			Graph:  rendered,
			Data:   data,
		})
	}
	return writeBytes(cmdName, stdout, []byte(rendered))
}

func runCI(args []string, initialJSON bool, stdout io.Writer) error {
	const cmdName = "ci"
	opts := substrate.CIOptions{
		Base:       "origin/main",
		Head:       "HEAD",
		JSONOutput: initialJSON,
		PromptOut:  os.Stderr,
	}

	for i := 0; i < len(args); i++ {
		arg := args[i]
		switch {
		case arg == "--json":
			opts.JSONOutput = true
		case arg == "--proceed-anyway":
			opts.ProceedAnyway = true
		case arg == "--base":
			if i+1 >= len(args) || strings.HasPrefix(args[i+1], "-") {
				return diag.Contract(cmdName, diag.ReasonMissingRequiredArg, "flag --base requires a revision value")
			}
			i++
			opts.Base = args[i]
		case strings.HasPrefix(arg, "--base="):
			opts.Base = strings.TrimPrefix(arg, "--base=")
		case arg == "--head":
			if i+1 >= len(args) || strings.HasPrefix(args[i+1], "-") {
				return diag.Contract(cmdName, diag.ReasonMissingRequiredArg, "flag --head requires a revision value")
			}
			i++
			opts.Head = args[i]
		case strings.HasPrefix(arg, "--head="):
			opts.Head = strings.TrimPrefix(arg, "--head=")
		case arg == "--skip":
			if i+1 >= len(args) || strings.HasPrefix(args[i+1], "-") {
				return diag.Contract(cmdName, diag.ReasonMissingRequiredArg, "flag --skip requires a comma-separated stage list")
			}
			i++
			opts.Skip = append(opts.Skip, args[i])
		case strings.HasPrefix(arg, "--skip="):
			opts.Skip = append(opts.Skip, strings.TrimPrefix(arg, "--skip="))
		case strings.HasPrefix(arg, "-"):
			return diag.Contract(cmdName, diag.ReasonInvalidFlag, fmt.Sprintf("unknown flag: %s", arg))
		default:
			return diag.Contract(cmdName, diag.ReasonUnexpectedArg, fmt.Sprintf("unexpected argument: %s", arg))
		}
	}

	report, err := substrate.RunCI(context.Background(), opts)
	if err != nil {
		return err
	}
	if opts.JSONOutput {
		return writeJSONLine(cmdName, stdout, report)
	}

	var b strings.Builder
	if !report.Certified {
		b.WriteString("UNCERTIFIED: one or more CI stages were skipped\n")
	}
	for _, st := range report.Stages {
		fmt.Fprintf(&b, "  [%s] %s (%dms)\n", strings.ToUpper(st.Status), st.Name, st.DurationMs)
	}
	return writeBytes(cmdName, stdout, []byte(b.String()))
}

func runCD(args []string, initialJSON bool, stdout io.Writer) error {
	const cmdName = "cd"
	pos, jsonOutput, err := parseCommonFlags(cmdName, args, initialJSON)
	if err != nil {
		return err
	}
	if len(pos) > 0 {
		return diag.Contract(cmdName, diag.ReasonUnexpectedArg, fmt.Sprintf("unexpected argument: %s", pos[0]))
	}
	report, err := substrate.RunCD(context.Background(), substrate.CDOptions{})
	if err != nil {
		return err
	}
	if jsonOutput {
		return writeJSONLine(cmdName, stdout, report)
	}
	var b strings.Builder
	fmt.Fprintf(&b, "cd: PASS (certified=true, build_sha256=%s)\n", report.BuildSHA)
	for _, st := range report.Stages {
		fmt.Fprintf(&b, "  [%s] %s (%dms)\n", strings.ToUpper(st.Status), st.Name, st.DurationMs)
	}
	return writeBytes(cmdName, stdout, []byte(b.String()))
}

func runDAGPrune(args []string, initialJSON bool, stdout io.Writer) error {
	const cmdName = "dag prune"
	jsonOutput := initialJSON
	cwd, _ := os.Getwd()
	opts := guard.PruneOptions{RepoDir: cwd}
	for i := 0; i < len(args); i++ {
		arg := args[i]
		var err error
		switch {
		case arg == "--json":
			jsonOutput = true
		case arg == "--branch":
			opts.Branch, err = nextFlagVal(args, &i, cmdName, "--branch")
		case strings.HasPrefix(arg, "--branch="):
			opts.Branch = strings.TrimPrefix(arg, "--branch=")
		case arg == "--reset-to":
			opts.ResetTo, err = nextFlagVal(args, &i, cmdName, "--reset-to")
		case strings.HasPrefix(arg, "--reset-to="):
			opts.ResetTo = strings.TrimPrefix(arg, "--reset-to=")
		case arg == "--restore":
			opts.Restore, err = nextFlagVal(args, &i, cmdName, "--restore")
		case strings.HasPrefix(arg, "--restore="):
			opts.Restore = strings.TrimPrefix(arg, "--restore=")
		case arg == "--trunk":
			opts.TrunkRef, err = nextFlagVal(args, &i, cmdName, "--trunk")
		case strings.HasPrefix(arg, "--trunk="):
			opts.TrunkRef = strings.TrimPrefix(arg, "--trunk=")
		case strings.HasPrefix(arg, "-"):
			return diag.Contract(cmdName, diag.ReasonInvalidFlag, fmt.Sprintf("unknown flag: %s", arg)).WithHint("Run 'galdra dag prune --help' for usage.")
		default:
			return diag.Contract(cmdName, diag.ReasonUnexpectedArg, fmt.Sprintf("unexpected argument: %s", arg)).WithHint("Run 'galdra dag prune --help' for usage.")
		}
		if err != nil {
			return err
		}
	}
	if strings.TrimSpace(opts.Branch) == "" {
		return diag.Contract(cmdName, diag.ReasonMissingRequiredArg, "missing required flag --branch").WithHint("Pass '--branch <non-trunk-branch>'.")
	}
	rep, err := guard.PrunePreMainBranch(context.Background(), opts)
	if err != nil {
		return err
	}
	if jsonOutput {
		return writeJSONLine(cmdName, stdout, rep)
	}
	return writeBytes(cmdName, stdout, []byte(fmt.Sprintf("dag prune (%s): branch=%s old=%s new=%s backup=%s\n", rep.Action, rep.Branch, rep.OldSHA, rep.NewSHA, rep.BackupRef)))
}
