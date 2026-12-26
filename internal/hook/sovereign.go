package hook

import (
	"bufio"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/brontesiastudio/galdra/internal/diag"
)

const (
	SovereignKeysRelPath   = ".galdra/sovereign-keys.local"
	SovereignLedgerRelPath = ".galdra/.sovereign-used.local"
	minSovereignKeyLen     = 6
)

// SovereignBoundary identifies which trust boundary a gated tool action crosses.
type SovereignBoundary string

const (
	BoundaryNone           SovereignBoundary = ""
	BoundaryGitRelease     SovereignBoundary = "git_release"
	BoundaryOutboundAction SovereignBoundary = "outbound_action"
)

// SovereignKeys holds the two distinct operator-defined local authorization keys.
// Zero public defaults exist by security contract.
type SovereignKeys struct {
	GitReleaseKey     string
	OutboundActionKey string
}

var (
	gitPushRe       = regexp.MustCompile(`(?i)(?:^|[;&|]\s*|\s)(?:\S*/)?git\s+(?:(?:-[A-Za-z]\s+\S+|--[a-z-]+(?:=\S+)?)\s+)*push\b`)
	gitTagMutateRe  = regexp.MustCompile(`(?i)(?:^|[;&|]\s*|\s)(?:\S*/)?git\s+(?:(?:-[A-Za-z]\s+\S+|--[a-z-]+(?:=\S+)?)\s+)*tag\s+(?:-[asduf]|v[0-9])`)
	ghReleasePRRe   = regexp.MustCompile(`(?i)(?:^|[;&|]\s*|\s)(?:\S*/)?gh\s+(?:pr\s+(?:create|merge|close|ready)|release\s+(?:create|upload|delete|edit))\b`)
	ghOutboundRe    = regexp.MustCompile(`(?i)(?:^|[;&|]\s*|\s)(?:\S*/)?gh\s+(?:issue\s+(?:create|comment|close|edit)|pr\s+comment|api\s+.*(?:-X\s*(?:POST|PUT|PATCH|DELETE)|--method\s*(?:POST|PUT|PATCH|DELETE)|-f\b|-F\b))\b`)
	curlOutboundRe  = regexp.MustCompile(`(?i)(?:^|[;&|]\s*|\s)(?:\S*/)?curl\b[^;&|]*(?:-X\s*(?:POST|PUT|PATCH|DELETE)\b|--request\s+(?:POST|PUT|PATCH|DELETE)\b|--data(?:-raw|-binary|-urlencode)?(?:=|\s)|\s-d(?:\S|\s))`)
	mcpOutboundRe   = regexp.MustCompile(`(?i)(?:^|_)(?:submit|send|post|publish|delete|remove|drop|transfer|pay|trigger_webhook|webhook|email|comment|apply|dispatch|create_issue|create_comment|merge|push)(?:_|$)`)
	previewSignalRe = regexp.MustCompile(`(?i)(?:pre-?flight|preview|target\s*:|endpoint\s*:|payload\s*:|blast[\s-]radius|irreversib)`)
)

// GenerateHighEntropyKey produces a 144-bit CSPRNG hex passphrase for local provisioning.
func GenerateHighEntropyKey() (string, error) {
	buf := make([]byte, 18)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return "gsk-" + hex.EncodeToString(buf), nil
}

// ValidateSovereignKeys enforces non-empty, single-line, distinct, minimum-length local keys with zero defaults.
func ValidateSovereignKeys(keys SovereignKeys) error {
	g, o := strings.TrimSpace(keys.GitReleaseKey), strings.TrimSpace(keys.OutboundActionKey)
	if g == "" || o == "" {
		return errors.New("both git_release_key and outbound_action_key are required (zero public defaults)")
	}
	if strings.ContainsAny(g, "\r\n") || strings.ContainsAny(o, "\r\n") {
		return errors.New("sovereign keys must not contain embedded newlines")
	}
	if len(g) < minSovereignKeyLen || len(o) < minSovereignKeyLen {
		return fmt.Errorf("sovereign keys must be at least %d characters", minSovereignKeyLen)
	}
	if subtle.ConstantTimeCompare([]byte(g), []byte(o)) == 1 {
		return errors.New("git_release_key and outbound_action_key must be strictly distinct")
	}
	return nil
}

