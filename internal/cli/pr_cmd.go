package cli

import (
	"context"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"

	"github.com/brontesiastudio/galdra/internal/diag"
	"github.com/brontesiastudio/galdra/internal/pr"
)

func runPR(args []string, initialJSON bool, stdout io.Writer) error {
	jsonOutput := initialJSON
	idx := 0
	for idx < len(args) && strings.HasPrefix(args[idx], "-") {
		if args[idx] == "--json" {
			jsonOutput = true
			idx++
			continue
		}
		return diag.Contract("pr", diag.ReasonInvalidFlag, fmt.Sprintf("unknown flag: %s", args[idx]))
	}
	if idx >= len(args) {
		return diag.Contract("pr", diag.ReasonMissingRequiredArg, "missing pr subcommand (expected 'preview', 'review', 'short', or 'scoreboard')").
			WithHint("Run 'galdra pr --help' to list available pr subcommands.")
	}
	prCmd, _ := findCommand("pr")
	subName := args[idx]
	sub, ok := findSubcommand(prCmd, subName)
	if !ok {
		return diag.Contract("pr "+subName, diag.ReasonUnknownCommand, fmt.Sprintf("unknown pr subcommand: %s", subName)).
			WithHint("Run 'galdra pr --help' to list available pr subcommands.")
	}
	return sub.run(args[idx+1:], jsonOutput, stdout)
}

func nextFlagVal(args []string, i *int, cmdName, flagName string) (string, error) {
	if *i+1 >= len(args) || strings.HasPrefix(args[*i+1], "-") {
		return "", diag.Contract(cmdName, diag.ReasonMissingRequiredArg, fmt.Sprintf("flag %s requires a value", flagName)).
			WithHint(fmt.Sprintf("Run 'galdra %s --help' for usage.", cmdName))
	}
	*i++
	return args[*i], nil
}

func parsePRRenderFlag(args []string, i *int, cmdName string, opts *pr.PreviewOptions) (bool, error) {
	arg := args[*i]
	var val string
	var err error
	parseIntFlag := func(raw string) error {
		n, perr := strconv.Atoi(raw)
		if perr != nil || n <= 0 {
			return diag.Contract(cmdName, diag.ReasonInvalidFlag, fmt.Sprintf("invalid --leaf-literal-max %q (must be positive integer)", raw)).
				WithHint("Pass a positive integer, e.g. '--leaf-literal-max 5'.")
		}
		opts.LeafLiteralMax = n
		return nil
	}
	switch {
	case arg == "--color":
		opts.Color, err = nextFlagVal(args, i, cmdName, "--color")
	case strings.HasPrefix(arg, "--color="):
		opts.Color = strings.TrimPrefix(arg, "--color=")
	case arg == "--layout":
		opts.Layout, err = nextFlagVal(args, i, cmdName, "--layout")
	case strings.HasPrefix(arg, "--layout="):
		opts.Layout = strings.TrimPrefix(arg, "--layout=")
	case arg == "--leaf-mode":
		opts.LeafMode, err = nextFlagVal(args, i, cmdName, "--leaf-mode")
	case strings.HasPrefix(arg, "--leaf-mode="):
		opts.LeafMode = strings.TrimPrefix(arg, "--leaf-mode=")
	case arg == "--leaf-literal-max":
		if val, err = nextFlagVal(args, i, cmdName, "--leaf-literal-max"); err == nil {
			err = parseIntFlag(val)
		}
	case strings.HasPrefix(arg, "--leaf-literal-max="):
		err = parseIntFlag(strings.TrimPrefix(arg, "--leaf-literal-max="))
	default:
		return false, nil
	}
	return true, err
}

