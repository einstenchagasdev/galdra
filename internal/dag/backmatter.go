package dag

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

var (
	metaBlockRe      = regexp.MustCompile(`(?s)<!--\s*meta:start\s*-->\s*\r?\n(.*?)\r?\n<!--\s*meta:end\s*-->\s*$`)
	metaAnyBlockRe   = regexp.MustCompile(`(?s)<!--\s*meta:start\s*-->\s*\r?\n(.*?)\r?\n<!--\s*meta:end\s*-->`)
	yamlKVRe         = regexp.MustCompile(`^([a-zA-Z0-9_-]+)\s*:\s*(.*)$`)
	tableDelimRe     = regexp.MustCompile(`^\s*\|?(\s*:?-{3,}:?\s*\|)+\s*:?-{3,}:?\s*\|?\s*$`)
	kebabStemRe      = regexp.MustCompile(`^[a-z][a-z0-9]*(-[a-z0-9]+)*$`)
	adrFilenameRe    = regexp.MustCompile(`^[0-9]{4}-[a-z][a-z0-9]*(-[a-z0-9]+)*\.md$`)
	stgPrxFilenameRe = regexp.MustCompile(`^[0-9]+(\.[0-9]+){0,3}-(stg|prx)\.md$`)
	versionSuffixRe  = regexp.MustCompile(`(?:^|-)v[0-9]+(?:-|$)`)
)

var requiredMetaKeys = []string{
	"id",
	"title",
	"node_type",
	"layer",
	"mutability",
	"domain",
	"created_at_utc",
	"status",
}

var validMetaEnums = map[string]map[string]bool{
	"node_type": {
		"hub": true, "leaf": true, "adr": true, "spec": true,
		"release": true, "stg": true, "prx": true,
	},
	"layer": {
		"infometria": true, "estratografia": true, "praxiology": true,
	},
	"mutability": {
		"living": true, "frozen": true, "sealed": true,
	},
	"status": {
		"draft": true, "pending-audit": true, "active": true,
		"superseded": true, "deprecated": true,
	},
}

var (
	rootDocs           = []string{"README.md", "ARCHITECTURE.md", "AGENTS.md", "SECURITY.md", "CHANGELOG.md"}
	rootBackmatterDocs = map[string]bool{"ARCHITECTURE.md": true, "AGENTS.md": true}
	governedDirs       = []string{"docs", "skills", "stg-prx-graphs"}
)

// Backmatter holds parsed flat-YAML metadata from a <!-- meta:start/end --> block.
type Backmatter struct {
	Fields    map[string]string
	DependsOn []string
}

// SubstrateReport summarizes Markdown substrate and Backmatter validation.
type SubstrateReport struct {
	CheckedFiles  int         `json:"checked_files"`
	GovernedCount int         `json:"governed_count"`
	UniqueIDs     int         `json:"unique_ids"`
	Violations    []Violation `json:"violations,omitempty"`
}

func unquoteYAMLScalar(val string) string {
	val = strings.TrimSpace(val)
	if len(val) >= 2 && ((val[0] == '"' && val[len(val)-1] == '"') || (val[0] == '\'' && val[len(val)-1] == '\'')) {
		return val[1 : len(val)-1]
	}
	return val
}

func parseBackmatterBody(body string) Backmatter {
	bm := Backmatter{
		Fields: make(map[string]string),
	}
	inDependsOn := false
	for _, raw := range strings.Split(body, "\n") {
		s := strings.TrimSpace(raw)
		if s == "" || strings.HasPrefix(s, "```") || strings.HasPrefix(s, "~~~") {
			continue
		}
		if strings.HasPrefix(s, "- ") {
			if inDependsOn {
				item := unquoteYAMLScalar(strings.TrimPrefix(s, "- "))
				if item != "" {
					bm.DependsOn = append(bm.DependsOn, item)
				}
			}
			continue
		}
		if m := yamlKVRe.FindStringSubmatch(s); m != nil {
			key := m[1]
			val := unquoteYAMLScalar(m[2])
			bm.Fields[key] = val
			inDependsOn = (key == "depends_on")
		}
	}
	return bm
}

// ParseFooterBackmatter extracts and parses the trailing footer Backmatter block.
func ParseFooterBackmatter(content string) (Backmatter, bool) {
	m := metaBlockRe.FindStringSubmatch(content)
	if m == nil {
		return Backmatter{}, false
	}
	return parseBackmatterBody(m[1]), true
}

// ParseAnyBackmatter extracts the first Backmatter block anywhere in content.
func ParseAnyBackmatter(content string) (Backmatter, bool) {
	m := metaAnyBlockRe.FindStringSubmatch(content)
	if m == nil {
		return Backmatter{}, false
	}
	return parseBackmatterBody(m[1]), true
}

// Mutability returns the lowercase mutability value ("sealed", "frozen", "living")
// declared in content's Backmatter, or "" if absent.
func Mutability(content string) string {
	bm, ok := ParseAnyBackmatter(content)
	if !ok {
		return ""
	}
	return strings.ToLower(strings.TrimSpace(bm.Fields["mutability"]))
}

