package guard

import (
	"errors"
	"strings"
	"testing"

	"github.com/brontesiastudio/galdra/internal/diag"
)

func TestParseProblemOriginValid(t *testing.T) {
	t.Parallel()

	own, err := ParseProblemOrigin("own", "", "", []string{"core-maint"})
	if err != nil {
		t.Fatalf("ParseProblemOrigin(own) error = %v", err)
	}
	if own.Kind != OriginOwn || own.Witness != nil {
		t.Fatalf("expected OriginOwn with nil witness, got %+v", own)
	}

	tpCases := []struct {
		ref      string
		reporter string
	}{
		{ref: "adopter:#7", reporter: "external-user"},
		{ref: "issue:#42", reporter: "community-dev"},
		{ref: "#108", reporter: "auditor"},
		{ref: "https://github.com/org/repo/issues/19", reporter: "partner-eng"},
	}
	for _, tc := range tpCases {
		got, err := ParseProblemOrigin("third_party", tc.ref, tc.reporter, []string{"Core-Maint"})
		if err != nil {
			t.Fatalf("ParseProblemOrigin(third_party, %q) error = %v", tc.ref, err)
		}
		if got.Kind != OriginThirdParty || got.Witness == nil || got.Witness.Ref != tc.ref || got.Witness.Reporter != tc.reporter {
			t.Fatalf("unexpected third_party origin: %+v", got)
		}
	}

	upCases := []string{
		"CVE-2026-12345",
		"GHSA-abcd-1234-ef56",
		"upstream:golang/go#70001",
	}
	for _, ref := range upCases {
		got, err := ParseProblemOrigin("upstream", ref, "security-feed", nil)
		if err != nil {
			t.Fatalf("ParseProblemOrigin(upstream, %q) error = %v", ref, err)
		}
		if got.Kind != OriginUpstream || got.Witness == nil || got.Witness.Ref != ref {
			t.Fatalf("unexpected upstream origin: %+v", got)
		}
	}
}

func TestParseProblemOriginAdversarialNegative(t *testing.T) {
	t.Parallel()

	cases := []struct {
		name        string
		kind        string
		ref         string
		reporter    string
		maintainers []string
	}{
		{name: "unwitnessed_third_party", kind: "third_party", ref: "", reporter: "ext-user"},
		{name: "malformed_third_party_ref", kind: "third_party", ref: "slack-dm-123", reporter: "ext-user"},
		{name: "missing_third_party_reporter", kind: "third_party", ref: "adopter:#7", reporter: "   "},
		{name: "maintainer_spoofing_third_party", kind: "third_party", ref: "adopter:#7", reporter: "Core-Maint", maintainers: []string{"core-maint"}},
		{name: "invalid_upstream_ref", kind: "upstream", ref: "issue:#99", reporter: "bot"},
		{name: "empty_upstream_ref", kind: "upstream", ref: "", reporter: "bot"},
		{name: "unknown_origin_kind", kind: "internal", ref: "#1", reporter: "ext"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ParseProblemOrigin(tc.kind, tc.ref, tc.reporter, tc.maintainers)
			if err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
			var de *diag.Error
			if !errors.As(err, &de) {
				t.Fatalf("expected *diag.Error, got %T: %v", err, err)
			}
			if de.Reason != diag.ReasonOriginUnwitnessed || de.ExitCode() != diag.ExitContract {
				t.Fatalf("got reason=%q exit=%d, want reason=%q exit=%d", de.Reason, de.ExitCode(), diag.ReasonOriginUnwitnessed, diag.ExitContract)
			}
		})
	}
}