// SaveSovereignKeys atomically writes mode-0600 .galdra/sovereign-keys.local under repoDir.
func SaveSovereignKeys(repoDir string, keys SovereignKeys) (string, error) {
	if strings.TrimSpace(repoDir) == "" {
		return "", errors.New("repoDir is required")
	}
	if err := ValidateSovereignKeys(keys); err != nil {
		return "", err
	}
	galdraDir := filepath.Join(repoDir, ".galdra")
	if err := os.MkdirAll(galdraDir, 0o700); err != nil {
		return "", err
	}
	target := filepath.Join(repoDir, filepath.FromSlash(SovereignKeysRelPath))
	body := fmt.Sprintf("# Galdra local two-boundary sovereign keys (gitignored, mode 0600)\ngit_release_key=%s\noutbound_action_key=%s\n",
		strings.TrimSpace(keys.GitReleaseKey), strings.TrimSpace(keys.OutboundActionKey))
	tmp, err := os.CreateTemp(galdraDir, ".sovereign-keys.tmp.*")
	if err != nil {
		return "", err
	}
	if _, wErr := tmp.WriteString(body); wErr != nil || tmp.Chmod(0o600) != nil || tmp.Sync() != nil || tmp.Close() != nil {
		_ = os.Remove(tmp.Name())
		return "", fmt.Errorf("atomic write failed for %s", target)
	}
	if err := os.Rename(tmp.Name(), target); err != nil {
		_ = os.Remove(tmp.Name())
		return "", err
	}
	return target, nil
}

// LoadSovereignKeys reads and validates mode-0600 .galdra/sovereign-keys.local fail-closed.
func LoadSovereignKeys(repoDir string) (SovereignKeys, error) {
	var keys SovereignKeys
	if strings.TrimSpace(repoDir) == "" {
		return keys, errors.New("missing repository directory for sovereign keys")
	}
	path := filepath.Join(repoDir, filepath.FromSlash(SovereignKeysRelPath))
	st, err := os.Stat(path)
	if err != nil {
		return keys, fmt.Errorf("missing %s (run 'galdra init --sovereign-keys')", SovereignKeysRelPath)
	}
	if st.IsDir() {
		return keys, fmt.Errorf("%s is a directory", SovereignKeysRelPath)
	}
	if st.Mode().Perm()&0o077 != 0 {
		return keys, fmt.Errorf("%s has insecure permissions %04o (require 0600)", SovereignKeysRelPath, st.Mode().Perm())
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return keys, err
	}
	sc := bufio.NewScanner(strings.NewReader(string(raw)))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if !ok {
			continue
		}
		switch strings.TrimSpace(k) {
		case "git_release_key":
			keys.GitReleaseKey = strings.TrimSpace(v)
		case "outbound_action_key":
			keys.OutboundActionKey = strings.TrimSpace(v)
		}
	}
	if err := ValidateSovereignKeys(keys); err != nil {
		return SovereignKeys{}, err
	}
	return keys, nil
}

