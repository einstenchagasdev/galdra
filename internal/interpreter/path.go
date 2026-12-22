package interpreter

import (
	"path"
	"strings"
)

// NormalizeTargetPath converts "/" or "\" separated input into a clean relative
// slash path. Pure: no disk I/O. Rejects empty, "." and ".." segments.
func NormalizeTargetPath(raw string) (string, error) {
	s := strings.ReplaceAll(strings.TrimSpace(raw), `\`, "/")
	s = strings.Trim(s, "/")
	if s == "" || s == "." {
		return "", &CompileError{Reason: ErrSyntaxInvalid, Message: "path must not be empty"}
	}
	for _, seg := range strings.Split(s, "/") {
		if seg == "" || seg == "." || seg == ".." {
			return "", &CompileError{Reason: ErrSyntaxInvalid, Message: "invalid path segment in " + raw}
		}
	}
	return path.Clean(s), nil
}
