package hook

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// DoctorCheck represents one programmatic verification probe in hook doctor.
type DoctorCheck struct {
	Name   string `json:"name"`
	Status string `json:"status"`
	Detail string `json:"detail,omitempty"`
}

// HookDoctorReport captures the 7 Gaia-uterus-inspired programmatic checks for hooks.json.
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

// VerifyHooksJSON validates both Antigravity named-hook hooks.json and Claude nested
// {"hooks": ...} manifests, verifying schema, dead-hook prohibition, executable bits,
// manifest.sha256 parity, and live dry-run protojson output.
func VerifyHooksJSON(hooksPath, manifestPath string) (*HookDoctorReport, error) {
	rep := &HookDoctorReport{Command: "galdra hook doctor", Client: "antigravity", HooksFile: hooksPath, Checks: make([]DoctorCheck, 0, 7)}
	rec := func(name string, ok bool, detail string) {
		st := "fail"
		if ok {
			st = "pass"
		} else {
			rep.Violations = append(rep.Violations, name+": "+detail)
		}
		rep.Checks = append(rep.Checks, DoctorCheck{Name: name, Status: st, Detail: detail})
	}

	raw, err := os.ReadFile(hooksPath)
	var top map[string]json.RawMessage
	if err != nil || json.Unmarshal(raw, &top) != nil || len(top) == 0 {
		rec("hooks_json_exists_and_valid", false, "missing or invalid hooks.json")
		return rep, nil
	}

	eventMaps := make([]map[string]json.RawMessage, 0, len(top))
	if nested, ok := top["hooks"]; ok {
		var evMap map[string]json.RawMessage
		if json.Unmarshal(nested, &evMap) != nil || len(evMap) == 0 {
			rec("hooks_json_exists_and_valid", false, "invalid nested hooks object")
			return rep, nil
		}
		rep.Client = "claude"
		eventMaps = append(eventMaps, evMap)
	} else {
		for _, block := range top {
			var evMap map[string]json.RawMessage
			if json.Unmarshal(block, &evMap) != nil || len(evMap) == 0 {
				rec("hooks_json_exists_and_valid", false, "invalid named hook block")
				return rep, nil
			}
			eventMaps = append(eventMaps, evMap)
		}
	}
	rec("hooks_json_exists_and_valid", true, "ok")

	var badEv, badBin []string
	deadWild, preOK, stopOK, preCmd := false, false, false, ""
	for _, evMap := range eventMaps {
		for ev, rawList := range evMap {
			if ev == "enabled" {
				continue
			}
			if !canonicalHookEvents[ev] {
				badEv = append(badEv, ev)
				continue
			}
			var groups []hookGroupEntry
			if json.Unmarshal(rawList, &groups) != nil {
				badEv = append(badEv, ev+":malformed")
				continue
			}
			for _, g := range groups {
				deadWild = deadWild || (ev == "PostToolUse" && strings.TrimSpace(g.Matcher) == "*")
				handlers := g.Hooks
				if len(handlers) == 0 && strings.TrimSpace(g.Command) != "" {
					handlers = []hookHandlerEntry{{Type: g.Type, Command: g.Command}}
				}
				for _, h := range handlers {
					args := strings.Fields(h.Command)
					if len(args) == 0 {
						badBin = append(badBin, ev+":empty")
						continue
					}
					bin := args[0]
					if !strings.Contains(bin, "/") {
						if lp, lErr := exec.LookPath(bin); lErr == nil {
							bin = lp
						}
					}
					if st, sErr := os.Stat(bin); sErr != nil || st.IsDir() || st.Mode()&0o111 == 0 {
						badBin = append(badBin, args[0])
					}
					if strings.Contains(strings.ToLower(h.Command), "galdra") {
						if ev == "PreInvocation" && preCmd == "" {
							preOK, preCmd = true, h.Command
						}
						stopOK = stopOK || ev == "Stop"
					}
				}
			}
		}
	}
	rec("valid_event_names", len(badEv) == 0, strings.Join(badEv, ","))
	rec("zero_dead_wildcard_hooks", !deadWild, "PostToolUse '*' disallowed")
	rec("command_binary_executable", len(badBin) == 0, strings.Join(badBin, ","))
	rec("required_galdra_events", preOK && stopOK, fmt.Sprintf("PreInvocation=%v Stop=%v", preOK, stopOK))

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
