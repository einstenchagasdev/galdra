package cli

import (
	"io"

	"github.com/brontesiastudio/galdra/internal/guard"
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
			Usage:        "galdra init (<rec|hrc|eng|full> <enterprise>/<project> | --sovereign-keys [--dir <repo>]) [--dry-run] [--json]",
			RequiresArgs: true,
			Flags: []FlagSpec{
				{Name: "--sovereign-keys", Description: "Interactively provision mode-0600 gitignored .galdra/sovereign-keys.local with zero public defaults."},
				{Name: "--dir", Description: "Target repository root for --sovereign-keys (defaults to current working directory)."},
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
			Usage:        "galdra hook <pre-invocation|pre-tool-use|stop|sec-surfaces|doctor|install> [flags]",
			RequiresArgs: true,
			Subcommands: []Command{
				{
					Name:    "pre-invocation",
					Summary: "Process harness PreInvocation JSON from stdin and emit camelCase protojson decision on stdout.",
					Usage:   "galdra hook pre-invocation",
					run:     runHookPreInvocation,
				},
				{
					Name:    "pre-tool-use",
					Summary: "Enforce fail-closed two-boundary sovereign authorization on PreToolUse JSON from stdin.",
					Usage:   "galdra hook pre-tool-use",
					run:     runHookPreToolUse,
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
