package guard

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/brontesiastudio/galdra/internal/diag"
)

// ProblemOriginKind classifies the proven origin of a resolved problem.
type ProblemOriginKind string

const (
	OriginOwn        ProblemOriginKind = "own"
	OriginThirdParty ProblemOriginKind = "third_party"
	OriginUpstream   ProblemOriginKind = "upstream"
)

// OriginWitness holds the verifiable external reference and reporter for non-own origins.
type OriginWitness struct {
	Ref      string `json:"ref"`
	Reporter string `json:"reporter,omitempty"`
}

// ProblemOrigin is a parsed, invariant-verified problem origin ("Parse, Don't Validate").
type ProblemOrigin struct {
	Kind    ProblemOriginKind `json:"kind"`
	Witness *OriginWitness    `json:"witness,omitempty"`
}

var (
	thirdPartyRefRe = regexp.MustCompile(`^((issue:|adopter:)?#[0-9]+|https?://\S+)$`)
	upstreamRefRe   = regexp.MustCompile(`^(CVE-[0-9]{4}-[0-9]+|GHSA-[a-z0-9-]+|upstream:\S+)$`)
)

// ParseProblemOrigin parses and enforces witness invariants for problem origin classification.
func ParseProblemOrigin(rawKind, witnessRef, reporter string, maintainers []string) (ProblemOrigin, error) {
	kind := ProblemOriginKind(strings.TrimSpace(rawKind))
	ref, rep := strings.TrimSpace(witnessRef), strings.TrimSpace(reporter)
	switch kind {
	case OriginOwn:
		return ProblemOrigin{Kind: OriginOwn}, nil
	case OriginThirdParty:
		if !thirdPartyRefRe.MatchString(ref) {
			return ProblemOrigin{}, diag.Contract("guard", diag.ReasonOriginUnwitnessed, fmt.Sprintf("third_party origin requires witness matching issue/adopter/#N or URL, got %q", ref))
		}
		if rep == "" {
			return ProblemOrigin{}, diag.Contract("guard", diag.ReasonOriginUnwitnessed, "third_party origin requires non-empty external reporter")
		}
		for _, m := range maintainers {
			if strings.EqualFold(rep, strings.TrimSpace(m)) {
				return ProblemOrigin{}, diag.Contract("guard", diag.ReasonOriginUnwitnessed, fmt.Sprintf("third_party reporter %q matches repository maintainer", rep))
			}
		}
		return ProblemOrigin{Kind: OriginThirdParty, Witness: &OriginWitness{Ref: ref, Reporter: rep}}, nil
	case OriginUpstream:
		if !upstreamRefRe.MatchString(ref) {
			return ProblemOrigin{}, diag.Contract("guard", diag.ReasonOriginUnwitnessed, fmt.Sprintf("upstream origin requires CVE/GHSA/upstream: witness, got %q", ref))
		}
		return ProblemOrigin{Kind: OriginUpstream, Witness: &OriginWitness{Ref: ref, Reporter: rep}}, nil
	default:
		return ProblemOrigin{}, diag.Contract("guard", diag.ReasonOriginUnwitnessed, fmt.Sprintf("unknown problem origin kind %q (expected own, third_party, or upstream)", rawKind))
	}
}

// ExtractExportedGoSurface parses Go source and returns canonical signatures of all exported
// functions, methods, types, constants, and variables, ignoring unexported identifiers and comments.
func ExtractExportedGoSurface(src string) (map[string]string, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, "", src, 0)
	if err != nil {
		return nil, err
	}
	surface := make(map[string]string)
	for _, decl := range file.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			if !d.Name.IsExported() {
				continue
			}
			cp := *d
			cp.Doc, cp.Body = nil, nil
			sig, err := formatASTNode(fset, &cp)
			if err != nil {
				return nil, err
			}
			key := "func " + d.Name.Name
			if d.Recv != nil && len(d.Recv.List) > 0 {
				recvType, err := formatASTNode(fset, d.Recv.List[0].Type)
				if err != nil {
					return nil, err
				}
				key = fmt.Sprintf("func (%s).%s", recvType, d.Name.Name)
			}
			surface[key] = sig
		case *ast.GenDecl:
			if err := extractGenDeclSurface(fset, d, surface); err != nil {
				return nil, err
			}
		}
	}
	return surface, nil
}

func extractGenDeclSurface(fset *token.FileSet, d *ast.GenDecl, surface map[string]string) error {
	for _, spec := range d.Specs {
		switch s := spec.(type) {
		case *ast.TypeSpec:
			if !s.Name.IsExported() {
				continue
			}
			cp := *s
			cp.Doc, cp.Comment = nil, nil
			sig, err := formatASTNode(fset, &ast.GenDecl{Tok: token.TYPE, Specs: []ast.Spec{&cp}})
			if err != nil {
				return err
			}
			surface["type "+s.Name.Name] = sig
		case *ast.ValueSpec:
			prefix := "var"
			if d.Tok == token.CONST {
				prefix = "const"
			}
			for i, ident := range s.Names {
				if !ident.IsExported() {
					continue
				}
				single := &ast.ValueSpec{Names: []*ast.Ident{ident}, Type: s.Type}
				if i < len(s.Values) && (d.Tok == token.CONST || s.Type == nil) {
					single.Values = []ast.Expr{s.Values[i]}
				}
				sig, err := formatASTNode(fset, &ast.GenDecl{Tok: d.Tok, Specs: []ast.Spec{single}})
				if err != nil {
					return err
				}
				surface[prefix+" "+ident.Name] = sig
			}
		}
	}
	return nil
}

