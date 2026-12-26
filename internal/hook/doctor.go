package hook

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// DoctorCheck represents one programmatic verification probe in hook doctor.
type DoctorCheck struct {
	Name   string `json:"name"`
	Status string `json:"status"`
	Detail string `json:"detail,omitempty"`
}

// HookDoctorReport captures the 10 programmatic checks for hooks.json and lifecycle drift.
type HookDoctorReport struct {
	OK         bool          `json:"ok"`
	Command    string        `json:"command"`
	Client     string        `json:"client"`
	HooksFile  string        `json:"hooks_file"`
	Checks     []DoctorCheck `json:"checks"`
	Violations []string      `json:"violations,omitempty"`
}

var canonicalHookEvents = map[string]bool{
	"SessionStart": true, "PreInvocation": true, "PostInvocation": true,
	"PreToolUse": true, "PostToolUse": true, "Stop": true,
}

var retiredGaldraArtifacts = []string{"galdra-pr-review-hook.py", "galdra_harness_guard.py", "test-pr-review-hook.sh"}

type hookHandlerEntry struct {
	Type    string `json:"type"`
	Command string `json:"command"`
}

type hookGroupEntry struct {
	Matcher string             `json:"matcher"`
	Type    string             `json:"type"`
	Command string             `json:"command"`
	Hooks   []hookHandlerEntry `json:"hooks"`
}

type namedHookBlock struct {
	source, name string
	nested       bool
	events       map[string]json.RawMessage
}

