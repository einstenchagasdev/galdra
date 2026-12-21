package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/brontesiastudio/galdra/internal/diag"
)

type errWriter struct{}

func (errWriter) Write([]byte) (int, error) {
	return 0, errors.New("write error")
}

func TestRunExitCodesAndEnvelope(t *testing.T) {
	t.Run("exit 0 on version --json", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := run([]string{"version", "--json"}, &stdout, &stderr)
		if code != diag.ExitOK {
			t.Fatalf("got code %d, want %d (stderr=%q)", code, diag.ExitOK, stderr.String())
		}
		if stderr.Len() != 0 {
			t.Fatalf("expected empty stderr, got %q", stderr.String())
		}
		var payload map[string]any
		if err := json.Unmarshal(bytes.TrimSpace(stdout.Bytes()), &payload); err != nil {
			t.Fatalf("invalid stdout JSON: %v", err)
		}
		if payload["ok"] != true || payload["name"] != "galdra" || payload["version"] != "0.0.0" || payload["commit"] != "dev" || payload["build_date"] != "unknown" {
			t.Fatalf("unexpected payload: %+v", payload)
		}
	})

	t.Run("exit 0 on help version --json", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := run([]string{"help", "version", "--json"}, &stdout, &stderr)
		if code != diag.ExitOK {
			t.Fatalf("got code %d, want %d (stderr=%q)", code, diag.ExitOK, stderr.String())
		}
		if stderr.Len() != 0 {
			t.Fatalf("expected empty stderr, got %q", stderr.String())
		}
		var payload struct {
			OK      bool `json:"ok"`
			Command struct {
				Name string `json:"name"`
			} `json:"command"`
		}
		if err := json.Unmarshal(bytes.TrimSpace(stdout.Bytes()), &payload); err != nil {
			t.Fatalf("invalid stdout JSON: %v", err)
		}
		if !payload.OK || payload.Command.Name != "version" {
			t.Fatalf("unexpected help topic payload: %+v", payload)
		}
	})

	t.Run("exit 1 on write failure", func(t *testing.T) {
		var stderr bytes.Buffer
		code := run([]string{"version", "--json"}, errWriter{}, &stderr)
		if code != diag.ExitRuntime {
			t.Fatalf("got code %d, want %d", code, diag.ExitRuntime)
		}
		var env map[string]any
		if err := json.Unmarshal(bytes.TrimSpace(stderr.Bytes()), &env); err != nil {
			t.Fatalf("invalid stderr JSON: %v (raw=%q)", err, stderr.String())
		}
		if env["ok"] != false || env["command"] != "version" || env["reason"] != diag.ReasonIO || env["message"] == "" {
			t.Fatalf("unexpected stderr envelope: %+v", env)
		}
	})

	t.Run("exit 2 on unknown command", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := run([]string{"bogus"}, &stdout, &stderr)
		if code != diag.ExitContract {
			t.Fatalf("got code %d, want %d", code, diag.ExitContract)
		}
		if stdout.Len() != 0 {
			t.Fatalf("expected zero stdout bytes, got %q", stdout.String())
		}
		var env map[string]any
		if err := json.Unmarshal(bytes.TrimSpace(stderr.Bytes()), &env); err != nil {
			t.Fatalf("invalid stderr JSON: %v (raw=%q)", err, stderr.String())
		}
		if env["ok"] != false || env["command"] != "bogus" || env["reason"] != diag.ReasonUnknownCommand || env["message"] == "" {
			t.Fatalf("unexpected stderr envelope: %+v", env)
		}
	})

	t.Run("exit 2 on invalid flag", func(t *testing.T) {
		var stdout, stderr bytes.Buffer
		code := run([]string{"version", "--unknown"}, &stdout, &stderr)
		if code != diag.ExitContract {
			t.Fatalf("got code %d, want %d", code, diag.ExitContract)
		}
		if stdout.Len() != 0 {
			t.Fatalf("expected zero stdout bytes, got %q", stdout.String())
		}
		var env map[string]any
		if err := json.Unmarshal(bytes.TrimSpace(stderr.Bytes()), &env); err != nil {
			t.Fatalf("invalid stderr JSON: %v (raw=%q)", err, stderr.String())
		}
		if env["ok"] != false || env["command"] != "version" || env["reason"] != diag.ReasonInvalidFlag {
			t.Fatalf("unexpected stderr envelope: %+v", env)
		}
	})
}