// ValidateMarkdownTree audits root and governed Markdown files under repoDir.
func ValidateMarkdownTree(repoDir string) (*SubstrateReport, error) {
	report := &SubstrateReport{}
	seenIDs := make(map[string]string)

	checkFile := func(absPath, rel string, requireBackmatter, checkKebab bool) error {
		raw, err := os.ReadFile(absPath)
		if err != nil {
			return err
		}
		report.CheckedFiles++
		text := string(raw)
		lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")

		// 1. Line 1 opens with "# <Title>"
		var h1Title string
		if len(lines) == 0 || !strings.HasPrefix(lines[0], "# ") || strings.TrimSpace(lines[0][2:]) == "" {
			report.Violations = append(report.Violations, Violation{
				Rule:    "backmatter.h1",
				Path:    rel,
				Message: "line 1 must open with '# <Title>' heading",
			})
		} else {
			h1Title = strings.TrimSpace(lines[0][2:])
		}

		// 2. Zero Markdown tables outside fenced code blocks
		inFence := false
		for i, line := range lines {
			trimmed := strings.TrimSpace(line)
			if strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "~~~") {
				inFence = !inFence
				continue
			}
			if !inFence && tableDelimRe.MatchString(line) {
				report.Violations = append(report.Violations, Violation{
					Rule:    "backmatter.no_tables",
					Path:    rel,
					Message: fmt.Sprintf("line %d: Markdown table delimiter forbidden outside fenced code blocks", i+1),
				})
			}
		}

		// 3. Strict kebab-case filenames under docs/, skills/, stg-prx-graphs/
		if checkKebab {
			base := filepath.Base(rel)
			stem := strings.TrimSuffix(base, filepath.Ext(base))
			parts := strings.Split(filepath.ToSlash(rel), "/")
			isADRPath := len(parts) >= 2 && parts[0] == "docs" && parts[1] == "adr-graph"
			isStgPrxPath := len(parts) >= 2 && parts[0] == "stg-prx-graphs"
			validName := base == "SKILL.md" ||
				(isADRPath && adrFilenameRe.MatchString(base) && !versionSuffixRe.MatchString(stem)) ||
				(isStgPrxPath && stgPrxFilenameRe.MatchString(base)) ||
				(kebabStemRe.MatchString(stem) && !versionSuffixRe.MatchString(stem))
			if !validName {
				report.Violations = append(report.Violations, Violation{
					Rule:    "backmatter.kebab_case",
					Path:    rel,
					Message: "filename must be strict kebab-case without numeric prefix or -vN suffix (exceptions: SKILL.md, docs/adr-graph/NNNN-*.md)",
				})
			}
		}

		// 4. Backmatter validation
		if requireBackmatter {
			report.GovernedCount++
			bm, ok := ParseFooterBackmatter(text)
			if !ok {
				report.Violations = append(report.Violations, Violation{
					Rule:    "backmatter.missing",
					Path:    rel,
					Message: "missing valid footer Backmatter (<!-- meta:start --> ... <!-- meta:end -->)",
				})
				return nil
			}
			for _, req := range requiredMetaKeys {
				if strings.TrimSpace(bm.Fields[req]) == "" {
					report.Violations = append(report.Violations, Violation{
						Rule:    "backmatter.required_key",
						Path:    rel,
						Message: fmt.Sprintf("footer Backmatter missing required non-empty key '%s:'", req),
					})
				}
			}
			for enumKey, allowed := range validMetaEnums {
				val := bm.Fields[enumKey]
				if val != "" && !allowed[val] {
					report.Violations = append(report.Violations, Violation{
						Rule:    "backmatter.enum",
						Path:    rel,
						Message: fmt.Sprintf("invalid %s %q", enumKey, val),
					})
				}
			}
			if h1Title != "" && bm.Fields["title"] != "" && bm.Fields["title"] != h1Title {
				report.Violations = append(report.Violations, Violation{
					Rule:    "backmatter.title_parity",
					Path:    rel,
					Message: fmt.Sprintf("Backmatter title (%q) does not match Line-1 H1 (%q)", bm.Fields["title"], h1Title),
				})
			}
			if docID := bm.Fields["id"]; docID != "" {
				if prev, dup := seenIDs[docID]; dup {
					report.Violations = append(report.Violations, Violation{
						Rule:    "backmatter.unique_id",
						Path:    rel,
						Message: fmt.Sprintf("duplicate Backmatter id %q (already declared in %s)", docID, prev),
					})
				} else {
					seenIDs[docID] = rel
				}
			}
		}
		return nil
	}

	for _, name := range rootDocs {
		p := filepath.Join(repoDir, name)
		info, err := os.Stat(p)
		if err != nil || info.IsDir() {
			continue
		}
		if err := checkFile(p, name, rootBackmatterDocs[name], false); err != nil {
			return nil, err
		}
	}

	for _, dirName := range governedDirs {
		root := filepath.Join(repoDir, dirName)
		info, err := os.Stat(root)
		if err != nil || !info.IsDir() {
			continue
		}
		var files []string
		err = filepath.WalkDir(root, func(path string, d fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if !d.IsDir() && strings.HasSuffix(d.Name(), ".md") {
				files = append(files, path)
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
		sort.Strings(files)
		for _, absPath := range files {
			rel, err := filepath.Rel(repoDir, absPath)
			if err != nil {
				return nil, err
			}
			if err := checkFile(absPath, filepath.ToSlash(rel), true, true); err != nil {
				return nil, err
			}
		}
	}

	report.UniqueIDs = len(seenIDs)
	return report, nil
}
