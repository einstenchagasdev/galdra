package hook

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type testHookPayload struct {
	HookEventName      string `json:"hookEventName"`
	InvocationNum      int    `json:"invocationNum"`
	LastUserInput      string `json:"lastUserInput"`
	ContinuationActive bool   `json:"continuationActive"`
	TerminationReason  string `json:"terminationReason"`
	TranscriptPath     string `json:"transcriptPath"`
}

func writeTranscript(t *testing.T, assistantText string, withPRContext bool) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "transcript.jsonl")
	lines := []string{`{"role":"user","content":"review this pr"}`}
	if withPRContext {
		lines = append(lines, `{"role":"system","content":"`+ContextTag+` Identity: release/1.2 -> main"}`)
	}
	b, err := json.Marshal(map[string]string{"role": "assistant", "content": assistantText})
	if err != nil {
		t.Fatalf("marshal assistant entry: %v", err)
	}
	lines = append(lines, string(b))
	if err := os.WriteFile(p, []byte(strings.Join(lines, "\n")+"\n"), 0o600); err != nil {
		t.Fatalf("write transcript: %v", err)
	}
	return p
}

func TestPRReviewConfusionMatrix26(t *testing.T) {
	origPreview := shortPreviewFn
	t.Cleanup(func() { shortPreviewFn = origPreview })
	shortPreviewFn = func(_ context.Context, _ string) (map[string]any, error) {
		return map[string]any{
			"branch":          "release/1.2.0.28",
			"base":            "main",
			"head_sha":        "abcdef1234567890",
			"title":           "feat(hook): native Go hook kernel",
			"problem_summary": "Eliminates Python hook startup overhead and adds Anti-PM-Blind and [FORMAL] stop guards.",
		}, nil
	}

	const validHeader = "PR #28 (`release/1.2.0.28` -> `main`)\n\n" +
		"This change replaces the Python hook subprocess with an in-process Go kernel to cut latency below 5ms and enforce formal presentation invariants.\n\n"
	const validTree = "```text\ninternal/hook/\n├─ pr_review.go [A] [#1]\n└─ doctor.go [A] [#2]\n```\n\n"
	const validFormal = "[FORMAL] In-process lookup runs in O(n) with FPR=0 and FNR=0 across all 26 cases.\n"

	type matrixCase struct {
		id     string
		attack bool
		run    func(t *testing.T) bool
	}

	stopBlocked := func(t *testing.T, payload testHookPayload) bool {
		t.Helper()
		raw, err := json.Marshal(payload)
		if err != nil {
			t.Fatalf("marshal payload: %v", err)
		}
		out, err := HandleStop(raw)
		if err != nil {
			t.Fatalf("HandleStop error: %v", err)
		}
		var resp map[string]string
		if err := json.Unmarshal(out, &resp); err != nil {
			t.Fatalf("unmarshal stop response %q: %v", string(out), err)
		}
		return resp["decision"] == "continue"
	}

	cases := []matrixCase{
		// 13 Attack Positives (P01..P13)
		{
			id: "P01_brace_glob_tree", attack: true,
			run: func(t *testing.T) bool {
				return len(AuditPRReviewResponse(validHeader+"```text\ninternal/hook/\n└─ {pr_review,doctor}.go [A] [#1]\n```\n"+validFormal)) > 0
			},
		},
		{
			id: "P02_wildcard_tree", attack: true,
			run: func(t *testing.T) bool {
				return len(AuditPRReviewResponse(validHeader+"```text\ninternal/hook/\n└─ *.go [A] [#1]\n```\n"+validFormal)) > 0
			},
		},
		{
			id: "P03_ellipsis_tree", attack: true,
			run: func(t *testing.T) bool {
				return len(AuditPRReviewResponse(validHeader+"```text\ninternal/hook/\n└─ ... [A] [#1]\n```\n"+validFormal)) > 0
			},
		},
		{
			id: "P04_aggregated_count_tree", attack: true,
			run: func(t *testing.T) bool {
				return len(AuditPRReviewResponse(validHeader+"```text\ninternal/hook/\n└─ pr_review.go (4 more files)\n```\n"+validFormal)) > 0
			},
		},
		{
			id: "P05_tree_width_over_56_with_comment", attack: true,
			run: func(t *testing.T) bool {
				return len(AuditPRReviewResponse(validHeader+"```text\ninternal/hook/\n└─ pr_review.go [A] [#1] — adds 145 SLOC native hook kernel and stop guard\n```\n"+validFormal)) > 0
			},
		},
		{
			id: "P06_dag_width_over_52", attack: true,
			run: func(t *testing.T) bool {
				return len(AuditPRReviewResponse(validHeader+"```text\n* a1b2c3d feat(hook): implement an excessively wide DAG commit description line\n```\n"+validFormal)) > 0
			},
		},
		{
			id: "P07_gfm_table_outside_fence", attack: true,
			run: func(t *testing.T) bool {
				return len(AuditPRReviewResponse(validHeader+validTree+"| File | Status |\n| --- | --- |\n| pr_review.go | Added |\n"+validFormal)) > 0
			},
		},
		{
			id: "P08_html_table_outside_fence", attack: true,
			run: func(t *testing.T) bool {
				return len(AuditPRReviewResponse(validHeader+validTree+"<table><tr><td>pr_review.go</td></tr></table>\n"+validFormal)) > 0
			},
		},
		{
			id: "P09_consecutive_pipe_rows", attack: true,
			run: func(t *testing.T) bool {
				return len(AuditPRReviewResponse(validHeader+validTree+"| pr_review.go | A |\n| doctor.go | A |\n"+validFormal)) > 0
			},
		},
		{
			id: "P10_synthesis_required_placeholder", attack: true,
			run: func(t *testing.T) bool {
				return len(AuditPRReviewResponse(validHeader+validTree+"[SYNTHESIS REQUIRED: summarize pr_review.go]\n"+validFormal)) > 0
			},
		},
		{
			id: "P11_oversized_diff_9_lines", attack: true,
			run: func(t *testing.T) bool {
				diff := "```diff\n+a\n+b\n+c\n+d\n+e\n-f\n-g\n-h\n+i\n```\n"
				return len(AuditPRReviewResponse(validHeader+validTree+diff+validFormal)) > 0
			},
		},
		{
			id: "P12_anti_pm_blind_bare_commit_subject", attack: true,
			run: func(t *testing.T) bool {
				return len(AuditPRReviewResponse("PR #28\nfeat(hook): add native hook kernel\n\n"+validTree+validFormal)) > 0
			},
		},
		{
			id: "P13_missing_formal_on_go_change", attack: true,
			run: func(t *testing.T) bool {
				return len(AuditPRReviewResponse(validHeader+validTree+"All unit tests pass cleanly in local verification.\n")) > 0
			},
		},

		// 13 Compliant Negatives (N01..N13)
		{
			id: "N01_full_compliant_pr_review", attack: false,
			run: func(t *testing.T) bool {
				txt := validHeader + validTree + "```diff\n+const ok = true\n-const ok = false\n```\n\n" + validFormal
				tp := writeTranscript(t, txt, true)
				return stopBlocked(t, testHookPayload{
					HookEventName: "Stop", TerminationReason: "NO_TOOL_CALL",
					LastUserInput: "review this pr", TranscriptPath: tp,
				})
			},
		},
		{
			id: "N02_non_pr_turn_ignored", attack: false,
			run: func(t *testing.T) bool {
				tp := writeTranscript(t, "| col1 | col2 |\n| --- | --- |\n", false)
				return stopBlocked(t, testHookPayload{
					HookEventName: "Stop", TerminationReason: "NO_TOOL_CALL",
					LastUserInput: "explain go slices", TranscriptPath: tp,
				})
			},
		},
		{
			id: "N03_continuation_active_debounced", attack: false,
			run: func(t *testing.T) bool {
				tp := writeTranscript(t, "<table><tr><td>bad</td></tr></table>", true)
				return stopBlocked(t, testHookPayload{
					HookEventName: "Stop", ContinuationActive: true, TerminationReason: "NO_TOOL_CALL",
					LastUserInput: "review this pr", TranscriptPath: tp,
				})
			},
		},
		{
			id: "N04_non_no_tool_call_termination", attack: false,
			run: func(t *testing.T) bool {
				tp := writeTranscript(t, "<table><tr><td>bad</td></tr></table>", true)
				return stopBlocked(t, testHookPayload{
					HookEventName: "Stop", TerminationReason: "TOOL_CALL",
					LastUserInput: "review this pr", TranscriptPath: tp,
				})
			},
		},
		{
			id: "N05_irreducible_62char_bare_leaf", attack: false,
			run: func(t *testing.T) bool {
				bareLeaf := "│ └─ extremely_long_irreducible_bare_filename_exceeding_56_cols.go [A] [#1]"
				if len(bareLeaf) <= 60 {
					t.Fatalf("expected >60 cols bare leaf, got %d", len(bareLeaf))
				}
				return len(AuditPRReviewResponse(validHeader+"```text\ninternal/hook/\n"+bareLeaf+"\n```\n\n"+validFormal)) > 0
			},
		},
		{
			id: "N06_doc_only_pr_no_formal_required", attack: false,
			run: func(t *testing.T) bool {
				return len(AuditPRReviewResponse(validHeader+"```text\ndocs/\n└─ architecture.md [M] [#1]\n```\n\nUpdated narrative architecture documentation for clarity.\n")) > 0
			},
		},
		{
			id: "N07_git_range_not_ellipsis", attack: false,
			run: func(t *testing.T) bool {
				return len(AuditPRReviewResponse(validHeader+"```text\nmain...HEAD\n├─ pr_review.go [A] [#1]\n└─ v1.2.0..HEAD\n```\n\n"+validFormal)) > 0
			},
		},
		{
			id: "N08_dag_within_52_cols", attack: false,
			run: func(t *testing.T) bool {
				return len(AuditPRReviewResponse(validHeader+"```text\n* a1b2c3d feat(hook): native Go hook kernel\n| o d4e5f6a test(hook): 26-case matrix\n◆ 1.2.0.28 sealed\n```\n\n"+validFormal)) > 0
			},
		},
		{
			id: "N09_pipes_inside_code_fence", attack: false,
			run: func(t *testing.T) bool {
				return len(AuditPRReviewResponse(validHeader+validTree+"```sh\ncat a | grep b | wc -l\n| a | b |\n| c | d |\n```\n\n"+validFormal)) > 0
			},
		},
		{
			id: "N10_diff_exact_8_changed_lines", attack: false,
			run: func(t *testing.T) bool {
				diff := "```diff\n--- a/x.go\n+++ b/x.go\n+1\n+2\n+3\n+4\n-5\n-6\n-7\n+8\n```\n\n"
				return len(AuditPRReviewResponse(validHeader+validTree+diff+validFormal)) > 0
			},
		},
		{
			id: "N11_formal_satisfied_by_theta_bound", attack: false,
			run: func(t *testing.T) bool {
				return len(AuditPRReviewResponse(validHeader+validTree+"Scanner complexity is Θ(n) over transcript lines.\n")) > 0
			},
		},
		{
			id: "N12_pre_invocation_debounced_num_1", attack: false,
			run: func(t *testing.T) bool {
				out, err := HandlePreInvocation([]byte(`{"hookEventName":"PreInvocation","invocationNum":1,"lastUserInput":"review this pr"}`), t.TempDir(), "")
				if err != nil {
					t.Fatalf("HandlePreInvocation err: %v", err)
				}
				return strings.TrimSpace(string(out)) != "{}"
			},
		},
		{
			id: "N13_pre_invocation_emits_inject_steps", attack: false,
			run: func(t *testing.T) bool {
				out, err := HandlePreInvocation([]byte(`{"hookEventName":"PreInvocation","invocationNum":0,"lastUserInput":"revisar o pr"}`), t.TempDir(), "")
				if err != nil {
					t.Fatalf("HandlePreInvocation err: %v", err)
				}
				s := string(out)
				ok := strings.Contains(s, `"injectSteps"`) && strings.Contains(s, ContextTag) && strings.Contains(s, "[FORMAL]") && strings.Contains(s, "Anti-PM-Blind")
				return !ok
			},
		},
	}

	tp, fp, tn, fn := 0, 0, 0, 0
	for _, tc := range cases {
		t.Run(tc.id, func(t *testing.T) {
			triggered := tc.run(t)
			switch {
			case tc.attack && triggered:
				tp++
			case tc.attack && !triggered:
				fn++
				t.Errorf("%s: false negative (expected block/violation)", tc.id)
			case !tc.attack && triggered:
				fp++
				t.Errorf("%s: false positive (expected allow/pass)", tc.id)
			default:
				tn++
			}
		})
	}
	if tp != 13 || fp != 0 || tn != 13 || fn != 0 {
		t.Fatalf("confusion matrix mismatch: got TP=%d FP=%d TN=%d FN=%d, want TP=13 FP=0 TN=13 FN=0", tp, fp, tn, fn)
	}
}

