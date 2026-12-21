package main

import (
	"io"
	"os"
	"strings"

	"github.com/brontesiastudio/galdra/internal/cli"
	"github.com/brontesiastudio/galdra/internal/diag"
)

// Optional -ldflags injection targets forwarded to internal/cli.
var (
	version   string
	commit    string
	buildDate string
)

func applyBuildMetadata() {
	if version != "" {
		cli.Version = version
	}
	if commit != "" {
		cli.Commit = commit
	}
	if buildDate != "" {
		cli.BuildDate = buildDate
	}
}

func commandHint(args []string) string {
	for _, arg := range args {
		if !strings.HasPrefix(arg, "-") {
			return arg
		}
	}
	return ""
}

func run(args []string, stdout, stderr io.Writer) int {
	applyBuildMetadata()
	err := cli.Run(args, stdout)
	if err == nil {
		return diag.ExitOK
	}
	derr := diag.FromError(commandHint(args), err)
	if payload, merr := derr.MarshalJSONLine(); merr == nil && stderr != nil {
		_, _ = stderr.Write(payload)
	}
	return derr.ExitCode()
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}
