package builtin

import "embed"

// Scripts holds the embedded canonical .galdra scripts.
//
//go:embed *.galdra
var Scripts embed.FS
