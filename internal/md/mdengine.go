package md

import (
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/brontesiastudio/galdra/internal/gh"
)

func extract(doc, prefix, id string) (string, bool) {
	st, en := "<!-- "+prefix+":"+id+":start -->\n", "<!-- "+prefix+":"+id+":end -->\n"
	i := strings.Index(doc, st)
	if i < 0 {
		return "", false
	}
	j := strings.Index(doc[i:], en)
	if j < 0 {
		return "", false
	}
	return doc[i : i+j+len(en)], true
}

// UpsertSection atomically inserts/replaces the sentinel block `id` in the file at path,
// keeping blocks in `order`. Unreadable files fail closed (err_io).
func UpsertSection(path, header, prefix string, order []string, id, rendered string) error {
	old, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return &gh.Error{Reason: "err_io", Message: err.Error()}
	}
	doc := string(old)
	blocks := map[string]string{}
	for _, o := range order {
		if b, ok := extract(doc, prefix, o); ok {
			blocks[o] = b
		}
	}
	blocks[id] = rendered
	// Strip known sentinel blocks; keep the text before the first one (preamble)
	// and any non-whitespace text left over (tail notes).
	preamble, rest, first := "", doc, -1
	for _, o := range order {
		if b, ok := extract(doc, prefix, o); ok {
			if i := strings.Index(doc, b); first < 0 || i < first {
				first = i
			}
			rest = strings.Replace(rest, b, "", 1)
		}
	}
	if first >= 0 {
		preamble = doc[:first]
		rest = strings.Replace(rest, preamble, "", 1)
	} else {
		preamble, rest = doc, ""
	}
	var out strings.Builder
	if strings.TrimSpace(preamble) != "" {
		out.WriteString(strings.TrimRight(preamble, "\n") + "\n")
	} else {
		out.WriteString(header)
	}
	for _, o := range order {
		if b, ok := blocks[o]; ok {
			out.WriteString("\n" + b)
		}
	}
	if t := strings.TrimSpace(rest); t != "" {
		out.WriteString("\n" + t + "\n")
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), "."+filepath.Base(path)+".*.tmp")
	if err != nil {
		return &gh.Error{Reason: "err_io", Message: err.Error()}
	}
	name := tmp.Name()
	fail := func(e error) error {
		tmp.Close()
		os.Remove(name)
		return &gh.Error{Reason: "err_io", Message: e.Error()}
	}
	if _, err := tmp.WriteString(out.String()); err != nil {
		return fail(err)
	}
	if err := tmp.Sync(); err != nil {
		return fail(err)
	}
	if err := tmp.Chmod(0o644); err != nil {
		return fail(err)
	}
	if err := tmp.Close(); err != nil {
		os.Remove(name)
		return &gh.Error{Reason: "err_io", Message: err.Error()}
	}
	if err := os.Rename(name, path); err != nil {
		os.Remove(name)
		return &gh.Error{Reason: "err_io", Message: err.Error()}
	}
	return nil
}

// ReadSections parses every <!-- prefix:ID:start --> .. end block into key/value maps.
// A missing file yields (nil, false, nil); unreadable files fail closed (err_io).
func ReadSections(path, prefix string) (map[string]map[string]string, bool, error) {
	b, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, &gh.Error{Reason: "err_io", Message: err.Error()}
	}
	out := map[string]map[string]string{}
	var cur map[string]string
	open := "<!-- " + prefix + ":"
	for _, ln := range strings.Split(string(b), "\n") {
		ln = strings.TrimRight(ln, "\r")
		if strings.HasPrefix(ln, open) && strings.HasSuffix(ln, ":start -->") {
			id := strings.TrimSuffix(strings.TrimPrefix(ln, open), ":start -->")
			cur = map[string]string{}
			out[id] = cur
			continue
		}
		if strings.HasPrefix(ln, open) && strings.HasSuffix(ln, ":end -->") {
			cur = nil
			continue
		}
		if cur != nil {
			if k, v, ok := strings.Cut(ln, ": "); ok && !strings.HasPrefix(ln, "```") && !strings.HasPrefix(ln, " ") {
				cur[strings.TrimSpace(k)] = strings.TrimSpace(v)
			}
		}
	}
	return out, true, nil
}