func runPRReview(args []string, initialJSON bool, stdout io.Writer) error {
	const cmdName = "pr review"
	jsonOutput := initialJSON
	opts := pr.ReviewOptions{PreviewOptions: pr.PreviewOptions{Format: "terminal", Layout: "cards", Color: string(pr.ColorAuto), LeafMode: "all", IsTTY: isTerminal(os.Stdout)}}
	var outPath string
	parsePR := func(raw string) error {
		n, err := strconv.Atoi(raw)
		if err != nil || n <= 0 {
			return diag.Contract(cmdName, diag.ReasonInvalidFlag, fmt.Sprintf("invalid --pr value %q (must be positive integer)", raw)).
				WithHint("Pass a positive integer, e.g. '--pr 15'.")
		}
		opts.PRRef = strconv.Itoa(n)
		return nil
	}
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if handled, herr := parsePRRenderFlag(args, &i, cmdName, &opts.PreviewOptions); handled {
			if herr != nil {
				return herr
			}
			continue
		}
		var err error
		switch {
		case arg == "--json":
			jsonOutput = true
		case arg == "--offline":
			opts.DisableRemote = true
		case arg == "--base":
			opts.Base, err = nextFlagVal(args, &i, cmdName, "--base")
		case strings.HasPrefix(arg, "--base="):
			opts.Base = strings.TrimPrefix(arg, "--base=")
		case arg == "--head":
			opts.Head, err = nextFlagVal(args, &i, cmdName, "--head")
		case strings.HasPrefix(arg, "--head="):
			opts.Head = strings.TrimPrefix(arg, "--head=")
		case arg == "--pr":
			var raw string
			if raw, err = nextFlagVal(args, &i, cmdName, "--pr"); err == nil {
				err = parsePR(raw)
			}
		case strings.HasPrefix(arg, "--pr="):
			err = parsePR(strings.TrimPrefix(arg, "--pr="))
		case arg == "--range-diff":
			opts.RangeDiffRef, err = nextFlagVal(args, &i, cmdName, "--range-diff")
		case strings.HasPrefix(arg, "--range-diff="):
			opts.RangeDiffRef = strings.TrimPrefix(arg, "--range-diff=")
		case arg == "--out":
			outPath, err = nextFlagVal(args, &i, cmdName, "--out")
		case strings.HasPrefix(arg, "--out="):
			outPath = strings.TrimPrefix(arg, "--out=")
		case strings.HasPrefix(arg, "-"):
			return diag.Contract(cmdName, diag.ReasonInvalidFlag, fmt.Sprintf("unknown flag: %s", arg)).
				WithHint("Run 'galdra pr review --help' to see valid flags.")
		default:
			return diag.Contract(cmdName, diag.ReasonUnexpectedArg, fmt.Sprintf("unexpected argument: %s", arg)).
				WithHint("Run 'galdra pr review --help' for usage.")
		}
		if err != nil {
			return err
		}
	}
	if jsonOutput {
		opts.Color = string(pr.ColorNever)
	}
	report, err := pr.Review(context.Background(), opts)
	if err != nil {
		return err
	}
	if outPath != "" {
		savedColor := report.Preview.ColorEnabled
		report.Preview.ColorEnabled = false
		rendered, rerr := pr.RenderReview(report)
		report.Preview.ColorEnabled = savedColor
		if rerr != nil {
			return rerr
		}
		if werr := os.WriteFile(outPath, []byte(rendered), 0o644); werr != nil {
			return diag.Runtime(cmdName, diag.ReasonIO, fmt.Sprintf("write review output %q: %v", outPath, werr))
		}
	}
	if jsonOutput {
		return writeJSONLine(cmdName, stdout, report)
	}
	rendered, err := pr.RenderReview(report)
	if err != nil {
		return err
	}
	return writeBytes(cmdName, stdout, []byte(rendered))
}

func runPRPreview(args []string, initialJSON bool, stdout io.Writer) error {
	const cmdName = "pr preview"
	jsonOutput := initialJSON
	opts := pr.PreviewOptions{
		Format:   "terminal",
		Layout:   "inline",
		Color:    string(pr.ColorAuto),
		LeafMode: "all",
		IsTTY:    isTerminal(os.Stdout),
	}

	for i := 0; i < len(args); i++ {
		arg := args[i]
		if handled, herr := parsePRRenderFlag(args, &i, cmdName, &opts); handled {
			if herr != nil {
				return herr
			}
			continue
		}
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
		case arg == "--format":
			if i+1 >= len(args) || strings.HasPrefix(args[i+1], "-") {
				return diag.Contract(cmdName, diag.ReasonMissingRequiredArg, "flag --format requires a value (terminal or github-summary)")
			}
			i++
			opts.Format = args[i]
		case strings.HasPrefix(arg, "--format="):
			opts.Format = strings.TrimPrefix(arg, "--format=")
		case strings.HasPrefix(arg, "-"):
			return diag.Contract(cmdName, diag.ReasonInvalidFlag, fmt.Sprintf("unknown flag: %s", arg))
		default:
			return diag.Contract(cmdName, diag.ReasonUnexpectedArg, fmt.Sprintf("unexpected argument: %s", arg))
		}
	}

	if opts.Staged && (opts.Base != "" || opts.Head != "") {
		return diag.Contract(cmdName, diag.ReasonInvalidFlag, "--staged cannot be combined with --base or --head")
	}

	if _, err := pr.ValidateFormat(opts.Format); err != nil {
		return err
	}
	if jsonOutput || opts.Format == "github-summary" {
		opts.Color = string(pr.ColorNever)
	}

	report, err := pr.Preview(context.Background(), opts)
	if err != nil {
		return err
	}

	if jsonOutput {
		return writeJSONLine(cmdName, stdout, report)
	}
	rendered, err := pr.Render(report)
	if err != nil {
		return err
	}
	return writeBytes(cmdName, stdout, []byte(rendered))
}