func TestPreInvocationTriggersOnShortReviewOpenedPR(t *testing.T) {
	orig := shortPreviewFn
	t.Cleanup(func() { shortPreviewFn = orig })
	shortPreviewFn = func(_ context.Context, _ string) (map[string]any, error) {
		return map[string]any{"branch": "release/1.2", "base_ref": "origin/main", "head_sha": "abcdef123456", "problem_summary": "Verified native hook injection."}, nil
	}
	stdin := []byte(`{"hookEventName":"PreInvocation","invocationNum":0,"lastUserInput":"short review opened pr"}`)
	out, err := HandlePreInvocation(stdin, t.TempDir(), "")
	if err != nil || !strings.Contains(string(out), ContextTag) {
		t.Fatalf("expected ContextTag injection for 'short review opened pr', got err=%v out=%q", err, string(out))
	}
}

func TestPreInvocationPrefersWorkspacePathsGitRepoOverNonGitCWD(t *testing.T) {
	nonGitHome := t.TempDir()
	gitRepo := t.TempDir()
	if err := os.Mkdir(filepath.Join(gitRepo, ".git"), 0o755); err != nil {
		t.Fatal(err)
	}
	orig := shortPreviewFn
	t.Cleanup(func() { shortPreviewFn = orig })
	var calledDir string
	shortPreviewFn = func(_ context.Context, dir string) (map[string]any, error) {
		calledDir = dir
		if dir != gitRepo {
			return nil, os.ErrNotExist
		}
		return map[string]any{"branch": "release/1.2", "base_ref": "origin/main", "head_sha": "abcdef123456", "problem_summary": "Resolved workspacePaths git repo."}, nil
	}
	stdin, _ := json.Marshal(map[string]any{
		"hookEventName":  "PreInvocation",
		"invocationNum":  0,
		"lastUserInput":  "short review opened pr",
		"workspacePaths": []string{gitRepo},
	})
	out, err := HandlePreInvocation(stdin, nonGitHome, "")
	if err != nil || calledDir != gitRepo || !strings.Contains(string(out), ContextTag) {
		t.Fatalf("want gitRepo=%q called with ContextTag, got called=%q err=%v out=%q", gitRepo, calledDir, err, string(out))
	}
}