func TestExtractExportedGoSurfaceAndPatchConservation(t *testing.T) {
	t.Parallel()

	baseSrc := `package sample

// Exported doc comment.
const Version = "1.0"

const internalConst = "hidden"

var DefaultLimit int = 10

type Config struct {
	Name string
}

type helper struct{}

func Run(cfg Config) error {
	return nil
}

func (c *Config) Validate() bool {
	return c.Name != ""
}

func privateHelper() {}
`

	// Valid internal refactor: comments changed, formatting changed, body changed, unexported helper added.
	validRefactor := `package sample

const Version = "1.0"
const internalConst = "changed-hidden"

var DefaultLimit int = 42
var internalVar = true

type Config struct {
	Name string
}

type helper struct{ n int }

func Run(cfg Config) error {
	privateHelper()
	return addedPrivate()
}

func (c *Config) Validate() bool {
	return len(c.Name) > 0
}

func privateHelper() {}
func addedPrivate() error { return nil }
`
	if vs := VerifyPatchSurfaceConservation(baseSrc, validRefactor, "internal/sample/run.go"); len(vs) != 0 {
		t.Fatalf("expected 0 violations on valid internal refactor, got: %+v", vs)
	}

	// Adversarial .c mutations.
	cases := []struct {
		name   string
		newSrc string
		want   string
	}{
		{
			name:   "smuggle_new_exported_func",
			newSrc: baseSrc + "\nfunc Smuggled() {}\n",
			want:   `net-new exported symbol "func Smuggled"`,
		},
		{
			name:   "smuggle_new_exported_type",
			newSrc: baseSrc + "\ntype SmuggledType struct{}\n",
			want:   `net-new exported symbol "type SmuggledType"`,
		},
		{
			name:   "smuggle_new_exported_const",
			newSrc: baseSrc + "\nconst SmuggledConst = 9\n",
			want:   `net-new exported symbol "const SmuggledConst"`,
		},
		{
			name:   "modify_exported_func_signature",
			newSrc: strings.Replace(baseSrc, "func Run(cfg Config) error", "func Run(cfg Config, dry bool) error", 1),
			want:   `modifies exported signature of "func Run"`,
		},
		{
			name:   "remove_exported_method",
			newSrc: strings.Replace(baseSrc, "func (c *Config) Validate() bool {\n\treturn c.Name != \"\"\n}", "", 1),
			want:   `removes exported symbol "func (*Config).Validate"`,
		},
		{
			name:   "syntax_error_in_modified",
			newSrc: "package sample\nfunc Broken(",
			want:   "failed to parse modified Go source",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			vs := VerifyPatchSurfaceConservation(baseSrc, tc.newSrc, "internal/sample/run.go")
			if len(vs) == 0 {
				t.Fatalf("expected violation for %s, got none", tc.name)
			}
			v := vs[0]
			if v.Rule != "guard.patch_surface_conservation" || v.Reason != diag.ReasonSemanticDrift {
				t.Fatalf("unexpected violation metadata: %+v", v)
			}
			if !strings.Contains(v.Message, tc.want) {
				t.Fatalf("message %q does not contain %q", v.Message, tc.want)
			}
		})
	}
}

func TestVerifyWriteScopeContainment(t *testing.T) {
	t.Parallel()

	allowed := []string{"internal/guard/semantics.go", "internal/guard/semantics_test.go"}
	if vs := VerifyWriteScopeContainment(allowed, []string{"./internal/guard/semantics.go"}); len(vs) != 0 {
		t.Fatalf("expected 0 violations for in-scope path, got: %+v", vs)
	}

	vs := VerifyWriteScopeContainment(allowed, []string{"internal/guard/semantics.go", "cmd/galdra/main.go", "../outside.go"})
	if len(vs) != 2 {
		t.Fatalf("expected 2 out-of-scope violations, got %d: %+v", len(vs), vs)
	}
	for _, v := range vs {
		if v.Rule != "guard.write_scope_containment" || v.Reason != diag.ReasonSemanticDrift {
			t.Fatalf("unexpected violation: %+v", v)
		}
	}
}

func TestVerifyStaleBaseCAS(t *testing.T) {
	t.Parallel()

	if err := VerifyStaleBaseCAS("aaa111", " aaa111 ", "bbb222", "bbb222"); err != nil {
		t.Fatalf("expected nil on matching CAS SHAs, got %v", err)
	}

	cases := []struct {
		name     string
		expMain  string
		actMain  string
		expHead  string
		actHead  string
		wantText string
	}{
		{name: "empty_expected_main", expMain: "", actMain: "aaa", expHead: "bbb", actHead: "bbb", wantText: "non-empty"},
		{name: "empty_actual_head", expMain: "aaa", actMain: "aaa", expHead: "bbb", actHead: "  ", wantText: "non-empty"},
		{name: "stale_main_drift", expMain: "aaa111", actMain: "ccc333", expHead: "bbb222", actHead: "bbb222", wantText: "canonical main drifted"},
		{name: "stale_head_drift", expMain: "aaa111", actMain: "aaa111", expHead: "bbb222", actHead: "ddd444", wantText: "branch HEAD drifted"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := VerifyStaleBaseCAS(tc.expMain, tc.actMain, tc.expHead, tc.actHead)
			if err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
			var de *diag.Error
			if !errors.As(err, &de) {
				t.Fatalf("expected *diag.Error, got %T: %v", err, err)
			}
			if de.Reason != diag.ReasonStaleBase || de.ExitCode() != diag.ExitContract {
				t.Fatalf("got reason=%q exit=%d, want reason=%q exit=%d", de.Reason, de.ExitCode(), diag.ReasonStaleBase, diag.ExitContract)
			}
			if !strings.Contains(de.Message, tc.wantText) {
				t.Fatalf("message %q does not contain %q", de.Message, tc.wantText)
			}
		})
	}
}