func formatASTNode(fset *token.FileSet, node any) (string, error) {
	var buf bytes.Buffer
	if err := format.Node(&buf, fset, node); err != nil {
		return "", err
	}
	return strings.TrimSpace(buf.String()), nil
}

// VerifyPatchSurfaceConservation enforces that a .c patch neither introduces net-new exported
// symbols nor alters/removes existing exported Go signatures.
func VerifyPatchSurfaceConservation(oldSrc, newSrc, filePath string) []Violation {
	cleanPath := normalizeRelPath(filePath)
	const rule = "guard.patch_surface_conservation"
	oldSurf, err := ExtractExportedGoSurface(oldSrc)
	if err != nil {
		return []Violation{driftViolation(rule, cleanPath, fmt.Sprintf("failed to parse baseline Go source: %v", err))}
	}
	newSurf, err := ExtractExportedGoSurface(newSrc)
	if err != nil {
		return []Violation{driftViolation(rule, cleanPath, fmt.Sprintf("failed to parse modified Go source: %v", err))}
	}
	keys := make([]string, 0, len(oldSurf)+len(newSurf))
	for k := range oldSurf {
		keys = append(keys, k)
	}
	for k := range newSurf {
		if _, ok := oldSurf[k]; !ok {
			keys = append(keys, k)
		}
	}
	slices.Sort(keys)

	var violations []Violation
	for _, k := range keys {
		oldSig, inOld := oldSurf[k]
		newSig, inNew := newSurf[k]
		switch {
		case !inOld && inNew:
			violations = append(violations, driftViolation(rule, cleanPath, fmt.Sprintf(".c patch introduces net-new exported symbol %q", k)))
		case inOld && !inNew:
			violations = append(violations, driftViolation(rule, cleanPath, fmt.Sprintf(".c patch removes exported symbol %q", k)))
		case oldSig != newSig:
			violations = append(violations, driftViolation(rule, cleanPath, fmt.Sprintf(".c patch modifies exported signature of %q", k)))
		}
	}
	return violations
}

// VerifyWriteScopeContainment rejects any touched file path outside the frozen allowed scope.
func VerifyWriteScopeContainment(allowed, touched []string) []Violation {
	allowedSet := make(map[string]struct{}, len(allowed))
	for _, p := range allowed {
		if norm := normalizeRelPath(p); norm != "" && norm != "." {
			allowedSet[norm] = struct{}{}
		}
	}
	var violations []Violation
	for _, p := range touched {
		norm := normalizeRelPath(p)
		if _, ok := allowedSet[norm]; !ok {
			violations = append(violations, driftViolation("guard.write_scope_containment", norm, fmt.Sprintf("touched path %q is outside frozen write_scope", norm)))
		}
	}
	return violations
}

// VerifyStaleBaseCAS enforces Compare-And-Swap SHA freshness for canonical main and branch HEAD.
func VerifyStaleBaseCAS(expectedMainSHA, actualMainSHA, expectedHeadSHA, actualHeadSHA string) error {
	expMain, actMain := strings.TrimSpace(expectedMainSHA), strings.TrimSpace(actualMainSHA)
	expHead, actHead := strings.TrimSpace(expectedHeadSHA), strings.TrimSpace(actualHeadSHA)
	if expMain == "" || actMain == "" || expHead == "" || actHead == "" {
		return diag.Contract("guard", diag.ReasonStaleBase, "stale-base CAS requires non-empty expected/actual main and HEAD SHAs")
	}
	if actMain != expMain {
		return diag.Contract("guard", diag.ReasonStaleBase, fmt.Sprintf("canonical main drifted: actual %q != expected %q", actMain, expMain))
	}
	if actHead != expHead {
		return diag.Contract("guard", diag.ReasonStaleBase, fmt.Sprintf("branch HEAD drifted: actual %q != expected %q", actHead, expHead))
	}
	return nil
}

func driftViolation(rule, relPath, msg string) Violation {
	return Violation{Rule: rule, Reason: diag.ReasonSemanticDrift, Path: relPath, Message: msg}
}

func normalizeRelPath(p string) string {
	trimmed := strings.TrimSpace(p)
	if trimmed == "" {
		return ""
	}
	return path.Clean(filepath.ToSlash(trimmed))
}

// extractStgWriteScope parses concrete repository-relative paths declared under a
// fenced `write_scope:` block inside a frozen step contract (-stg.md). Returns ok=false
// when no write_scope section is present or when wildcard globs defer containment.
func extractStgWriteScope(content string) (paths []string, hasConcrete bool) {
	lines := strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n")
	inWrite := false
	for _, raw := range lines {
		trimmed := strings.TrimSpace(raw)
		if !inWrite {
			if trimmed == "write_scope:" {
				inWrite = true
			}
			continue
		}
		if trimmed == "" || strings.HasPrefix(trimmed, "```") || strings.HasPrefix(trimmed, "## ") || strings.HasSuffix(trimmed, ":") {
			break
		}
		trimmed = strings.TrimPrefix(trimmed, "- ")
		trimmed = strings.Trim(strings.TrimSpace(trimmed), "`\"'")
		if trimmed == "" {
			continue
		}
		if strings.ContainsAny(trimmed, "*?[") {
			return nil, false
		}
		paths = append(paths, normalizeRelPath(trimmed))
	}
	return paths, len(paths) > 0
}