func TestBinarySubprocessExitTriad(t *testing.T) {
	binPath := filepath.Join(t.TempDir(), "galdra")
	build := exec.Command("go", "build", "-o", binPath, ".")
	build.Env = append(os.Environ(), "CGO_ENABLED=0")
	if out, err := build.CombinedOutput(); err != nil {
		t.Fatalf("go build failed: %v\n%s", err, string(out))
	}

	// Exit 0: version --json
	cmd0 := exec.Command(binPath, "version", "--json")
	var stdout0, stderr0 bytes.Buffer
	cmd0.Stdout = &stdout0
	cmd0.Stderr = &stderr0
	if err := cmd0.Run(); err != nil {
		t.Fatalf("galdra version --json failed: %v (stderr=%q)", err, stderr0.String())
	}
	if stderr0.Len() != 0 {
		t.Fatalf("expected empty stderr on exit 0, got %q", stderr0.String())
	}
	var ver map[string]any
	if err := json.Unmarshal(bytes.TrimSpace(stdout0.Bytes()), &ver); err != nil {
		t.Fatalf("unmarshal version JSON: %v", err)
	}
	if ver["ok"] != true || ver["version"] != "0.0.0" || ver["commit"] != "dev" || ver["build_date"] != "unknown" {
		t.Fatalf("unexpected version output: %+v", ver)
	}

	// Exit 0: help --json and help version --json
	for _, argv := range [][]string{{"help", "--json"}, {"help", "version", "--json"}} {
		cmdH := exec.Command(binPath, argv...)
		outH, errH := cmdH.Output()
		if errH != nil {
			t.Fatalf("galdra %v failed: %v", argv, errH)
		}
		var obj map[string]any
		if err := json.Unmarshal(bytes.TrimSpace(outH), &obj); err != nil {
			t.Fatalf("galdra %v invalid JSON: %v", argv, err)
		}
		if obj["ok"] != true {
			t.Fatalf("galdra %v expected ok=true, got %+v", argv, obj)
		}
	}

	// Exit 2: unknown command (zero stdout, JSON stderr with err_unknown_command)
	cmd2 := exec.Command(binPath, "does-not-exist")
	var stdout2, stderr2 bytes.Buffer
	cmd2.Stdout = &stdout2
	cmd2.Stderr = &stderr2
	err2 := cmd2.Run()
	var exitErr2 *exec.ExitError
	if !errors.As(err2, &exitErr2) || exitErr2.ExitCode() != diag.ExitContract {
		t.Fatalf("expected exit code %d, got err=%v", diag.ExitContract, err2)
	}
	if stdout2.Len() != 0 {
		t.Fatalf("expected zero stdout bytes on exit 2, got %q", stdout2.String())
	}
	var env2 map[string]any
	if err := json.Unmarshal(bytes.TrimSpace(stderr2.Bytes()), &env2); err != nil {
		t.Fatalf("invalid JSON on stderr: %v (raw=%q)", err, stderr2.String())
	}
	if env2["ok"] != false || env2["command"] != "does-not-exist" || env2["reason"] != diag.ReasonUnknownCommand || env2["message"] == "" {
		t.Fatalf("unexpected exit 2 stderr envelope: %+v", env2)
	}

	// Exit 1 via /dev/full when available on Linux
	if full, err := os.OpenFile("/dev/full", os.O_WRONLY, 0); err == nil {
		defer full.Close()
		cmd1 := exec.Command(binPath, "version", "--json")
		cmd1.Stdout = full
		var stderr1 bytes.Buffer
		cmd1.Stderr = &stderr1
		err1 := cmd1.Run()
		var exitErr1 *exec.ExitError
		if !errors.As(err1, &exitErr1) || exitErr1.ExitCode() != diag.ExitRuntime {
			t.Fatalf("expected exit code %d with /dev/full stdout, got err=%v", diag.ExitRuntime, err1)
		}
		var env1 map[string]any
		if err := json.Unmarshal(bytes.TrimSpace(stderr1.Bytes()), &env1); err != nil {
			t.Fatalf("invalid JSON on stderr for exit 1: %v (raw=%q)", err, stderr1.String())
		}
		if env1["ok"] != false || env1["command"] != "version" || env1["reason"] != diag.ReasonIO {
			t.Fatalf("unexpected exit 1 stderr envelope: %+v", env1)
		}
	}
}
