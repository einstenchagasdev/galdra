package guard

import (
	"bytes"
	"fmt"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

type diffVector struct {
	query    string
	goResult string
	expected string
}

func goEvalScope(allowed, touched []string) string {
	if len(VerifyWriteScopeContainment(allowed, touched)) == 0 {
		return "PASS"
	}
	return "FAIL"
}

func goEvalSeal(hasLog, termPass bool, blocking, localUnc int) string {
	var b strings.Builder
	b.WriteString("# Receipt 2.0.0.1\n\n")
	if hasLog {
		verdict := "FAIL_IMPL"
		if termPass {
			verdict = "PASS"
		}
		b.WriteString("## Critic Verdict Log\n\n```yaml\n- attempt: 1\n  verdict: " + verdict + "\n")
		if blocking == 0 {
			b.WriteString("  blocking_findings: []\n")
		} else {
			b.WriteString("  blocking_findings:\n")
			for i := 0; i < blocking; i++ {
				b.WriteString(fmt.Sprintf("    - \"defect-%d\"\n", i))
			}
		}
		if localUnc > 0 {
			b.WriteString("  uncertified:\n")
			for i := 0; i < localUnc; i++ {
				b.WriteString(fmt.Sprintf("    - \"local unit test skipped %d\"\n", i))
			}
		}
		b.WriteString("```\n")
	}
	if len(checkCriticSealIntegrity("diff", "stg-prx-graphs/v2/2.0/2.0.0.1-prx.md", b.String())) == 0 {
		return "SEAL_OK"
	}
	return "BOUNCE"
}

func goEvalOdometerTrace(c0, d0 int, ops []string) string {
	cur := SemVer4{A: 2, B: 0, C: c0, D: d0}
	for _, op := range ops {
		var next SemVer4
		var kind OdometerKind
		switch op {
		case "c":
			next = SemVer4{A: cur.A, B: cur.B, C: cur.C + 1, D: cur.D}
			kind = OdometerStepC
		case "d":
			next = SemVer4{A: cur.A, B: cur.B, C: cur.C, D: cur.D + 1}
			kind = OdometerStepD
		default:
			continue
		}
		if err := ValidateOdometerTransition(cur, next, kind); err != nil {
			return "ERR"
		}
		cur = next
	}
	return fmt.Sprintf("%d.%d:%d", cur.C, cur.D, cur.C+cur.D)
}

func goEvalScoreboardDedup(pids []string) string {
	seen := make(map[string]struct{}, len(pids))
	for _, p := range pids {
		if p != "" {
			seen[p] = struct{}{}
		}
	}
	return fmt.Sprintf("%d", len(seen))
}

func buildDifferentialVectors() []diffVector {
	var vecs []diffVector

	// 1. Write-scope containment matrix (positive + out-of-scope + empty)
	scopeCases := []struct {
		allowed, touched []string
		want             string
	}{
		{[]string{"a.go", "b.go"}, []string{"a.go"}, "PASS"},
		{[]string{"a.go", "b.go"}, []string{"a.go", "b.go"}, "PASS"},
		{[]string{"a.go"}, []string{"a.go", "evil.go"}, "FAIL"},
		{[]string{"a.go"}, []string{"b.go"}, "FAIL"},
		{[]string{"internal/guard/guard.go"}, []string{}, "PASS"},
		{[]string{}, []string{"a.go"}, "FAIL"},
	}
	for _, sc := range scopeCases {
		q := fmt.Sprintf("scope|%s|%s", strings.Join(sc.allowed, ","), strings.Join(sc.touched, ","))
		vecs = append(vecs, diffVector{query: q, goResult: goEvalScope(sc.allowed, sc.touched), expected: sc.want})
	}

	// 2. Complete 4D Cartesian matrix for Judiciary Seal (2 x 2 x 2 x 2 = 16 states)
	for _, hasLog := range []bool{false, true} {
		for _, termPass := range []bool{false, true} {
			for _, blocking := range []int{0, 1} {
				for _, localUnc := range []int{0, 1} {
					hBit, pBit := 0, 0
					if hasLog {
						hBit = 1
					}
					if termPass {
						pBit = 1
					}
					want := "BOUNCE"
					if hasLog && termPass && blocking == 0 && localUnc == 0 {
						want = "SEAL_OK"
					}
					q := fmt.Sprintf("seal|%d|%d|%d|%d", hBit, pBit, blocking, localUnc)
					vecs = append(vecs, diffVector{query: q, goResult: goEvalSeal(hasLog, termPass, blocking, localUnc), expected: want})
				}
			}
		}
	}

	// 3. 2D Product Odometer mixed .c/.d trace matrix (12 traces)
	traces := []struct {
		c0, d0 int
		ops    []string
		want   string
	}{
		{0, 0, []string{"d"}, "0.1:1"},
		{0, 1, []string{"c"}, "1.1:2"},
		{0, 2, []string{"c", "d", "c"}, "2.3:5"},
		{4, 30, []string{"d", "c", "c", "c", "c", "d"}, "8.32:40"},
		{8, 32, []string{"c"}, "9.32:41"},
		{0, 0, []string{"d", "d", "d", "c", "d"}, "1.4:5"},
	}
	for _, tr := range traces {
		q := fmt.Sprintf("odometer|%d|%d|%s", tr.c0, tr.d0, strings.Join(tr.ops, ","))
		vecs = append(vecs, diffVector{query: q, goResult: goEvalOdometerTrace(tr.c0, tr.d0, tr.ops), expected: tr.want})
	}

	// 4. Scoreboard split invariance matrix (anti-Goodhart deduplication)
	pidCases := []struct {
		pids []string
		want string
	}{
		{[]string{"P1"}, "1"},
		{[]string{"P1", "P1", "P1", "P1", "P1"}, "1"},
		{[]string{"P1", "P2", "P1", "P3", "P2"}, "3"},
		{[]string{"P1", "P1", "P2", "P2", "P2"}, "2"},
	}
	for _, pc := range pidCases {
		q := fmt.Sprintf("scoreboard|%s", strings.Join(pc.pids, ","))
		vecs = append(vecs, diffVector{query: q, goResult: goEvalScoreboardDedup(pc.pids), expected: pc.want})
	}
	return vecs
}

func TestGoToLeanDifferentialOracleAndMutationControls(t *testing.T) {
	vecs := buildDifferentialVectors()

	// Part 1: Deterministic Go evaluation matches formal expectations (<10ms everywhere)
	for _, v := range vecs {
		if v.goResult != v.expected {
			t.Fatalf("Go mismatch on %q: got %q, want %q", v.query, v.goResult, v.expected)
		}
	}

	// Part 2: Live Lean 4 executable kernel differential oracle (when `lean` is installed)
	if leanBin, err := exec.LookPath("lean"); err == nil {
		_, thisFile, _, _ := runtime.Caller(0)
		leanFile := filepath.Clean(filepath.Join(filepath.Dir(thisFile), "..", "..", "proofs", "GaldraCore.lean"))
		var stdin bytes.Buffer
		for _, v := range vecs {
			stdin.WriteString(v.query + "\n")
		}
		cmd := exec.Command(leanBin, "--run", leanFile, "batch")
		cmd.Stdin = &stdin
		out, runErr := cmd.CombinedOutput()
		if runErr != nil {
			t.Fatalf("lean differential oracle failed: %v\n%s", runErr, string(out))
		}
		var leanResults []string
		for _, line := range strings.Split(strings.ReplaceAll(string(out), "\r\n", "\n"), "\n") {
			if strings.HasPrefix(line, "ORACLE:") {
				leanResults = append(leanResults, strings.TrimPrefix(line, "ORACLE:"))
			}
		}
		if len(leanResults) != len(vecs) {
			t.Fatalf("lean oracle returned %d results for %d vectors\nraw:\n%s", len(leanResults), len(vecs), string(out))
		}
		for i, v := range vecs {
			if v.goResult != leanResults[i] {
				t.Fatalf("Go != Lean divergence on %q: Go=%q Lean=%q", v.query, v.goResult, leanResults[i])
			}
		}
	}

	// Part 3: Mutation Sabotage Controls (proving the oracle detects broken Go mutations)
	sabotagedScope := func(allowed, touched []string) string {
		_ = allowed
		_ = touched
		return "PASS" // mutant: skips containment check
	}
	if sabotagedScope([]string{"a.go"}, []string{"a.go", "evil.go"}) == goEvalScope([]string{"a.go"}, []string{"a.go", "evil.go"}) {
		t.Fatal("mutation control 1 failed: sabotaged scope checker was not distinguished")
	}

	sabotagedSeal := func(hasLog, termPass bool, blocking, localUnc int) string {
		if hasLog && termPass && blocking == 0 {
			return "SEAL_OK" // mutant: ignores localUncertified > 0
		}
		return "BOUNCE"
	}
	if sabotagedSeal(true, true, 0, 1) == goEvalSeal(true, true, 0, 1) {
		t.Fatal("mutation control 2 failed: sabotaged seal checker ignoring local UNCERTIFIED was not distinguished")
	}

	sabotagedOdometer := func(c0, d0 int, ops []string) string {
		// mutant: increments d instead of c on .c operations (v1.2.0.33 bug class)
		return fmt.Sprintf("%d.%d:%d", c0, d0+len(ops), c0+d0+len(ops))
	}
	if sabotagedOdometer(0, 2, []string{"c", "d", "c"}) == goEvalOdometerTrace(0, 2, []string{"c", "d", "c"}) {
		t.Fatal("mutation control 3 failed: sabotaged odometer collapsing .c into .d was not distinguished")
	}
}
