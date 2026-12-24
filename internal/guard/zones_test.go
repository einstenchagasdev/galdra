package guard

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/brontesiastudio/galdra/internal/diag"
)

func TestValidateMarkdownTreeZoneIsolation(t *testing.T) {
	t.Parallel()

	tmp := t.TempDir()
	write := func(rel, content string) {
		t.Helper()
		full := filepath.Join(tmp, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	// Valid files across all 4 zones
	write("README.md", "# Project\n\n| A | B |\n|---|---|\n| 1 | 2 |\n")
	write("AGENTS.md", "# Agents\n\nCivic entrypoint without Backmatter.\n")
	write("skills/demo/SKILL.md", "---\nname: demo\ndescription: Use when testing demo skill.\n---\n\n# Demo Skill\n")
	write("docs/axioms-graph/core.md", "# Core Axiom\n\nBody.\n\n<!-- meta:start -->\n```yaml\nid: TEST-AXIOM-CORE\ntitle: \"Core Axiom\"\nnode_type: leaf\nlayer: infometria\nmutability: living\ndomain: test\ncreated_at_utc: 2026-12-21T00:00:00Z\nstatus: active\n```\n<!-- meta:end -->\n")
	write("stg-prx-graphs/v0/0.1/0.1.0.1-prx.md", "# Receipt\n\nBody.\n\n<!-- meta:start -->\n```yaml\nid: TEST-PRX-1\ntitle: \"Receipt\"\nnode_type: prx\nlayer: praxiology\nmutability: sealed\ndomain: test\ncreated_at_utc: 2026-12-21T00:00:00Z\nstatus: active\n```\n<!-- meta:end -->\n")

	rep, err := ValidateMarkdownTree(tmp)
	if err != nil {
		t.Fatalf("ValidateMarkdownTree valid failed: %v", err)
	}
	if len(rep.Violations) != 0 {
		t.Fatalf("expected 0 violations on valid 4-zone tree, got: %+v", rep.Violations)
	}

	// Inject cross-zone format violations
	write("ARCHITECTURE.md", "# Arch\n\n<!-- meta:start -->\nid: BAD\n<!-- meta:end -->\n")
	write("docs/spec-graph/leaked-skill.md", "---\nname: leaked\ndescription: wrong zone\n---\n\n# Leaked\n")
	write("docs/spec-graph/0.1-prx.md", "# Leaked Temporal\n")
	write("stg-prx-graphs/v0/0.1/0.1.0.1-crt.md", "# Forbidden Crt\n")

	badRep, err := ValidateMarkdownTree(tmp)
	if err != nil {
		t.Fatalf("ValidateMarkdownTree bad failed: %v", err)
	}
	rules := make(map[string]bool)
	for _, v := range badRep.Violations {
		rules[v.Rule] = true
	}
	for _, want := range []string{
		"zone.civic_no_backmatter",
		"zone.graph_no_frontmatter",
		"zone.infometry_no_temporal_leak",
		"zone.temporal_no_crt",
	} {
		if !rules[want] {
			var got []string
			for r := range rules {
				got = append(got, r)
			}
			t.Fatalf("missing expected violation %q; got rules: %s", want, strings.Join(got, ", "))
		}
	}
}

func TestSkillDuplicateFrontmatterAndRedundantPrefixRejected(t *testing.T) {
	dir := t.TempDir()
	writeSkill := func(sub, content string) {
		t.Helper()
		d := filepath.Join(dir, "skills", sub)
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(d, "SKILL.md"), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	writeSkill("dup-fm", "---\nname: dup-fm\ndescription: first\n---\n\n---\nname: dup-fm\ndescription: second\n---\n\n# Dup\n")
	writeSkill("prefixed", "---\nname: galdra-prefixed\ndescription: redundant prefix\n---\n\n# Prefixed\n")

	rep, err := ValidateMarkdownTree(dir)
	if err != nil {
		t.Fatalf("ValidateMarkdownTree error = %v", err)
	}
	var gotDup, gotPrefix bool
	for _, v := range rep.Violations {
		if v.Rule == "skill.duplicate_frontmatter" {
			gotDup = true
		}
		if v.Rule == "skill.redundant_namespace_prefix" {
			gotPrefix = true
		}
	}
	if !gotDup || !gotPrefix {
		t.Fatalf("expected both duplicate_frontmatter and redundant_namespace_prefix violations, got %+v", rep.Violations)
	}
}

func TestLegislativeModeSkillAndADRContracts(t *testing.T) {
	repoRoot := filepath.Join("..", "..")

	skillPath := filepath.Join(repoRoot, "skills", "engagement", "stg", "legislative", "SKILL.md")
	skillBytes, err := os.ReadFile(skillPath)
	if err != nil {
		t.Fatalf("missing canonical legislative skill %s: %v", skillPath, err)
	}
	skillText := string(skillBytes)
	for _, want := range []string{
		"name: engagement-stg-legislative",
		"Legislative Mode",
		"Phi(x)",
		"HUMAN GO",
		"Projected Target Tree",
	} {
		if !strings.Contains(skillText, want) {
			t.Fatalf("legislative SKILL.md missing required contract anchor %q", want)
		}
	}

	adrPath := filepath.Join(repoRoot, "docs", "adr-graph", "legislative-mode-and-phi-scheduling.md")
	adrBytes, err := os.ReadFile(adrPath)
	if err != nil {
		t.Fatalf("missing canonical legislative ADR %s: %v", adrPath, err)
	}
	adrText := string(adrBytes)
	for _, want := range []string{
		"## Y-Statement Executive Summary",
		"## Context & Drivers",
		"Smith",
		"Reinertsen",
		"node_type: adr",
	} {
		if !strings.Contains(adrText, want) {
			t.Fatalf("legislative ADR missing required anchor %q", want)
		}
	}

	for _, wirePath := range []string{
		filepath.Join(repoRoot, "AGENTS.md"),
		filepath.Join(repoRoot, "skills", "engagement", "stg", "goals", "SKILL.md"),
	} {
		b, err := os.ReadFile(wirePath)
		if err != nil {
			t.Fatalf("read wiring file %s: %v", wirePath, err)
		}
		if !strings.Contains(string(b), "skills/engagement/stg/legislative/SKILL.md") {
			t.Fatalf("%s must explicitly wire skills/engagement/stg/legislative/SKILL.md", wirePath)
		}
	}

	rep, err := ValidateMarkdownTree(repoRoot)
	if err != nil {
		t.Fatalf("ValidateMarkdownTree(repoRoot) error = %v", err)
	}
	if len(rep.Violations) > 0 {
		t.Fatalf("expected 0 markdown/zone violations across repo, got %+v", rep.Violations)
	}
}

func TestBackmatterBrokenLinkRejected(t *testing.T) {
	dir := t.TempDir()
	doc := "# Sample Spec\n\nBody.\n\n<!-- meta:start -->\n```yaml\nid: SAMPLE-1\ntitle: \"Sample Spec\"\nnode_type: spec\nlayer: infometria\nmutability: living\ndomain: galdra\ncreated_at_utc: 2026-12-24T00:00:00Z\ngoverned_by:\n  - \"docs/does-not-exist.md\"\nstatus: active\n```\n<!-- meta:end -->\n"
	full := filepath.Join(dir, "docs", "spec-graph", "sample.md")
	if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(full, []byte(doc), 0o644); err != nil {
		t.Fatal(err)
	}
	rep, err := ValidateMarkdownTree(dir)
	if err != nil {
		t.Fatalf("ValidateMarkdownTree error: %v", err)
	}
	found := false
	for _, v := range rep.Violations {
		if v.Rule == "backmatter.broken_link" {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected backmatter.broken_link violation, got %+v", rep.Violations)
	}
}

func TestSkillMissingFrontmatterGuard(t *testing.T) {
	t.Parallel()

	writeFile := func(root, rel, content string) {
		t.Helper()
		full := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	// Happy path: single-line quoted description, folded block-scalar description,
	// and a kebab-case non-SKILL.md support reference doc under skills/.
	validDir := t.TempDir()
	writeFile(validDir, "skills/delivery/sample-inline/SKILL.md",
		"---\nname: delivery-sample-inline\ndescription: \"Valid inline description.\"\n---\n\n# Sample Inline Skill\n")
	writeFile(validDir, "skills/delivery/sample-folded/SKILL.md",
		"---\nname: delivery-sample-folded\ndescription: >-\n  Valid folded multi-line description.\n---\n\n# Sample Folded Skill\n")
	writeFile(validDir, "skills/delivery/sample-inline/reference-notes.md",
		"# Reference Notes\n\nSupport doc without frontmatter.\n")

	validRep, err := ValidateMarkdownTree(validDir)
	if err != nil {
		t.Fatalf("ValidateMarkdownTree(validDir) error = %v", err)
	}
	if len(validRep.Violations) != 0 {
		t.Fatalf("expected 0 violations on valid skills tree, got: %+v", validRep.Violations)
	}

	// Adversarial negative controls:
	// 1. Legacy # H1 SKILL.md without Line-1 --- YAML frontmatter.
	// 2. Leading blank line before --- (defeats Line-1 Progressive Disclosure).
	// 3. Line-1 --- frontmatter missing both name: and description:.
	// 4. Empty folded block-scalar description (description: >- with no indented body).
	badDir := t.TempDir()
	writeFile(badDir, "skills/legacy-no-fm/SKILL.md",
		"# Legacy Skill Without Frontmatter\n\nBody.\n")
	writeFile(badDir, "skills/leading-blank/SKILL.md",
		"\n---\nname: leading-blank\ndescription: \"Shifted off Line 1.\"\n---\n\n# Leading Blank\n")
	writeFile(badDir, "skills/empty-fields/SKILL.md",
		"---\ntitle: wrong-keys-only\n---\n\n# Missing Name And Description\n")
	writeFile(badDir, "skills/empty-block-desc/SKILL.md",
		"---\nname: empty-block-desc\ndescription: >-\n---\n\n# Empty Folded Description\n")

	badRep, err := ValidateMarkdownTree(badDir)
	if err != nil {
		t.Fatalf("ValidateMarkdownTree(badDir) error = %v", err)
	}

	type wantKey struct {
		path   string
		rule   string
		reason string
	}
	got := make(map[wantKey]bool)
	for _, v := range badRep.Violations {
		got[wantKey{path: v.Path, rule: v.Rule, reason: v.Reason}] = true
	}

	expected := []wantKey{
		{path: "skills/legacy-no-fm/SKILL.md", rule: "skill.missing_frontmatter", reason: diag.ReasonZoneViolation},
		{path: "skills/leading-blank/SKILL.md", rule: "skill.missing_frontmatter", reason: diag.ReasonZoneViolation},
		{path: "skills/empty-fields/SKILL.md", rule: "skill.frontmatter_name", reason: diag.ReasonZoneViolation},
		{path: "skills/empty-fields/SKILL.md", rule: "skill.frontmatter_description", reason: diag.ReasonZoneViolation},
		{path: "skills/empty-block-desc/SKILL.md", rule: "skill.frontmatter_description", reason: diag.ReasonZoneViolation},
	}
	for _, want := range expected {
		if !got[want] {
			t.Errorf("missing expected violation %+v; got violations: %+v", want, badRep.Violations)
		}
	}
}