func runPRShort(args []string, initialJSON bool, stdout io.Writer) error {
	const cmdName = "pr short"
	jsonOutput := initialJSON
	cwd, _ := os.Getwd()
	opts := pr.ShortOptions{RepoDir: cwd, Color: string(pr.ColorAuto), IsTTY: isTerminal(os.Stdout)}
	parsePR := func(raw string) error {
		n, err := strconv.Atoi(raw)
		if err != nil || n <= 0 {
			return diag.Contract(cmdName, diag.ReasonInvalidFlag, fmt.Sprintf("invalid --pr value %q (must be positive integer)", raw)).WithHint("Pass a positive integer, e.g. '--pr 16'.")
		}
		opts.PRNumber = n
		return nil
	}
	for i := 0; i < len(args); i++ {
		arg := args[i]
		var err error
		switch {
		case arg == "--json":
			jsonOutput = true
		case arg == "--offline":
			opts.Offline = true
		case arg == "--base":
			opts.Base, err = nextFlagVal(args, &i, cmdName, "--base")
		case strings.HasPrefix(arg, "--base="):
			opts.Base = strings.TrimPrefix(arg, "--base=")
		case arg == "--head":
			opts.Head, err = nextFlagVal(args, &i, cmdName, "--head")
		case strings.HasPrefix(arg, "--head="):
			opts.Head = strings.TrimPrefix(arg, "--head=")
		case arg == "--url":
			opts.PRURL, err = nextFlagVal(args, &i, cmdName, "--url")
		case strings.HasPrefix(arg, "--url="):
			opts.PRURL = strings.TrimPrefix(arg, "--url=")
		case arg == "--color":
			opts.Color, err = nextFlagVal(args, &i, cmdName, "--color")
		case strings.HasPrefix(arg, "--color="):
			opts.Color = strings.TrimPrefix(arg, "--color=")
		case arg == "--pr":
			var raw string
			if raw, err = nextFlagVal(args, &i, cmdName, "--pr"); err == nil {
				err = parsePR(raw)
			}
		case strings.HasPrefix(arg, "--pr="):
			err = parsePR(strings.TrimPrefix(arg, "--pr="))
		case strings.HasPrefix(arg, "-"):
			return diag.Contract(cmdName, diag.ReasonInvalidFlag, fmt.Sprintf("unknown flag: %s", arg)).WithHint("Run 'galdra pr short --help' to see valid flags.")
		default:
			return diag.Contract(cmdName, diag.ReasonUnexpectedArg, fmt.Sprintf("unexpected argument: %s", arg)).WithHint("Run 'galdra pr short --help' for usage.")
		}
		if err != nil {
			return err
		}
	}
	if _, err := pr.ValidateColorMode(opts.Color); err != nil {
		return err
	}
	if jsonOutput {
		opts.Color = string(pr.ColorNever)
	}
	report, err := pr.BuildShort(context.Background(), opts)
	if err != nil {
		return err
	}
	if jsonOutput {
		return writeJSONLine(cmdName, stdout, report)
	}
	return writeBytes(cmdName, stdout, []byte(pr.RenderShort(report, pr.ResolveColorEnabled(opts.Color, opts.IsTTY, os.LookupEnv))))
}

func runPRScoreboard(args []string, initialJSON bool, stdout io.Writer) error {
	const cmdName = "pr scoreboard"
	jsonOutput, syncPath := initialJSON, ""
	var maintainers []string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		var err error
		switch {
		case arg == "--json":
			jsonOutput = true
		case arg == "--sync-pendences":
			syncPath, err = nextFlagVal(args, &i, cmdName, "--sync-pendences")
		case strings.HasPrefix(arg, "--sync-pendences="):
			syncPath = strings.TrimPrefix(arg, "--sync-pendences=")
		case arg == "--maintainers":
			var raw string
			if raw, err = nextFlagVal(args, &i, cmdName, "--maintainers"); err == nil {
				maintainers = splitCSV(raw)
			}
		case strings.HasPrefix(arg, "--maintainers="):
			maintainers = splitCSV(strings.TrimPrefix(arg, "--maintainers="))
		case strings.HasPrefix(arg, "-"):
			return diag.Contract(cmdName, diag.ReasonInvalidFlag, fmt.Sprintf("unknown flag: %s", arg)).WithHint("Run 'galdra pr scoreboard --help' to see valid flags.")
		default:
			return diag.Contract(cmdName, diag.ReasonUnexpectedArg, fmt.Sprintf("unexpected argument: %s", arg)).WithHint("Run 'galdra pr scoreboard --help' for usage.")
		}
		if err != nil {
			return err
		}
	}
	cwd, _ := os.Getwd()
	report, err := pr.BuildScoreboard(cwd, maintainers)
	if err != nil {
		return err
	}
	if syncPath != "" {
		if err := pr.SyncPendencesScoreboard(syncPath, report); err != nil {
			return err
		}
	}
	if jsonOutput {
		return writeJSONLine(cmdName, stdout, report)
	}
	return writeBytes(cmdName, stdout, []byte(pr.RenderScoreboard(report)))
}
