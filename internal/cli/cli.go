package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/brontesiastudio/galdra/internal/diag"
	"github.com/brontesiastudio/galdra/internal/guard"
	"github.com/brontesiastudio/galdra/internal/hook"
	"github.com/brontesiastudio/galdra/internal/pr"
	"github.com/brontesiastudio/galdra/internal/substrate"
	"github.com/brontesiastudio/galdra/internal/updater"
)

const (
	// AppName is the canonical CLI binary name.
	AppName = "galdra"
)

// Build metadata variables injectable via -ldflags.
var (
	Version   = "0.0.0"
	Commit    = "dev"
	BuildDate = "unknown"
)

// FlagSpec describes a single flag supported by a registered command.
type FlagSpec struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

// Command defines a single declarative entry in the CLI registry.
// Both dispatch and help rendering read exclusively from this structure.
type Command struct {
	Name         string     `json:"name"`
	Summary      string     `json:"summary"`
	Usage        string     `json:"usage"`
	RequiresArgs bool       `json:"requires_args,omitempty"`
	Flags        []FlagSpec `json:"flags,omitempty"`
	Subcommands  []Command  `json:"subcommands,omitempty"`
	run          func(args []string, jsonOutput bool, stdout io.Writer) error
}

type versionPayload struct {
	OK        bool   `json:"ok"`
	Name      string `json:"name"`
	Version   string `json:"version"`
	Commit    string `json:"commit"`
	BuildDate string `json:"build_date"`
}

type helpListPayload struct {
	OK       bool      `json:"ok"`
	Name     string    `json:"name"`
	Version  string    `json:"version"`
	Commands []Command `json:"commands"`
}

type helpTopicPayload struct {
	OK      bool    `json:"ok"`
	Name    string  `json:"name"`
	Version string  `json:"version"`
	Command Command `json:"command"`
}

type dagGraphPayload struct {
	OK     bool             `json:"ok"`
	Format string           `json:"format"`
	Output string           `json:"output,omitempty"`
	Graph  string           `json:"graph,omitempty"`
	Data   *guard.GraphData `json:"data"`
}