// ClassifyToolAction deterministically maps a PreToolUse invocation to Boundary 1, Boundary 2, or BoundaryNone.
func ClassifyToolAction(toolName string, toolInput, annotations map[string]any) (SovereignBoundary, string) {
	name := strings.ToLower(strings.TrimSpace(toolName))
	if name == "run_command" || name == "bash" || name == "shell" {
		cmd := pickStr(toolInput, "", "CommandLine", "command", "cmd")
		if cmd == "" {
			return BoundaryNone, ""
		}
		if gitPushRe.MatchString(cmd) || ghReleasePRRe.MatchString(cmd) || gitTagMutateRe.MatchString(cmd) {
			return BoundaryGitRelease, "shell release/publication command"
		}
		if ghOutboundRe.MatchString(cmd) || curlOutboundRe.MatchString(cmd) {
			return BoundaryOutboundAction, "shell external outbound mutation"
		}
		return BoundaryNone, ""
	}
	isMCP := name == "call_mcp_tool" || strings.HasPrefix(name, "mcp_") || strings.Contains(name, "mcp")
	if !isMCP {
		return BoundaryNone, ""
	}
	ann := annotations
	if len(ann) == 0 && toolInput != nil {
		if m, ok := toolInput["annotations"].(map[string]any); ok {
			ann = m
		}
	}
	if ann != nil {
		if d, ok := ann["destructiveHint"].(bool); ok && d {
			return BoundaryOutboundAction, "MCP destructiveHint=true"
		}
		if r, ok := ann["readOnlyHint"].(bool); ok {
			if !r {
				return BoundaryOutboundAction, "MCP readOnlyHint=false"
			}
			return BoundaryNone, ""
		}
	}
	mcpTool := strings.ToLower(pickStr(toolInput, name, "ToolName", "toolName", "name"))
	if mcpOutboundRe.MatchString(mcpTool) {
		return BoundaryOutboundAction, "MCP outbound action " + mcpTool
	}
	return BoundaryNone, ""
}

func containsSecretToken(humanInput, secret string) bool {
	if secret == "" || humanInput == "" {
		return false
	}
	sBytes := []byte(secret)
	if strings.ContainsAny(secret, " \t") {
		return strings.Contains(humanInput, secret)
	}
	for _, tok := range strings.FieldsFunc(humanInput, func(r rune) bool {
		return r == ' ' || r == '\t' || r == '\n' || r == '\r' || r == ',' || r == ';' || r == ':' || r == '"' || r == '\'' || r == '(' || r == ')' || r == '[' || r == ']' || r == '`' || r == '.' || r == '!' || r == '?'
	}) {
		if len(tok) == len(sBytes) && subtle.ConstantTimeCompare([]byte(tok), sBytes) == 1 {
			return true
		}
	}
	return false
}

func hasPreFlightPreview(payload map[string]any) bool {
	if shown, ok := payload["preflightPreviewShown"].(bool); ok && shown {
		return true
	}
	if p := pickStr(payload, "", "preFlightPreview", "preflight_preview"); len(strings.TrimSpace(p)) >= 12 {
		return true
	}
	tp := pickStr(payload, "", "transcriptPath", "transcript_path")
	if tp == "" {
		return false
	}
	raw, err := os.ReadFile(tp)
	if err != nil {
		return false
	}
	var lastAssistant string
	for _, line := range strings.Split(strings.ReplaceAll(string(raw), "\r\n", "\n"), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		var rec map[string]any
		if json.Unmarshal([]byte(line), &rec) != nil {
			continue
		}
		role := strings.ToUpper(pickStr(rec, "", "type", "role"))
		if role == "ASSISTANT" || role == "MODEL" {
			lastAssistant = pickStr(rec, "", "content", "text", "message")
		}
	}
	return previewSignalRe.MatchString(lastAssistant)
}

func consumeSingleUseToken(repoDir string, boundary SovereignBoundary, turnAnchor, humanInput string) (bool, error) {
	if strings.TrimSpace(turnAnchor) == "" {
		turnAnchor = strings.TrimSpace(humanInput)
	}
	sum := sha256.Sum256([]byte(string(boundary) + "|" + turnAnchor))
	token := hex.EncodeToString(sum[:])
	usedDir := filepath.Join(repoDir, filepath.FromSlash(SovereignLedgerRelPath))
	if err := os.MkdirAll(usedDir, 0o700); err != nil {
		return false, err
	}
	// Atomic O_CREATE|O_EXCL per-token marker eliminates TOCTOU races across concurrent PreToolUse calls.
	marker := filepath.Join(usedDir, token)
	f, err := os.OpenFile(marker, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o600)
	if err != nil {
		if errors.Is(err, os.ErrExist) {
			return false, nil
		}
		return false, err
	}
	return true, f.Close()
}

