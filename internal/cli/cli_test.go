package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/brontesiastudio/galdra/internal/diag"
)

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) {
	return 0, errors.New("simulated write failure")
}

func TestVersionOutputs(t *testing.T) {
	// JSON mode
	var jbuf bytes.Buffer
	if err := Run([]string{"version", "--json"}, &jbuf); err != nil {
		t.Fatalf("Run(version --json) failed: %v", err)
	}
	if bytes.Count(jbuf.Bytes(), []byte("\n")) != 1 {
		t.Fatalf("expected single-line JSON, got %q", jbuf.String())
	}
	var got struct {
		OK        bool   `json:"ok"`
		Name      string `json:"name"`
		Version   string `json:"version"`
		Commit    string `json:"commit"`
		BuildDate string `json:"build_date"`
	}
	if err := json.Unmarshal(bytes.TrimSpace(jbuf.Bytes()), &got); err != nil {
		t.Fatalf("unmarshal version JSON: %v", err)
	}
	if !got.OK || got.Name != "galdra" || got.Version != Version || got.Commit != Commit || got.BuildDate != BuildDate {
		t.Fatalf("unexpected version payload: %+v", got)
	}

	// Leading --json mode
	var lbuf bytes.Buffer
	if err := Run([]string{"--json", "version"}, &lbuf); err != nil {
		t.Fatalf("Run(--json version) failed: %v", err)
	}
	if lbuf.String() != jbuf.String() {
		t.Fatalf("leading --json output differed: got %q, want %q", lbuf.String(), jbuf.String())
	}

	// Human mode
	var hbuf bytes.Buffer
	if err := Run([]string{"version"}, &hbuf); err != nil {
		t.Fatalf("Run(version) failed: %v", err)
	}
	out := hbuf.String()
	for _, want := range []string{"galdra", Version, Commit, BuildDate} {
		if !strings.Contains(out, want) {
			t.Fatalf("human version output %q missing %q", out, want)
		}
	}
}

func TestHelpDispatchParityAndTopic(t *testing.T) {
	var helpBuf bytes.Buffer
	if err := Run([]string{"help", "--json"}, &helpBuf); err != nil {
		t.Fatalf("Run(help --json) failed: %v", err)
	}

	var parsed struct {
		OK       bool      `json:"ok"`
		Name     string    `json:"name"`
		Version  string    `json:"version"`
		Commands []Command `json:"commands"`
	}
	if err := json.Unmarshal(bytes.TrimSpace(helpBuf.Bytes()), &parsed); err != nil {
		t.Fatalf("unmarshal help JSON: %v", err)
	}
	if !parsed.OK || parsed.Name != AppName || parsed.Version != Version {
		t.Fatalf("unexpected help envelope: %+v", parsed)
	}

	registry := Commands()
	if len(parsed.Commands) != len(registry) {
		t.Fatalf("help listed %d commands, registry has %d", len(parsed.Commands), len(registry))
	}

	listed := make(map[string]bool, len(parsed.Commands))
	for _, c := range parsed.Commands {
		if c.Name == "" || c.Summary == "" || c.Usage == "" {
			t.Fatalf("incomplete command spec in help output: %+v", c)
		}
		if listed[c.Name] {
			t.Fatalf("duplicate command in help output: %q", c.Name)
		}
		listed[c.Name] = true

		// Zero-arg read-only verbs must dispatch cleanly in --json mode; arg-requiring verbs
		// must fail closed with err_missing_required_arg (never err_unknown_command).
		if c.Name != "ci" && c.Name != "cd" {
			var cmdBuf bytes.Buffer
			err := Run([]string{c.Name, "--json"}, &cmdBuf)
			if c.RequiresArgs {
				if err == nil {
					t.Fatalf("arg-requiring command %q succeeded without args", c.Name)
				}
				derr := diag.FromError(c.Name, err)
				if derr.Reason != diag.ReasonMissingRequiredArg {
					t.Fatalf("arg-requiring command %q returned reason %q, want %q", c.Name, derr.Reason, diag.ReasonMissingRequiredArg)
				}
			} else {
				if err != nil {
					t.Fatalf("command %q listed in help failed dispatch: %v", c.Name, err)
				}
				var obj map[string]any
				if uerr := json.Unmarshal(bytes.TrimSpace(cmdBuf.Bytes()), &obj); uerr != nil {
					t.Fatalf("command %q --json did not emit valid JSON: %v", c.Name, uerr)
				}
			}
		}

		// Every command must also resolve as a help topic.
		var topicBuf bytes.Buffer
		if err := Run([]string{"help", c.Name, "--json"}, &topicBuf); err != nil {
			t.Fatalf("help %s --json failed: %v", c.Name, err)
		}
		var topicParsed struct {
			OK      bool    `json:"ok"`
			Command Command `json:"command"`
		}
		if err := json.Unmarshal(bytes.TrimSpace(topicBuf.Bytes()), &topicParsed); err != nil {
			t.Fatalf("unmarshal help topic JSON: %v", err)
		}
		if !topicParsed.OK || topicParsed.Command.Name != c.Name {
			t.Fatalf("unexpected help topic response for %q: %+v", c.Name, topicParsed)
		}
	}

	for _, reg := range registry {
		if !listed[reg.Name] {
			t.Fatalf("registered command %q missing from help --json output", reg.Name)
		}
	}

	// Human help output must also list every registered command.
	var humanHelp bytes.Buffer
	if err := Run([]string{"help"}, &humanHelp); err != nil {
		t.Fatalf("Run(help) failed: %v", err)
	}
	for _, reg := range registry {
		if !strings.Contains(humanHelp.String(), reg.Name) {
			t.Fatalf("human help output missing command %q: %q", reg.Name, humanHelp.String())
		}
	}
}