func parseHooksBlocks(path, source string) ([]namedHookBlock, string, []byte, error) {
	raw, err := os.ReadFile(path)
	var top map[string]json.RawMessage
	if err != nil || json.Unmarshal(raw, &top) != nil || len(top) == 0 {
		return nil, "", raw, fmt.Errorf("missing or invalid hooks.json")
	}
	if nested, ok := top["hooks"]; ok {
		var evMap map[string]json.RawMessage
		if json.Unmarshal(nested, &evMap) != nil || len(evMap) == 0 {
			return nil, "", raw, fmt.Errorf("invalid nested hooks object")
		}
		return []namedHookBlock{{source: source, name: "hooks", nested: true, events: evMap}}, "claude", raw, nil
	}
	keys := make([]string, 0, len(top))
	for k := range top {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := make([]namedHookBlock, 0, len(keys))
	for _, k := range keys {
		var evMap map[string]json.RawMessage
		if json.Unmarshal(top[k], &evMap) != nil || len(evMap) == 0 {
			return nil, "", raw, fmt.Errorf("invalid named hook block")
		}
		out = append(out, namedHookBlock{source: source, name: k, events: evMap})
	}
	return out, "antigravity", raw, nil
}

func siblingGaldraHooks(hooksPath string) []string {
	abs, err := filepath.Abs(hooksPath)
	if err != nil {
		return nil
	}
	dir := filepath.Dir(abs)
	cands := []string{filepath.Join(dir, "plugins", "galdra", "hooks.json")}
	if strings.HasSuffix(filepath.ToSlash(abs), "/plugins/galdra/hooks.json") {
		cands = append(cands, filepath.Join(filepath.Dir(filepath.Dir(dir)), "hooks.json"))
	}
	var found []string
	for _, c := range cands {
		if c != abs {
			if st, sErr := os.Stat(c); sErr == nil && !st.IsDir() {
				found = append(found, c)
			}
		}
	}
	return found
}

func isRetiredGaldraHook(blockName, cmd string) string {
	lowCmd, lowBlk := strings.ToLower(cmd), strings.ToLower(blockName)
	for _, art := range retiredGaldraArtifacts {
		if strings.Contains(lowCmd, art) {
			return "retired script " + art
		}
	}
	if strings.Contains(lowBlk, "galdra") || strings.Contains(lowCmd, "galdra") {
		for i, a := range strings.Fields(lowCmd) {
			b := filepath.Base(a)
			if (i == 0 && (b == "python" || strings.HasPrefix(b, "python3"))) || strings.HasSuffix(b, ".py") {
				return "retired python galdra hook (" + a + ")"
			}
		}
	}
	return ""
}

func isGaldraOwned(blk namedHookBlock, cmd string) bool {
	low := strings.ToLower(cmd)
	if strings.Contains(strings.ToLower(blk.name), "galdra") || strings.Contains(low, "galdra-session-hook.sh") || (blk.nested && strings.Contains(low, "galdra")) {
		return true
	}
	for _, art := range retiredGaldraArtifacts {
		if strings.Contains(low, art) {
			return true
		}
	}
	args := strings.Fields(low)
	return len(args) >= 2 && strings.Contains(filepath.Base(args[0]), "galdra") && (args[1] == "hook" || args[1] == "update")
}

func isCanonicalGaldraCmd(cmd string) bool {
	args := strings.Fields(strings.TrimSpace(cmd))
	if len(args) == 0 {
		return false
	}
	bin := strings.ToLower(filepath.Base(args[0]))
	if bin == "galdra-session-hook.sh" || ((bin == "sh" || bin == "bash") && len(args) >= 2 && strings.ToLower(filepath.Base(args[1])) == "galdra-session-hook.sh") {
		return true
	}
	if !strings.Contains(bin, "galdra") {
		return false
	}
	if len(args) >= 3 && args[1] == "hook" && (args[2] == "pre-invocation" || args[2] == "pre-tool-use" || args[2] == "stop" || args[2] == "sec-surfaces") {
		return true
	}
	return len(args) >= 2 && args[1] == "update"
}

// VerifyHooksJSON validates both Antigravity named-hook hooks.json and Claude nested
// {"hooks": ...} manifests, verifying schema, dead-hook prohibition, executable bits,
// manifest.sha256 parity, live dry-run protojson output, and anti-legacy lifecycle drift.
func VerifyHooksJSON(hooksPath, manifestPath string) (*HookDoctorReport, error) {
	rep := &HookDoctorReport{Command: "galdra hook doctor", Client: "antigravity", HooksFile: hooksPath, Checks: make([]DoctorCheck, 0, 10)}
	rec := func(name string, ok bool, detail string) {
		st := "fail"
		if ok {
			st = "pass"
		} else {
			rep.Violations = append(rep.Violations, name+": "+detail)
		}
		rep.Checks = append(rep.Checks, DoctorCheck{Name: name, Status: st, Detail: detail})
	}

	blocks, client, raw, err := parseHooksBlocks(hooksPath, "primary")
	if err != nil {
		rec("hooks_json_exists_and_valid", false, err.Error())
		return rep, nil
	}
	rep.Client = client
	rec("hooks_json_exists_and_valid", true, "ok")

	var badEv, badBin, retiredHits, dupHits, nonCanonHits []string
	deadWild, preOK, stopOK, preCmd := false, false, false, ""
	seenGaldraEv := map[string]string{}
	if bytes.Contains(raw, []byte(`"ephemeralMessage"`)) {
		retiredHits = append(retiredHits, "primary: deprecated key ephemeralMessage")
	}

	scan := func(blk namedHookBlock, primary bool) {
		evNames := make([]string, 0, len(blk.events))
		for ev := range blk.events {
			evNames = append(evNames, ev)
		}
		sort.Strings(evNames)
		for _, ev := range evNames {
			if ev == "enabled" {
				continue
			}
			if !canonicalHookEvents[ev] {
				if primary {
					badEv = append(badEv, ev)
				}
				continue
			}
			var groups []hookGroupEntry
			if json.Unmarshal(blk.events[ev], &groups) != nil {
				if primary {
					badEv = append(badEv, ev+":malformed")
				}
				continue
			}
			for _, g := range groups {
				deadWild = deadWild || (primary && ev == "PostToolUse" && strings.TrimSpace(g.Matcher) == "*")
				handlers := g.Hooks
				if len(handlers) == 0 && strings.TrimSpace(g.Command) != "" {
					handlers = []hookHandlerEntry{{Type: g.Type, Command: g.Command}}
				}
				for _, h := range handlers {
					args := strings.Fields(h.Command)
					if len(args) == 0 {
						if primary {
							badBin = append(badBin, ev+":empty")
						}
						continue
					}
					if primary {
						bin := args[0]
						if !strings.Contains(bin, "/") {
							if lp, lErr := exec.LookPath(bin); lErr == nil {
								bin = lp
							}
						}
						if st, sErr := os.Stat(bin); sErr != nil || st.IsDir() || st.Mode()&0o111 == 0 {
							badBin = append(badBin, args[0])
						}
					}
					if why := isRetiredGaldraHook(blk.name, h.Command); why != "" {
						retiredHits = append(retiredHits, fmt.Sprintf("%s[%s/%s]: %s", blk.source, blk.name, ev, why))
					}
					if isGaldraOwned(blk, h.Command) {
						if primary {
							if ev == "PreInvocation" && preCmd == "" {
								preOK, preCmd = true, h.Command
							}
							stopOK = stopOK || ev == "Stop"
						}
						owner := blk.source + ":" + blk.name
						if prev, dup := seenGaldraEv[ev]; dup {
							dupHits = append(dupHits, fmt.Sprintf("%s registered by %s and %s", ev, prev, owner))
						} else {
							seenGaldraEv[ev] = owner
						}
						if !isCanonicalGaldraCmd(h.Command) {
							nonCanonHits = append(nonCanonHits, fmt.Sprintf("%s[%s/%s]: %s", blk.source, blk.name, ev, h.Command))
						}
					}
				}
			}
		}
	}
	for _, blk := range blocks {
		scan(blk, true)
	}
	for _, sibPath := range siblingGaldraHooks(hooksPath) {
		lbl := filepath.Base(filepath.Dir(sibPath)) + "/hooks.json"
		sBlocks, _, sRaw, sErr := parseHooksBlocks(sibPath, lbl)
		if bytes.Contains(sRaw, []byte(`"ephemeralMessage"`)) {
			retiredHits = append(retiredHits, lbl+": deprecated key ephemeralMessage")
		}
		if sErr != nil {
			retiredHits = append(retiredHits, lbl+": malformed sibling manifest")
			continue
		}
		for _, sb := range sBlocks {
			scan(sb, false)
		}
	}
	rec("valid_event_names", len(badEv) == 0, strings.Join(badEv, ","))
	rec("zero_dead_wildcard_hooks", !deadWild, "PostToolUse '*' disallowed")
	rec("command_binary_executable", len(badBin) == 0, strings.Join(badBin, ","))
	rec("required_galdra_events", preOK && stopOK, fmt.Sprintf("PreInvocation=%v Stop=%v", preOK, stopOK))
	rec("zero_retired_legacy_hooks", len(retiredHits) == 0, strings.Join(retiredHits, "; "))
	rec("zero_duplicate_galdra_hooks", len(dupHits) == 0, strings.Join(dupHits, "; "))
	rec("canonical_galdra_commands_only", len(nonCanonHits) == 0, strings.Join(nonCanonHits, "; "))

	if strings.TrimSpace(manifestPath) == "" {
		rep.Checks = append(rep.Checks, DoctorCheck{Name: "manifest_sha256_integrity", Status: "skip"})
	} else {
		mRaw, mErr := os.ReadFile(manifestPath)
		ok, detail, checked := mErr == nil, "ok", 0
		baseDir := filepath.Dir(manifestPath)
		prefixRoot := filepath.Dir(filepath.Dir(baseDir))
		for _, l := range strings.Split(string(mRaw), "\n") {
			if l = strings.TrimSpace(l); !ok || l == "" || strings.HasPrefix(l, "#") {
				continue
			}
			f := strings.Fields(l)
			if len(f) < 2 {
				ok, detail = false, "malformed manifest line"
				continue
			}
			target := f[1]
			if !filepath.IsAbs(target) {
				cand := filepath.Join(baseDir, target)
				if _, err := os.Stat(cand); err != nil {
					cand = filepath.Join(prefixRoot, target)
				}
				target = cand
			}
			if sum, sErr := fileSHA256(target); sErr != nil || sum != strings.ToLower(f[0]) {
				ok, detail = false, "sha256 mismatch: "+f[1]
			}
			checked++
		}
		rec("manifest_sha256_integrity", ok && checked > 0, detail)
	}

	probeOK, probeDetail := false, "no PreInvocation command"
	if args := strings.Fields(preCmd); len(args) > 0 {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		cmd := exec.CommandContext(ctx, args[0], args[1:]...)
		cmd.Stdin = strings.NewReader(`{"hookEventName":"PreInvocation","invocationNum":0,"lastUserInput":"hello"}`)
		var obj map[string]any
		if out, cErr := cmd.Output(); cErr != nil {
			probeDetail = cErr.Error()
		} else if json.Unmarshal(bytes.TrimSpace(out), &obj) != nil || len(obj) != 0 {
			probeDetail = "expected {} stdout"
		} else {
			probeOK, probeDetail = true, "ok"
		}
	}
	rec("dry_run_protojson_probe", probeOK, probeDetail)
	rep.OK = len(rep.Violations) == 0
	return rep, nil
}
