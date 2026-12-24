package guard

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/brontesiastudio/galdra/internal/diag"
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
	rootDocs      = []string{"README.md", "ARCHITECTURE.md", "AGENTS.md", "CONTRIBUTING.md", "SECURITY.md", "CHANGELOG.md"}
	governedDirs  = []string{"docs", "skills", "stg-prx-graphs"}
	skillNameRe   = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	frontmatterRe = regexp.MustCompile(`(?s)^---\r?\n(.*?)\r?\n---\r?\n`)
)

// Backmatter holds parsed flat-YAML metadata from a <!-- meta:start/end --> block.
type Backmatter struct {
	Fields     map[string]string
	DependsOn  []string
	GovernedBy []string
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
	listKey := ""
	for _, raw := range strings.Split(body, "\n") {
		s := strings.TrimSpace(raw)
		if s == "" || strings.HasPrefix(s, "```") || strings.HasPrefix(s, "~~~") {
			continue
		}
		if strings.HasPrefix(s, "- ") {
			item := unquoteYAMLScalar(strings.TrimPrefix(s, "- "))
			if item != "" {
				if listKey == "depends_on" {
					bm.DependsOn = append(bm.DependsOn, item)
				} else if listKey == "governed_by" {
					bm.GovernedBy = append(bm.GovernedBy, item)
				}
			}
			continue
		}
		if m := yamlKVRe.FindStringSubmatch(s); m != nil {
			key := m[1]
			val := unquoteYAMLScalar(m[2])
			bm.Fields[key] = val
			if key == "depends_on" || key == "governed_by" {
				listKey = key
			} else {
				listKey = ""
			}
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

// ValidateMarkdownTree audits root and governed Markdown files under repoDir
// enforcing four mutually-exclusive container zones so formats never mix:
//  1. Civic Root (README/ARCHITECTURE/AGENTS/CONTRIBUTING/SECURITY/CHANGELOG): 0 Backmatter, 0 YAML frontmatter, tables allowed.
//  2. Infometry Graphs (docs/**): Line-1 # H1, 0 frontmatter, 0 tables, footer Backmatter, 0 temporal (-stg/-prx/-crt) leakage.
//  3. Temporal Graphs (stg-prx-graphs/**): Line-1 # H1, 0 frontmatter, 0 tables, footer Backmatter, goals.md or odometer stg/prx, 0 -crt.md.
//  4. Behavioral Skills (skills/**): Mandatory Line-1 YAML frontmatter (name + description) for SKILL.md, 0 tables, 0 temporal leakage.
func frontmatterScalarNonEmpty(body, key, parsedVal string) bool {
	val := strings.TrimSpace(parsedVal)
	if val == "" {
		return false
	}
	if val != ">" && val != ">-" && val != "|" && val != "|-" {
		return true
	}
	lines := strings.Split(strings.ReplaceAll(body, "\r\n", "\n"), "\n")
	for i, raw := range lines {
		m := yamlKVRe.FindStringSubmatch(strings.TrimSpace(raw))
		if m == nil || m[1] != key {
			continue
		}
		for j := i + 1; j < len(lines); j++ {
			next := lines[j]
			if strings.TrimSpace(next) == "" {
				continue
			}
			return strings.HasPrefix(next, " ") || strings.HasPrefix(next, "\t")
		}
		return false
	}
	return false
}

func ValidateMarkdownTree(repoDir string) (*SubstrateReport, error) {
	report := &SubstrateReport{}
	seenIDs := make(map[string]string)

	checkNoTables := func(rel string, lines []string) {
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
	}

	checkBackmatterLinks := func(rel string, bm Backmatter) {
		mut := strings.ToLower(strings.TrimSpace(bm.Fields["mutability"]))
		st := strings.ToLower(strings.TrimSpace(bm.Fields["status"]))
		if mut == "sealed" || mut == "frozen" || st == "superseded" || st == "deprecated" {
			return
		}
		checkList := func(field string, refs []string) {
			for _, ref := range refs {
				if strings.HasPrefix(ref, "http://") || strings.HasPrefix(ref, "https://") || (!strings.Contains(ref, "/") && !strings.HasSuffix(ref, ".md")) {
					continue
				}
				if _, err := os.Stat(filepath.Join(repoDir, filepath.FromSlash(ref))); err != nil {
					report.Violations = append(report.Violations, Violation{
						Rule:    "backmatter.broken_link",
						Reason:  diag.ReasonBackmatterInvalid,
						Path:    rel,
						Message: fmt.Sprintf("broken Backmatter %s link %q (target does not exist)", field, ref),
					})
				}
			}
		}
		checkList("governed_by", bm.GovernedBy)
		checkList("depends_on", bm.DependsOn)
	}

	checkFooterBackmatter := func(rel, text, h1Title string) {
		report.GovernedCount++
		bm, ok := ParseFooterBackmatter(text)
		if !ok {
			report.Violations = append(report.Violations, Violation{
				Rule:    "backmatter.missing",
				Path:    rel,
				Message: "missing valid footer Backmatter (<!-- meta:start --> ... <!-- meta:end -->)",
			})
			return
		}
		for _, key := range requiredMetaKeys {
			if strings.TrimSpace(bm.Fields[key]) == "" {
				report.Violations = append(report.Violations, Violation{
					Rule:    "backmatter.required_key",
					Path:    rel,
					Message: fmt.Sprintf("missing required Backmatter key %q", key),
				})
			}
		}
		for key, allowed := range validMetaEnums {
			val := strings.TrimSpace(bm.Fields[key])
			if val != "" && !allowed[val] {
				report.Violations = append(report.Violations, Violation{
					Rule:    "backmatter.enum",
					Path:    rel,
					Message: fmt.Sprintf("invalid Backmatter %s=%q", key, val),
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
		checkBackmatterLinks(rel, bm)
	}

	checkFile := func(absPath, rel, zone string) error {
		raw, err := os.ReadFile(absPath)
		if err != nil {
			return err
		}
		report.CheckedFiles++
		text := string(raw)
		norm := strings.ReplaceAll(text, "\r\n", "\n")
		lines := strings.Split(norm, "\n")
		hasFrontmatter := frontmatterRe.MatchString(norm)
		hasBackmatter := metaAnyBlockRe.MatchString(norm)
		base := filepath.Base(rel)
		stem := strings.TrimSuffix(base, filepath.Ext(base))
		parts := strings.Split(filepath.ToSlash(rel), "/")

		switch zone {
		case "civic":
			if hasFrontmatter {
				report.Violations = append(report.Violations, Violation{
					Rule:    "zone.civic_no_frontmatter",
					Path:    rel,
					Message: "Civic root file must not contain YAML frontmatter (reserved for skills)",
				})
			}
			if hasBackmatter {
				report.Violations = append(report.Violations, Violation{
					Rule:    "zone.civic_no_backmatter",
					Path:    rel,
					Message: "Civic root file must not contain internal YAML Backmatter (reserved for *-graph(s)/)",
				})
			}
			if len(lines) == 0 || !strings.HasPrefix(lines[0], "# ") || strings.TrimSpace(lines[0][2:]) == "" {
				report.Violations = append(report.Violations, Violation{
					Rule:    "backmatter.h1",
					Path:    rel,
					Message: "line 1 must open with '# <Title>' heading",
				})
			}
			return nil

		case "skills":
			if strings.HasSuffix(stem, "-stg") || strings.HasSuffix(stem, "-prx") || strings.HasSuffix(stem, "-crt") {
				report.Violations = append(report.Violations, Violation{
					Rule:    "zone.skill_no_temporal_leak",
					Reason:  diag.ReasonZoneViolation,
					Path:    rel,
					Message: "temporal stg/prx/crt artifacts are forbidden inside skills/",
				})
			}
			checkNoTables(rel, lines)
			if base == "SKILL.md" {
				if !hasFrontmatter {
					report.Violations = append(report.Violations, Violation{
						Rule:    "skill.missing_frontmatter",
						Reason:  diag.ReasonZoneViolation,
						Path:    rel,
						Message: "SKILL.md must open at Line 1 with YAML frontmatter ('---', name:, description:, '---') for Progressive Disclosure",
					})
					return nil
				}
				report.GovernedCount++
				m := frontmatterRe.FindStringSubmatch(norm)
				afterFM := strings.TrimLeft(norm[len(m[0]):], "\n")
				if frontmatterRe.MatchString(afterFM) {
					report.Violations = append(report.Violations, Violation{
						Rule:    "skill.duplicate_frontmatter",
						Reason:  diag.ReasonZoneViolation,
						Path:    rel,
						Message: "SKILL.md contains duplicate YAML frontmatter block",
					})
				}
				fm := parseBackmatterBody(m[1])
				name := strings.TrimSpace(fm.Fields["name"])
				if name == "" || !skillNameRe.MatchString(name) {
					report.Violations = append(report.Violations, Violation{
						Rule:    "skill.frontmatter_name",
						Reason:  diag.ReasonZoneViolation,
						Path:    rel,
						Message: fmt.Sprintf("SKILL.md frontmatter requires lowercase hyphenated name, got %q", name),
					})
				} else if prev, dup := seenIDs["SKILL:"+name]; dup {
					report.Violations = append(report.Violations, Violation{
						Rule:    "skill.unique_name",
						Reason:  diag.ReasonZoneViolation,
						Path:    rel,
						Message: fmt.Sprintf("duplicate skill name %q (already declared in %s)", name, prev),
					})
				} else {
					seenIDs["SKILL:"+name] = rel
					if strings.HasPrefix(name, "galdra-") {
						report.Violations = append(report.Violations, Violation{
							Rule:    "skill.redundant_namespace_prefix",
							Reason:  diag.ReasonZoneViolation,
							Path:    rel,
							Message: fmt.Sprintf("SKILL.md name %q redundantly repeats the galdra- plugin namespace prefix", name),
						})
					}
				}
				if !frontmatterScalarNonEmpty(m[1], "description", fm.Fields["description"]) {
					report.Violations = append(report.Violations, Violation{
						Rule:    "skill.frontmatter_description",
						Reason:  diag.ReasonZoneViolation,
						Path:    rel,
						Message: "SKILL.md frontmatter requires non-empty description for Progressive Disclosure",
					})
				}
				if bm, ok := ParseFooterBackmatter(text); ok {
					checkBackmatterLinks(rel, bm)
				}
				return nil
			}
			// Non-SKILL.md support files under skills/ require Line-1 # H1 and strict kebab-case.
			if len(lines) == 0 || !strings.HasPrefix(lines[0], "# ") || strings.TrimSpace(lines[0][2:]) == "" {
				report.Violations = append(report.Violations, Violation{
					Rule:    "backmatter.h1",
					Path:    rel,
					Message: "line 1 must open with '# <Title>' heading",
				})
			}
			if !kebabStemRe.MatchString(stem) || versionSuffixRe.MatchString(stem) {
				report.Violations = append(report.Violations, Violation{
					Rule:    "backmatter.kebab_case",
					Path:    rel,
					Message: "skill support file must use strict kebab-case without -vN suffix",
				})
			}
			return nil

		case "docs", "stg-prx-graphs":
			if hasFrontmatter {
				report.Violations = append(report.Violations, Violation{
					Rule:    "zone.graph_no_frontmatter",
					Path:    rel,
					Message: "graph Markdown must start with Line-1 '# <Title>' and must not use YAML frontmatter (reserved for skills)",
				})
			}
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
			checkNoTables(rel, lines)

			if zone == "docs" {
				if strings.HasSuffix(stem, "-stg") || strings.HasSuffix(stem, "-prx") || strings.HasSuffix(stem, "-crt") {
					report.Violations = append(report.Violations, Violation{
						Rule:    "zone.infometry_no_temporal_leak",
						Path:    rel,
						Message: "temporal stg/prx/crt artifacts are forbidden inside timeless docs/ infometry",
					})
				}
				isADRPath := len(parts) >= 2 && parts[0] == "docs" && parts[1] == "adr-graph"
				validName := (isADRPath && adrFilenameRe.MatchString(base) && !versionSuffixRe.MatchString(stem)) ||
					(kebabStemRe.MatchString(stem) && !versionSuffixRe.MatchString(stem))
				if !validName {
					report.Violations = append(report.Violations, Violation{
						Rule:    "backmatter.kebab_case",
						Path:    rel,
						Message: "filename must be strict kebab-case without numeric prefix or -vN suffix (exception: docs/adr-graph/NNNN-*.md)",
					})
				}
			} else {
				if strings.HasSuffix(stem, "-crt") {
					report.Violations = append(report.Violations, Violation{
						Rule:    "zone.temporal_no_crt",
						Path:    rel,
						Message: "standalone -crt.md files are forbidden; append verdicts under ## Critic Verdict Log inside *-prx.md",
					})
				} else if base != "goals.md" && !stgPrxFilenameRe.MatchString(base) && (!kebabStemRe.MatchString(stem) || versionSuffixRe.MatchString(stem)) {
					report.Violations = append(report.Violations, Violation{
						Rule:    "backmatter.kebab_case",
						Path:    rel,
						Message: "temporal graph file must be goals.md or odometer-versioned a[.b[.c[.d]]]-(stg|prx).md",
					})
				}
			}
			checkFooterBackmatter(rel, text, h1Title)
			return nil
		}
		return nil
	}

	for _, name := range rootDocs {
		p := filepath.Join(repoDir, name)
		info, err := os.Stat(p)
		if err != nil || info.IsDir() {
			continue
		}
		if err := checkFile(p, name, "civic"); err != nil {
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
			if err := checkFile(absPath, filepath.ToSlash(rel), dirName); err != nil {
				return nil, err
			}
		}
	}

	report.UniqueIDs = len(seenIDs)
	return report, nil
}