func TestExitCodeTriadAndStreamPurity(t *testing.T) {
	// Exit 0
	var okBuf bytes.Buffer
	if err := Run([]string{"version", "--json"}, &okBuf); diag.ExitCodeOf(err) != diag.ExitOK {
		t.Fatalf("expected ExitOK (0), got %d (%v)", diag.ExitCodeOf(err), err)
	}

	// Exit 1: I/O write failure
	if err := Run([]string{"version", "--json"}, failingWriter{}); err == nil {
		t.Fatal("expected runtime error on failing writer, got nil")
	} else {
		derr := diag.FromError("version", err)
		if derr.ExitCode() != diag.ExitRuntime || derr.OK != false || derr.Reason != diag.ReasonIO || !diag.IsValidReason(derr.Reason) {
			t.Fatalf("unexpected runtime error: %+v", derr)
		}
	}

	// Exit 2: contract violations with zero stdout bytes
	cases := []struct {
		name        string
		args        []string
		wantReason  string
		wantCommand string
	}{
		{name: "missing command", args: nil, wantReason: diag.ReasonMissingRequiredArg, wantCommand: ""},
		{name: "unknown top-level flag", args: []string{"--bogus"}, wantReason: diag.ReasonInvalidFlag, wantCommand: ""},
		{name: "unknown command", args: []string{"nonexistent"}, wantReason: diag.ReasonUnknownCommand, wantCommand: "nonexistent"},
		{name: "unknown help topic", args: []string{"help", "nonexistent"}, wantReason: diag.ReasonUnknownCommand, wantCommand: "help"},
		{name: "unknown help flag", args: []string{"help", "--bogus"}, wantReason: diag.ReasonInvalidFlag, wantCommand: "help"},
		{name: "extra help arg", args: []string{"help", "version", "extra"}, wantReason: diag.ReasonUnexpectedArg, wantCommand: "help"},
		{name: "unknown version flag", args: []string{"version", "--bogus"}, wantReason: diag.ReasonInvalidFlag, wantCommand: "version"},
		{name: "extra version arg", args: []string{"version", "extra"}, wantReason: diag.ReasonUnexpectedArg, wantCommand: "version"},
		{name: "missing dag subcommand", args: []string{"dag"}, wantReason: diag.ReasonMissingRequiredArg, wantCommand: "dag"},
		{name: "unknown dag subcommand", args: []string{"dag", "bogus"}, wantReason: diag.ReasonUnknownCommand, wantCommand: "dag bogus"},
		{name: "dag check conflicting flags", args: []string{"dag", "check", "--staged", "--base", "main"}, wantReason: diag.ReasonInvalidFlag, wantCommand: "dag check"},
		{name: "dag graph invalid format", args: []string{"dag", "graph", "--format", "bogus"}, wantReason: diag.ReasonInvalidFlag, wantCommand: "dag graph"},
		{name: "missing pr subcommand", args: []string{"pr"}, wantReason: diag.ReasonMissingRequiredArg, wantCommand: "pr"},
		{name: "unknown pr subcommand", args: []string{"pr", "bogus"}, wantReason: diag.ReasonUnknownCommand, wantCommand: "pr bogus"},
		{name: "pr preview conflicting flags", args: []string{"pr", "preview", "--staged", "--base", "main"}, wantReason: diag.ReasonInvalidFlag, wantCommand: "pr preview"},
		{name: "pr preview invalid format", args: []string{"pr", "preview", "--format", "bogus"}, wantReason: diag.ReasonInvalidFlag, wantCommand: "pr preview"},
		{name: "audit missing dir", args: []string{"audit"}, wantReason: diag.ReasonMissingRequiredArg, wantCommand: "audit"},
		{name: "audit invalid mode", args: []string{"audit", ".", "--mode", "bogus"}, wantReason: diag.ReasonInvalidFlag, wantCommand: "audit"},
		{name: "cd rejects --skip", args: []string{"cd", "--skip", "docker"}, wantReason: diag.ReasonInvalidFlag, wantCommand: "cd"},
		{name: "cd rejects --proceed-anyway", args: []string{"cd", "--proceed-anyway"}, wantReason: diag.ReasonInvalidFlag, wantCommand: "cd"},
		{name: "ci invalid flag", args: []string{"ci", "--bogus"}, wantReason: diag.ReasonInvalidFlag, wantCommand: "ci"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var stdout bytes.Buffer
			err := Run(tc.args, &stdout)
			if err == nil {
				t.Fatalf("expected error for %v, got nil", tc.args)
			}
			if stdout.Len() != 0 {
				t.Fatalf("contract error leaked %d bytes to stdout: %q", stdout.Len(), stdout.String())
			}
			derr := diag.FromError(tc.wantCommand, err)
			if derr.ExitCode() != diag.ExitContract {
				t.Fatalf("got exit code %d, want %d", derr.ExitCode(), diag.ExitContract)
			}
			if derr.OK != false {
				t.Fatalf("expected ok=false, got %+v", derr)
			}
			if derr.Command != tc.wantCommand {
				t.Fatalf("got command %q, want %q", derr.Command, tc.wantCommand)
			}
			if derr.Reason != tc.wantReason {
				t.Fatalf("got reason %q, want %q", derr.Reason, tc.wantReason)
			}
			if !diag.IsValidReason(derr.Reason) {
				t.Fatalf("reason %q is not a valid err_* snake_case reason", derr.Reason)
			}
		})
	}
}