// Commands returns the single declarative command registry driving both help and dispatch.
func Commands() []Command {
	return []Command{
		{
			Name:    "help",
			Summary: "Render usage documentation derived directly from the live command registry.",
			Usage:   "galdra help [command] [--json]",
			Flags: []FlagSpec{
				{
					Name:        "--json",
					Description: "Emit machine-readable single-object JSON output.",
				},
			},
			run: runHelp,
		},
		{
			Name:    "version",
			Summary: "Emit semantic version and build metadata.",
			Usage:   "galdra version [--json]",
			Flags: []FlagSpec{
				{
					Name:        "--json",
					Description: "Emit machine-readable single-object JSON output.",
				},
			},
			run: runVersion,
		},
		{
			Name:         "init",
			Summary:      "Scaffold deterministic recognition, hierarchy, and engagement workspace phases.",
			Usage:        "galdra init <rec|hrc|eng|full> <enterprise>/<project> [--dry-run] [--json]",
			RequiresArgs: true,
			Flags: []FlagSpec{
				{Name: "--dry-run", Description: "Compute read-only workspace delta without touching disk."},
				{Name: "--json", Description: "Emit machine-readable single-object JSON output."},
			},
			run: runInit,
		},
		{
			Name:    "doctor",
			Summary: "Inspect local Git identity, signing readiness, and leaf substrate availability.",
			Usage:   "galdra doctor [--json]",
			Flags: []FlagSpec{
				{Name: "--json", Description: "Emit machine-readable single-object JSON output."},
			},
			run: runDoctor,
		},
		{
			Name:         "audit",
			Summary:      "Run read-only structural, document-substrate, and topology conformance checks.",
			Usage:        "galdra audit <dir> [--mode auto|normative] [--json]",
			RequiresArgs: true,
			Flags: []FlagSpec{
				{Name: "--mode", Description: "Audit mode: auto (default) or normative."},
				{Name: "--json", Description: "Emit machine-readable single-object JSON output."},
			},
			run: runAudit,
		},
		{
			Name:    "ci",
			Summary: "Orchestrate local/CI verification across leaf make, audit, dag check, actionlint, and zizmor.",
			Usage:   "galdra ci [--base <ref>] [--head <ref>] [--skip <stage,...>] [--proceed-anyway] [--json]",
			Flags: []FlagSpec{
				{Name: "--base", Description: "Base Git revision for DAG check (default origin/main)."},
				{Name: "--head", Description: "Head Git revision for DAG check (default HEAD)."},
				{Name: "--skip", Description: "Comma-separated stages to bypass (marks run UNCERTIFIED)."},
				{Name: "--proceed-anyway", Description: "Bypass missing optional substrates in interactive TTY (marks run UNCERTIFIED)."},
				{Name: "--json", Description: "Emit machine-readable single-object JSON output."},
			},
			run: runCI,
		},
		{
			Name:    "cd",
			Summary: "Run strict pre-release verification with zero skip overrides permitted.",
			Usage:   "galdra cd [--json]",
			Flags: []FlagSpec{
				{Name: "--json", Description: "Emit machine-readable single-object JSON output."},
			},
			run: runCD,
		},
		{
			Name:         "dag",
			Summary:      "Run Forest Ranger DAG immutability checks, graph projections, and guarded pre-main pruning.",
			Usage:        "galdra dag <check|graph|prune> [flags]",
			RequiresArgs: true,
			Subcommands: []Command{
				{
					Name:    "check",
					Summary: "Verify retroactive immutability, Critic Verdict Log append-only, release ancestry, and manifest hygiene.",
					Usage:   "galdra dag check [--staged | --base <ref> --head <ref>] [--json]",
					Flags: []FlagSpec{
						{Name: "--staged", Description: "Inspect only staged index changes against HEAD."},
						{Name: "--base", Description: "Base Git revision for range inspection."},
						{Name: "--head", Description: "Head Git revision for range inspection."},
						{Name: "--json", Description: "Emit machine-readable single-object JSON output."},
					},
					run: runDAGCheck,
				},
				{
					Name:    "graph",
					Summary: "Project Git Merkle commits and governed ADR/doc nodes in deterministic topological order.",
					Usage:   "galdra dag graph [--format ansi|mermaid|d2] [--range <rev>] [-o <path>] [--json]",
					Flags: []FlagSpec{
						{Name: "--format", Description: "Output format: ansi (default), mermaid, or d2."},
						{Name: "--range", Description: "Git revision range to project."},
						{Name: "-o", Description: "Write rendered graph to the specified file path."},
						{Name: "--json", Description: "Emit machine-readable single-object JSON output."},
					},
					run: runDAGGraph,
				},
				{
					Name:    "prune",
					Summary: "Safely prune, reset, or restore an unmerged pre-main branch with atomic refs/galdra-backup/* snapshot.",
					Usage:   "galdra dag prune --branch <name> [--reset-to <ref> | --restore <backup-ref>] [--trunk <ref>] [--json]",
					Flags: []FlagSpec{
						{Name: "--branch", Description: "Target unmerged non-trunk branch name."},
						{Name: "--reset-to", Description: "Reset target branch to a valid ancestor commit descending from trunk."},
						{Name: "--restore", Description: "Restore branch from an existing refs/galdra-backup/* snapshot."},
						{Name: "--trunk", Description: "Protected trunk reference override (default: origin/main or main)."},
						{Name: "--json", Description: "Emit machine-readable single-object JSON output."},
					},
					run: runDAGPrune,
				},
			},
			run: runDAG,
		},
		{
			Name:         "pr",
			Summary:      "Run pre-commit, PR preview, review dossier, <5s short card, and problem scoreboard audits.",
			Usage:        "galdra pr <preview|review|short|scoreboard> [flags]",
			RequiresArgs: true,
			Subcommands: []Command{
				{
					Name:    "preview",
					Summary: "Audit staged changes or a commit range with PR Identity Card, Semantic Leaf Diff, DCO/signing, and Mermaid DAG slice.",
					Usage:   "galdra pr preview [--staged | --base <ref> --head <ref>] [--format terminal|github-summary] [--layout inline|cards] [--color auto|always|never] [--leaf-mode all|code-and-modified] [--leaf-literal-max <n>] [--json]",
					Flags: []FlagSpec{
						{Name: "--staged", Description: "Inspect staged index changes and local signing readiness."},
						{Name: "--base", Description: "Base Git revision for range preview."},
						{Name: "--head", Description: "Head Git revision for range preview."},
						{Name: "--format", Description: "Output format: terminal (default) or github-summary."},
						{Name: "--layout", Description: "Tree layout: inline (default) or cards."},
						{Name: "--color", Description: "ANSI color mode: auto (default), always, or never."},
						{Name: "--leaf-mode", Description: "Leaf extraction scope: all (default) or code-and-modified."},
						{Name: "--leaf-literal-max", Description: "Max changed lines rendered literally before synthesis (default 5)."},
						{Name: "--json", Description: "Emit machine-readable single-object JSON output."},
					},
					run: runPRPreview,
				},
				{
					Name:    "review",
					Summary: "Generate a unified PR review dossier combining PR Identity Card, Semantic Leaf Diff, git range-diff, and offline-safe gh metadata.",
					Usage:   "galdra pr review [--base <ref>] [--head <ref>] [--pr <num>] [--range-diff <ref>] [--layout cards|inline] [--color auto|always|never] [--leaf-mode all|code-and-modified] [--leaf-literal-max <n>] [--offline] [--out <path>] [--json]",
					Flags: []FlagSpec{
						{Name: "--base", Description: "Base Git revision for review diff."},
						{Name: "--head", Description: "Head Git revision for review diff."},
						{Name: "--pr", Description: "Pull request number to query via gh pr view."},
						{Name: "--range-diff", Description: "Prior revision or range for git range-diff comparison."},
						{Name: "--layout", Description: "Tree layout: cards (default) or inline."},
						{Name: "--color", Description: "ANSI color mode: auto (default), always, or never."},
						{Name: "--leaf-mode", Description: "Leaf extraction scope: all (default) or code-and-modified."},
						{Name: "--leaf-literal-max", Description: "Max changed lines rendered literally before synthesis (default 5)."},
						{Name: "--offline", Description: "Skip remote gh pr view lookup cleanly."},
						{Name: "--out", Description: "Write rendered Markdown review report to path."},
						{Name: "--json", Description: "Emit machine-readable single-object JSON output."},
					},
					run: runPRReview,
				},
				{
					Name:    "short",
					Summary: "Render a <5s executive PR short card with <=50-col box-drawing DAG, [FORMAL] layer, and unabbreviated tree.",
					Usage:   "galdra pr short [--base <ref>] [--head <ref>] [--pr <num>] [--url <url>] [--color auto|always|never] [--offline] [--json]",
					Flags: []FlagSpec{
						{Name: "--base", Description: "Base Git revision for short diff."},
						{Name: "--head", Description: "Head Git revision for short diff."},
						{Name: "--pr", Description: "Pull request number override."},
						{Name: "--url", Description: "Explicit Pull Request URL override."},
						{Name: "--color", Description: "ANSI color mode: auto (default), always, or never."},
						{Name: "--offline", Description: "Skip remote gh lookup cleanly."},
						{Name: "--json", Description: "Emit machine-readable single-object JSON output."},
					},
					run: runPRShort,
				},
				{
					Name:    "scoreboard",
					Summary: "Compute pure-projection problem scoreboard (Own vs Third-Party vs Upstream) with optional PENDENCES.md sync.",
					Usage:   "galdra pr scoreboard [--sync-pendences <path>] [--maintainers <csv>] [--json]",
					Flags: []FlagSpec{
						{Name: "--sync-pendences", Description: "Sync rendered scoreboard into local quarantined PENDENCES.md."},
						{Name: "--maintainers", Description: "Comma-separated list of maintainer emails or handles."},
						{Name: "--json", Description: "Emit machine-readable single-object JSON output."},
					},
					run: runPRScoreboard,
				},
			},
			run: runPR,
		},
		{
			Name:    "update",
			Summary: "Check for newer Galdra releases (24h TTL) and apply SHA-256 verified upgrades.",
			Usage:   "galdra update [--check|--prompt|--apply] [--force-check] [--api-url <url>] [--prefix <dir>] [--json]",
			Flags: []FlagSpec{
				{Name: "--check", Description: "Check release freshness without mutating disk (default)."},
				{Name: "--prompt", Description: "Prompt interactively [y/N] on TTY when an update is available (silent in CI/--json)."},
				{Name: "--apply", Description: "Download, verify SHA-256 against SHA256SUMS, and atomically upgrade."},
				{Name: "--force-check", Description: "Bypass the 24h local TTL cache."},
				{Name: "--api-url", Description: "Override GitHub Releases latest API endpoint (testing/mirrors)."},
				{Name: "--prefix", Description: "Target installation prefix (default: ~/.local)."},
				{Name: "--json", Description: "Emit machine-readable single-object JSON output."},
			},
			run: runUpdate,
		},
		{
			Name:    "adopter",
			Summary: "Inspect zero-DB sovereign adopter ledger, local adopter config, and optional GitHub Releases download telemetry.",
			Usage:   "galdra adopter [--ledger <path>] [--config <path>] [--online] [--api-url <url>] [--json]",
			Flags: []FlagSpec{
				{Name: "--ledger", Description: "Path to adopters.jsonl ledger file."},
				{Name: "--config", Description: "Path to local adopter JSON config file."},
				{Name: "--online", Description: "Fetch release download count from GitHub Releases API."},
				{Name: "--api-url", Description: "Override GitHub Releases API URL."},
				{Name: "--json", Description: "Emit machine-readable single-object JSON output."},
			},
			run: runAdopter,
		},
		{
			Name:         "hook",
			Summary:      "Execute native Go harness hooks, security-surface Syncthing sync, and fail-closed hook doctor verification.",
			Usage:        "galdra hook <pre-invocation|stop|sec-surfaces|doctor|install> [flags]",
			RequiresArgs: true,
			Subcommands: []Command{
				{
					Name:    "pre-invocation",
					Summary: "Process harness PreInvocation JSON from stdin and emit camelCase protojson decision on stdout.",
					Usage:   "galdra hook pre-invocation",
					run:     runHookPreInvocation,
				},
				{
					Name:    "stop",
					Summary: "Audit harness Stop transcript from stdin against all 6 PR review invariants.",
					Usage:   "galdra hook stop",
					run:     runHookStop,
				},
				{
					Name:    "sec-surfaces",
					Summary: "Inventory DeltaSigma security surfaces, verify .gitignore + Syncthing .stignore safety, and optionally update security-surfaces.md.",
					Usage:   "galdra hook sec-surfaces [--update] [--json]",
					Flags: []FlagSpec{
						{Name: "--update", Description: "Atomically update local quarantined security-surfaces.md."},
						{Name: "--json", Description: "Emit machine-readable single-object JSON output."},
					},
					run: runHookSecSurfaces,
				},
				{
					Name:    "doctor",
					Summary: "Programmatically verify installed hooks.json (Antigravity/Claude), executable bits, manifest.sha256, and live dry-run probe.",
					Usage:   "galdra hook doctor [--client <name>] [--hooks-file <path>] [--manifest <path>] [--json]",
					Flags: []FlagSpec{
						{Name: "--client", Description: "Expected harness client hint (default: antigravity)."},
						{Name: "--hooks-file", Description: "Path to hooks.json file to verify."},
						{Name: "--manifest", Description: "Path to manifest.sha256 for SHA-256 verification."},
						{Name: "--json", Description: "Emit machine-readable single-object JSON output."},
					},
					run: runHookDoctor,
				},
				{
					Name:    "install",
					Summary: "Non-destructively upsert galdra-pr-review into <dir>/hooks.json (preserving sibling hooks) and verify with hook doctor.",
					Usage:   "galdra hook install --target <dir> [--bin <path>] [--json]",
					Flags: []FlagSpec{
						{Name: "--target", Description: "Directory containing hooks.json to upsert atomically."},
						{Name: "--bin", Description: "Path to galdra binary written into hooks.json (default: current executable)."},
						{Name: "--json", Description: "Emit machine-readable single-object JSON output."},
					},
					run: runHookInstall,
				},
			},
			run: runHook,
		},
	}
}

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
