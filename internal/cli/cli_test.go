package cli

import (
	"bytes"
	"encoding/json"
	"errors"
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