func TestUniversalHelpFlagsExitZero(t *testing.T) {
	for _, args := range [][]string{{"-h"}, {"--help"}, {"-h", "--json"}, {"--json", "--help"}} {
		var buf bytes.Buffer
		if err := Run(args, &buf); err != nil {
			t.Fatalf("Run(%v) returned error: %v", args, err)
		}
		if buf.Len() == 0 {
			t.Fatalf("Run(%v) emitted empty output", args)
		}
	}
	for _, cmd := range Commands() {
		targets := [][]string{{cmd.Name}}
		for _, sub := range cmd.Subcommands {
			targets = append(targets, []string{cmd.Name, sub.Name})
		}
		for _, path := range targets {
			for _, suffix := range [][]string{{"-h"}, {"--help"}, {"-h", "--json"}, {"--help", "--json"}} {
				args := append(append([]string{}, path...), suffix...)
				var buf bytes.Buffer
				if err := Run(args, &buf); err != nil {
					t.Fatalf("Run(%v) failed: %v", args, err)
				}
				if strings.Contains(strings.Join(suffix, " "), "--json") {
					var p struct {
						OK      bool    `json:"ok"`
						Command Command `json:"command"`
					}
					if err := json.Unmarshal(bytes.TrimSpace(buf.Bytes()), &p); err != nil || !p.OK || p.Command.Name != path[len(path)-1] {
						t.Fatalf("Run(%v) unexpected JSON help: %q (%v)", args, buf.String(), err)
					}
				} else if !strings.Contains(buf.String(), path[len(path)-1]) {
					t.Fatalf("Run(%v) human help missing command name: %q", args, buf.String())
				}
			}
		}
	}
}