func preToolDeny(reason string) ([]byte, error) {
	out, err := json.Marshal(map[string]any{
		"decision": "deny",
		"reason":   diag.ReasonSovereignKeyRequired + ": " + reason,
	})
	return append(out, '\n'), err
}

// HandlePreToolUse enforces fail-closed two-boundary sovereign authorization strictly from
// direct human-turn input with zero public defaults, pre-flight preview, and single-use binding.
func HandlePreToolUse(stdinJSON []byte, fallbackCWD string) ([]byte, error) {
	var p map[string]any
	if err := json.Unmarshal(stdinJSON, &p); err != nil {
		return preToolDeny("invalid PreToolUse JSON payload")
	}
	toolName := pickStr(p, "", "toolName", "tool_name", "name")
	toolInput, _ := p["toolInput"].(map[string]any)
	if toolInput == nil {
		toolInput, _ = p["tool_input"].(map[string]any)
	}
	ann, _ := p["toolAnnotations"].(map[string]any)
	if ann == nil {
		ann, _ = p["annotations"].(map[string]any)
	}
	boundary, desc := ClassifyToolAction(toolName, toolInput, ann)
	if boundary == BoundaryNone {
		return []byte("{}\n"), nil
	}

	dirs := resolveHookRepoDirs(p, fallbackCWD)
	repoDir := fallbackCWD
	for _, d := range dirs {
		if _, err := os.Stat(filepath.Join(d, filepath.FromSlash(SovereignKeysRelPath))); err == nil {
			repoDir = d
			break
		}
	}
	if len(dirs) > 0 && repoDir == fallbackCWD {
		repoDir = dirs[0]
	}

	keys, err := LoadSovereignKeys(repoDir)
	if err != nil {
		return preToolDeny(fmt.Sprintf("blocked %s (%s): %v", boundary, desc, err))
	}

	// Strictly read direct human turn input; never inspect toolInput, fetched HTML, or MCP outputs.
	humanInput := pickStr(p, "", "lastUserInput", "last_user_input")
	if strings.TrimSpace(humanInput) == "" {
		return preToolDeny(fmt.Sprintf("blocked %s (%s): direct human-turn sovereign key required", boundary, desc))
	}

	hasGitKey := containsSecretToken(humanInput, keys.GitReleaseKey)
	hasOutKey := containsSecretToken(humanInput, keys.OutboundActionKey)

	if boundary == BoundaryGitRelease {
		if !hasGitKey {
			if hasOutKey {
				return preToolDeny("cross-boundary rejection: outbound_action_key cannot unlock Boundary 1 (git_release)")
			}
			return preToolDeny(fmt.Sprintf("blocked Boundary 1 (%s): human-turn git_release_key required", desc))
		}
	} else {
		if !hasOutKey {
			if hasGitKey {
				return preToolDeny("cross-boundary rejection: git_release_key cannot unlock Boundary 2 (outbound_action)")
			}
			return preToolDeny(fmt.Sprintf("blocked Boundary 2 (%s): human-turn outbound_action_key required", desc))
		}
		if !hasPreFlightPreview(p) {
			return preToolDeny(fmt.Sprintf("blocked Boundary 2 (%s): explicit pre-flight preview required before outbound authorization", desc))
		}
	}

	turnAnchor := pickStr(p, "", "turnId", "turn_id", "invocationId", "invocation_id")
	fresh, cErr := consumeSingleUseToken(repoDir, boundary, turnAnchor, humanInput)
	if cErr != nil {
		return preToolDeny("unable to record single-use sovereign consumption: " + cErr.Error())
	}
	if !fresh {
		return preToolDeny(fmt.Sprintf("single-use sovereign authorization already consumed for %s in this human turn", boundary))
	}
	return []byte("{}\n"), nil
}