func TestPRReviewFlagsAndContractHints(t *testing.T) {
	cases := []struct {
		args       []string
		wantReason string
	}{
		{args: nil, wantReason: diag.ReasonMissingRequiredArg},
		{args: []string{"--bogus"}, wantReason: diag.ReasonInvalidFlag},
		{args: []string{"nonexistent"}, wantReason: diag.ReasonUnknownCommand},
		{args: []string{"pr", "review", "--bogus"}, wantReason: diag.ReasonInvalidFlag},
		{args: []string{"pr", "review", "--pr", "abc"}, wantReason: diag.ReasonInvalidFlag},
		{args: []string{"pr", "review", "--base"}, wantReason: diag.ReasonMissingRequiredArg},
		{args: []string{"pr", "review", "extra"}, wantReason: diag.ReasonUnexpectedArg},
		{args: []string{"pr", "review", "--leaf-literal-max", "0"}, wantReason: diag.ReasonInvalidFlag},
		{args: []string{"pr", "review", "--leaf-literal-max=abc"}, wantReason: diag.ReasonInvalidFlag},
		{args: []string{"pr", "review", "--color", "neon"}, wantReason: diag.ReasonInvalidFlag},
		{args: []string{"pr", "review", "--layout", "grid"}, wantReason: diag.ReasonInvalidFlag},
		{args: []string{"pr", "review", "--leaf-mode", "none"}, wantReason: diag.ReasonInvalidFlag},
	}
	for _, tc := range cases {
		var stdout bytes.Buffer
		err := Run(tc.args, &stdout)
		if err == nil || stdout.Len() != 0 {
			t.Fatalf("Run(%v) want contract error with 0 stdout bytes, got err=%v stdout=%q", tc.args, err, stdout.String())
		}
		derr := diag.FromError("", err)
		if derr.Reason != tc.wantReason || strings.TrimSpace(derr.Hint) == "" {
			t.Fatalf("Run(%v) reason=%q hint=%q, want reason=%q + non-empty hint", tc.args, derr.Reason, derr.Hint, tc.wantReason)
		}
	}
}

func TestCommandToDocsAndSkillsSync(t *testing.T) {
	repoRoot := filepath.Join("..", "..")
	specPath := filepath.Join(repoRoot, "docs", "spec-graph", "cli-and-errors.md")
	specBytes, err := os.ReadFile(specPath)
	if err != nil {
		t.Fatalf("read %s: %v", specPath, err)
	}
	specText := string(specBytes)
	for _, cmd := range Commands() {
		wantTop := "galdra " + cmd.Name
		if !strings.Contains(specText, wantTop) {
			t.Errorf("undocumented command %q missing from %s", wantTop, specPath)
		}
		for _, sub := range cmd.Subcommands {
			wantSub := "galdra " + cmd.Name + " " + sub.Name
			if !strings.Contains(specText, wantSub) {
				t.Errorf("undocumented subcommand %q missing from %s", wantSub, specPath)
			}
		}
	}

	skillsDir := filepath.Join(repoRoot, "skills")
	checked := 0
	err = filepath.WalkDir(skillsDir, func(path string, d fs.DirEntry, werr error) error {
		if werr != nil || d.IsDir() || d.Name() != "SKILL.md" {
			return werr
		}
		raw, rerr := os.ReadFile(path)
		if rerr != nil {
			return rerr
		}
		inBlock := false
		for _, line := range strings.Split(string(raw), "\n") {
			trimmed := strings.TrimSpace(line)
			if trimmed == "galdra_primitives:" {
				inBlock = true
				continue
			}
			if !inBlock {
				continue
			}
			if !strings.HasPrefix(line, "  -") && !strings.HasPrefix(line, "\t-") {
				inBlock = false
				continue
			}
			item := strings.Trim(strings.TrimSpace(strings.TrimPrefix(trimmed, "-")), `"'`)
			fields := strings.Fields(item)
			if len(fields) < 2 || fields[0] != AppName {
				t.Errorf("%s: invalid galdra_primitives entry %q", path, item)
				continue
			}
			checked++
			cmd, ok := findCommand(fields[1])
			if !ok {
				t.Errorf("%s: dead primitive %q (command %q not registered)", path, item, fields[1])
				continue
			}
			if len(cmd.Subcommands) > 0 {
				if len(fields) < 3 {
					t.Errorf("%s: incomplete subcommand primitive %q", path, item)
					continue
				}
				if _, sok := findSubcommand(cmd, fields[2]); !sok {
					t.Errorf("%s: dead subcommand primitive %q", path, item)
				}
			}
		}
		return nil
	})
	if err != nil || checked == 0 {
		t.Fatalf("walk skills err=%v checked=%d", err, checked)
	}
}

func TestWave30CommandsHelpDispatchAndContracts(t *testing.T) {
	helpPaths := [][]string{
		{"pr", "short"},
		{"pr", "scoreboard"},
		{"adopter"},
		{"hook"},
		{"hook", "pre-invocation"},
		{"hook", "stop"},
		{"hook", "sec-surfaces"},
		{"dag", "prune"},
		{"hook", "doctor"},
		{"hook", "install"},
	}
	for _, path := range helpPaths {
		for _, suffix := range [][]string{{"--help"}, {"--help", "--json"}} {
			args := append(append([]string(nil), path...), suffix...)
			var buf bytes.Buffer
			if err := Run(args, &buf); err != nil {
				t.Fatalf("Run(%v) unexpected error: %v", args, err)
			}
			if strings.Contains(strings.Join(suffix, " "), "--json") {
				var p struct {
					OK      bool    `json:"ok"`
					Command Command `json:"command"`
				}
				if err := json.Unmarshal(bytes.TrimSpace(buf.Bytes()), &p); err != nil || !p.OK || p.Command.Name != path[len(path)-1] {
					t.Fatalf("Run(%v) unexpected JSON help: %q (%v)", args, buf.String(), err)
				}
			} else if !strings.Contains(buf.String(), path[len(path)-1]) {
				t.Fatalf("Run(%v) human help missing command name: %q", args, buf.String())
			}
		}
	}

	cases := []struct {
		args       []string
		wantReason string
	}{
		{args: []string{"pr", "short", "--bogus"}, wantReason: diag.ReasonInvalidFlag},
		{args: []string{"pr", "short", "--pr", "notanumber"}, wantReason: diag.ReasonInvalidFlag},
		{args: []string{"pr", "short", "--base"}, wantReason: diag.ReasonMissingRequiredArg},
		{args: []string{"pr", "short", "extra"}, wantReason: diag.ReasonUnexpectedArg},
		{args: []string{"pr", "scoreboard", "--bogus"}, wantReason: diag.ReasonInvalidFlag},
		{args: []string{"pr", "scoreboard", "--sync-pendences"}, wantReason: diag.ReasonMissingRequiredArg},
		{args: []string{"pr", "scoreboard", "extra"}, wantReason: diag.ReasonUnexpectedArg},
		{args: []string{"adopter", "--bogus"}, wantReason: diag.ReasonInvalidFlag},
		{args: []string{"adopter", "--ledger"}, wantReason: diag.ReasonMissingRequiredArg},
		{args: []string{"adopter", "extra"}, wantReason: diag.ReasonUnexpectedArg},
		{args: []string{"hook"}, wantReason: diag.ReasonMissingRequiredArg},
		{args: []string{"hook", "--bogus"}, wantReason: diag.ReasonInvalidFlag},
		{args: []string{"hook", "nonexistent"}, wantReason: diag.ReasonUnknownCommand},
		{args: []string{"hook", "pre-invocation", "extra"}, wantReason: diag.ReasonUnexpectedArg},
		{args: []string{"hook", "stop", "extra"}, wantReason: diag.ReasonUnexpectedArg},
		{args: []string{"hook", "sec-surfaces", "--bogus"}, wantReason: diag.ReasonInvalidFlag},
		{args: []string{"hook", "sec-surfaces", "extra"}, wantReason: diag.ReasonUnexpectedArg},
		{args: []string{"hook", "doctor", "--bogus"}, wantReason: diag.ReasonInvalidFlag},
		{args: []string{"hook", "doctor", "--hooks-file"}, wantReason: diag.ReasonMissingRequiredArg},
		{args: []string{"dag", "prune"}, wantReason: diag.ReasonMissingRequiredArg},
		{args: []string{"dag", "prune", "--bogus"}, wantReason: diag.ReasonInvalidFlag},
		{args: []string{"hook", "doctor", "extra"}, wantReason: diag.ReasonUnexpectedArg},
		{args: []string{"hook", "install"}, wantReason: diag.ReasonMissingRequiredArg},
		{args: []string{"hook", "install", "--bogus"}, wantReason: diag.ReasonInvalidFlag},
	}
	for _, tc := range cases {
		var stdout bytes.Buffer
		err := Run(tc.args, &stdout)
		if err == nil || stdout.Len() != 0 {
			t.Fatalf("Run(%v) want contract error with 0 stdout bytes, got err=%v stdout=%q", tc.args, err, stdout.String())
		}
		if code := diag.ExitCodeOf(err); code != diag.ExitContract {
			t.Fatalf("Run(%v) exit code = %d, want %d", tc.args, code, diag.ExitContract)
		}
		derr := diag.FromError("", err)
		if derr.Reason != tc.wantReason || strings.TrimSpace(derr.Hint) == "" {
			t.Fatalf("Run(%v) reason=%q hint=%q, want reason=%q + non-empty hint", tc.args, derr.Reason, derr.Hint, tc.wantReason)
		}
	}

	var doctorBuf bytes.Buffer
	missingPath := filepath.Join(t.TempDir(), "missing-hooks.json")
	if err := Run([]string{"hook", "doctor", "--hooks-file", missingPath, "--json"}, &doctorBuf); err == nil || diag.ExitCodeOf(err) != diag.ExitContract || doctorBuf.Len() != 0 {
		t.Fatalf("hook doctor on missing file must fail closed (exit 2, 0 stdout), got err=%v code=%d stdout=%q", err, diag.ExitCodeOf(err), doctorBuf.String())
	}
}
