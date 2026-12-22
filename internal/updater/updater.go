// Package updater implements Galdra's deterministic self-update finite state machine,
// 24h TTL cache, strict 3-part SemVer ordering (anti-downgrade), SHA-256 verification
// against SHA256SUMS, and atomic binary replacement using only the Go standard library.
package updater

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"github.com/brontesiastudio/galdra/internal/diag"
)

const (
	DefaultAPIURL = "https://api.github.com/repos/einstenchagasdev/galdra/releases/latest"
	DefaultTTL    = 24 * time.Hour

	ReasonSHA256Mismatch = "err_update_sha256_mismatch"
	ReasonInvalidSemVer  = "err_update_invalid_semver"
	ReasonAssetMissing   = "err_update_asset_missing"
)

// State represents a deterministic state in the updater finite state machine.
type State string

const (
	StateSkipNonInteractive State = "SKIP_NON_INTERACTIVE"
	StateCacheFresh         State = "CACHE_FRESH"
	StateUpToDate           State = "UP_TO_DATE"
	StateUpdateAvailable    State = "UPDATE_AVAILABLE"
	StateVerifyFailed       State = "VERIFY_FAILED"
	StateUpgraded           State = "UPGRADED"
	StateOfflineDegraded    State = "OFFLINE_DEGRADED"
)

// SemVer represents a strict 3-part Semantic Version (major.minor.patch).
type SemVer struct {
	Major int
	Minor int
	Patch int
}

// ParseSemVer parses a strict 3-part SemVer string (optional leading "v").
// Rejects 4-part staging versions and malformed strings.
func ParseSemVer(raw string) (SemVer, error) {
	s := strings.TrimSpace(raw)
	s = strings.TrimPrefix(s, "v")
	if idx := strings.IndexByte(s, '-'); idx != -1 {
		s = s[:idx]
	}
	parts := strings.Split(s, ".")
	if len(parts) != 3 {
		return SemVer{}, diag.New(diag.KindContract, "update", ReasonInvalidSemVer, fmt.Sprintf("expected strict 3-part SemVer, got %q", raw))
	}
	nums := make([]int, 3)
	for i, p := range parts {
		if p == "" {
			return SemVer{}, diag.New(diag.KindContract, "update", ReasonInvalidSemVer, fmt.Sprintf("empty SemVer segment in %q", raw))
		}
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return SemVer{}, diag.New(diag.KindContract, "update", ReasonInvalidSemVer, fmt.Sprintf("invalid SemVer number in %q", raw))
		}
		nums[i] = n
	}
	return SemVer{Major: nums[0], Minor: nums[1], Patch: nums[2]}, nil
}

// Compare returns -1 if a < b, 0 if a == b, and +1 if a > b.
func (a SemVer) Compare(b SemVer) int {
	if a.Major != b.Major {
		if a.Major < b.Major {
			return -1
		}
		return 1
	}
	if a.Minor != b.Minor {
		if a.Minor < b.Minor {
			return -1
		}
		return 1
	}
	if a.Patch != b.Patch {
		if a.Patch < b.Patch {
			return -1
		}
		return 1
	}
	return 0
}

// ReleaseAsset describes one downloadable asset from a GitHub Release payload.
type ReleaseAsset struct {
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
}

// ReleasePayload is the minimal subset of the GitHub Releases latest API response.
type ReleasePayload struct {
	TagName string         `json:"tag_name"`
	Assets  []ReleaseAsset `json:"assets"`
}

// CacheEntry persists the last update check timestamp and observed latest tag.
type CacheEntry struct {
	CheckedAtUTC string `json:"checked_at_utc"`
	LatestTag    string `json:"latest_tag"`
}

// Options configures an update check or apply operation.
type Options struct {
	CurrentVersion string
	APIURL         string
	CacheFile      string
	PrefixDir      string
	TTL            time.Duration
	ForceCheck     bool
	CIEnv          bool
	Interactive    bool
	JSONOutput     bool
	Now            func() time.Time
	HTTPClient     *http.Client
}

// Result is the structured deterministic output of an update check or apply.
type Result struct {
	OK             bool   `json:"ok"`
	State          State  `json:"state"`
	CurrentVersion string `json:"current_version"`
	LatestVersion  string `json:"latest_version,omitempty"`
	BinaryPath     string `json:"binary_path,omitempty"`
	SHA256         string `json:"sha256,omitempty"`
	Message        string `json:"message"`
}

// ShouldSkipInteractive returns true when interactive prompting MUST be suppressed
// (CI=true, --json, or non-TTY stdin/stdout).
func ShouldSkipInteractive(ciEnv, jsonOut, isTTY bool) bool {
	return ciEnv || jsonOut || !isTTY
}

// DefaultCacheFile returns ~/.cache/galdra/update-check.json.
func DefaultCacheFile() string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return filepath.Join(os.TempDir(), "galdra-update-check.json")
	}
	return filepath.Join(home, ".cache", "galdra", "update-check.json")
}

// Check executes the read-only update check FSM with 24h TTL caching and
// graceful offline degradation.
func Check(ctx context.Context, opts Options) (Result, *ReleasePayload) {
	nowFn := opts.Now
	if nowFn == nil {
		nowFn = func() time.Time { return time.Now().UTC() }
	}
	now := nowFn()
	ttl := opts.TTL
	if ttl <= 0 {
		ttl = DefaultTTL
	}
	apiURL := strings.TrimSpace(opts.APIURL)
	if apiURL == "" {
		apiURL = DefaultAPIURL
	}
	cacheFile := opts.CacheFile
	if cacheFile == "" {
		cacheFile = DefaultCacheFile()
	}

	curVer, err := ParseSemVer(opts.CurrentVersion)
	if err != nil {
		return Result{
			OK:             false,
			State:          StateVerifyFailed,
			CurrentVersion: opts.CurrentVersion,
			Message:        err.Error(),
		}, nil
	}

	// 1. Evaluate 24h TTL cache unless ForceCheck is requested
	if !opts.ForceCheck {
		if entry, ok := readCache(cacheFile); ok {
			if ts, parseErr := time.Parse(time.RFC3339, entry.CheckedAtUTC); parseErr == nil {
				if now.Sub(ts) < ttl {
					latestVer, vErr := ParseSemVer(entry.LatestTag)
					if vErr == nil && latestVer.Compare(curVer) > 0 {
						return Result{
							OK:             true,
							State:          StateUpdateAvailable,
							CurrentVersion: opts.CurrentVersion,
							LatestVersion:  entry.LatestTag,
							Message:        fmt.Sprintf("update available (cached): %s -> %s", opts.CurrentVersion, entry.LatestTag),
						}, nil
					}
					return Result{
						OK:             true,
						State:          StateCacheFresh,
						CurrentVersion: opts.CurrentVersion,
						LatestVersion:  entry.LatestTag,
						Message:        fmt.Sprintf("update cache fresh (%s); skipping network check", entry.LatestTag),
					}, nil
				}
			}
		}
	}

	// 2. Query remote release endpoint with short timeout (graceful offline degradation)
	client := opts.HTTPClient
	if client == nil {
		client = newHTTPClient(2 * time.Second)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, apiURL, nil)
	if err != nil {
		return Result{
			OK:             true,
			State:          StateOfflineDegraded,
			CurrentVersion: opts.CurrentVersion,
			Message:        fmt.Sprintf("offline degraded (invalid request): %v", err),
		}, nil
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "galdra-updater/"+opts.CurrentVersion)

	resp, err := client.Do(req)
	if err != nil {
		return Result{
			OK:             true,
			State:          StateOfflineDegraded,
			CurrentVersion: opts.CurrentVersion,
			Message:        fmt.Sprintf("offline degraded (network unreachable): %v", err),
		}, nil
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return Result{
			OK:             true,
			State:          StateOfflineDegraded,
			CurrentVersion: opts.CurrentVersion,
			Message:        fmt.Sprintf("offline degraded (HTTP %d)", resp.StatusCode),
		}, nil
	}

	var rel ReleasePayload
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&rel); err != nil {
		return Result{
			OK:             true,
			State:          StateOfflineDegraded,
			CurrentVersion: opts.CurrentVersion,
			Message:        fmt.Sprintf("offline degraded (malformed release JSON): %v", err),
		}, nil
	}

	latestVer, err := ParseSemVer(rel.TagName)
	if err != nil {
		return Result{
			OK:             true,
			State:          StateOfflineDegraded,
			CurrentVersion: opts.CurrentVersion,
			Message:        fmt.Sprintf("offline degraded (invalid remote tag %q)", rel.TagName),
		}, nil
	}

	_ = writeCache(cacheFile, CacheEntry{
		CheckedAtUTC: now.Format(time.RFC3339),
		LatestTag:    rel.TagName,
	})

	// Anti-downgrade invariant: strictly require remote > local
	if latestVer.Compare(curVer) <= 0 {
		return Result{
			OK:             true,
			State:          StateUpToDate,
			CurrentVersion: opts.CurrentVersion,
			LatestVersion:  rel.TagName,
			Message:        fmt.Sprintf("galdra %s is up to date (remote: %s)", opts.CurrentVersion, rel.TagName),
		}, &rel
	}

	return Result{
		OK:             true,
		State:          StateUpdateAvailable,
		CurrentVersion: opts.CurrentVersion,
		LatestVersion:  rel.TagName,
		Message:        fmt.Sprintf("new galdra release available: %s -> %s", opts.CurrentVersion, rel.TagName),
	}, &rel
}

// Apply downloads the platform binary and SHA256SUMS from the latest release,
// verifies cryptographic SHA-256 equality fail-closed, and atomically replaces
// <prefix>/bin/galdra. Never downgrades or mutates on checksum mismatch.
func Apply(ctx context.Context, opts Options) (Result, error) {
	opts.ForceCheck = true
	if opts.HTTPClient == nil {
		opts.HTTPClient = newHTTPClient(15 * time.Second)
	}
	res, rel := Check(ctx, opts)
	if res.State == StateOfflineDegraded {
		return res, diag.New(diag.KindRuntime, "update", diag.ReasonIO, res.Message)
	}
	if res.State != StateUpdateAvailable || rel == nil {
		return res, nil
	}

	assetName := fmt.Sprintf("galdra-%s-%s", runtime.GOOS, runtime.GOARCH)
	var binURL, sumsURL string
	for _, a := range rel.Assets {
		switch a.Name {
		case assetName:
			binURL = a.BrowserDownloadURL
		case "SHA256SUMS":
			sumsURL = a.BrowserDownloadURL
		}
	}
	if binURL == "" || sumsURL == "" {
		return Result{
			OK:             false,
			State:          StateVerifyFailed,
			CurrentVersion: opts.CurrentVersion,
			LatestVersion:  rel.TagName,
			Message:        fmt.Sprintf("release %s missing required asset %s or SHA256SUMS", rel.TagName, assetName),
		}, diag.New(diag.KindContract, "update", ReasonAssetMissing, fmt.Sprintf("missing %s or SHA256SUMS in release %s", assetName, rel.TagName))
	}

	sumsBytes, err := fetchBytes(ctx, opts.HTTPClient, sumsURL, 1<<20)
	if err != nil {
		return res, diag.New(diag.KindRuntime, "update", diag.ReasonIO, fmt.Sprintf("download SHA256SUMS failed: %v", err))
	}
	expectedHash, ok := parseSHA256Sums(string(sumsBytes), assetName)
	if !ok {
		return Result{
			OK:             false,
			State:          StateVerifyFailed,
			CurrentVersion: opts.CurrentVersion,
			LatestVersion:  rel.TagName,
			Message:        fmt.Sprintf("SHA256SUMS does not contain digest for %s", assetName),
		}, diag.New(diag.KindContract, "update", ReasonSHA256Mismatch, fmt.Sprintf("missing SHA-256 entry for %s", assetName))
	}

	binBytes, err := fetchBytes(ctx, opts.HTTPClient, binURL, 64<<20)
	if err != nil {
		return res, diag.New(diag.KindRuntime, "update", diag.ReasonIO, fmt.Sprintf("download %s failed: %v", assetName, err))
	}

	actualSum := sha256.Sum256(binBytes)
	actualHash := hex.EncodeToString(actualSum[:])
	if !strings.EqualFold(actualHash, expectedHash) {
		return Result{
			OK:             false,
			State:          StateVerifyFailed,
			CurrentVersion: opts.CurrentVersion,
			LatestVersion:  rel.TagName,
			SHA256:         actualHash,
			Message:        fmt.Sprintf("SHA-256 mismatch for %s: expected %s, got %s (binary untouched)", assetName, expectedHash, actualHash),
		}, diag.New(diag.KindContract, "update", ReasonSHA256Mismatch, fmt.Sprintf("SHA-256 mismatch for %s", assetName))
	}

	prefix := opts.PrefixDir
	if prefix == "" {
		home, hErr := os.UserHomeDir()
		if hErr != nil || home == "" {
			return res, diag.New(diag.KindRuntime, "update", diag.ReasonIO, "cannot resolve user home directory for --prefix")
		}
		prefix = filepath.Join(home, ".local")
	}
	binDir := filepath.Join(prefix, "bin")
	if err := os.MkdirAll(binDir, 0o755); err != nil {
		return res, diag.New(diag.KindRuntime, "update", diag.ReasonIO, err.Error())
	}

	tmp, err := os.CreateTemp(binDir, ".galdra-upgrade-*")
	if err != nil {
		return res, diag.New(diag.KindRuntime, "update", diag.ReasonIO, err.Error())
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()

	if _, err := tmp.Write(binBytes); err != nil {
		_ = tmp.Close()
		return res, diag.New(diag.KindRuntime, "update", diag.ReasonIO, err.Error())
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return res, diag.New(diag.KindRuntime, "update", diag.ReasonIO, err.Error())
	}
	if err := tmp.Close(); err != nil {
		return res, diag.New(diag.KindRuntime, "update", diag.ReasonIO, err.Error())
	}
	if err := os.Chmod(tmpPath, 0o755); err != nil {
		return res, diag.New(diag.KindRuntime, "update", diag.ReasonIO, err.Error())
	}

	destPath := filepath.Join(binDir, "galdra")
	if err := os.Rename(tmpPath, destPath); err != nil {
		return res, diag.New(diag.KindRuntime, "update", diag.ReasonIO, err.Error())
	}
	cleanup = false

	return Result{
		OK:             true,
		State:          StateUpgraded,
		CurrentVersion: opts.CurrentVersion,
		LatestVersion:  rel.TagName,
		BinaryPath:     destPath,
		SHA256:         actualHash,
		Message:        fmt.Sprintf("upgraded galdra %s -> %s (%s)", opts.CurrentVersion, rel.TagName, destPath),
	}, nil
}

// PromptYesNo asks the operator on an interactive terminal whether to apply an update.
func PromptYesNo(in io.Reader, out io.Writer, current, latest string) bool {
	fmt.Fprintf(out, "A new Galdra release is available (%s -> %s). Update now? [y/N]: ", current, latest)
	reader := bufio.NewReader(in)
	line, err := reader.ReadString('\n')
	if err != nil && len(line) == 0 {
		return false
	}
	ans := strings.ToLower(strings.TrimSpace(line))
	return ans == "y" || ans == "yes"
}

func fetchBytes(ctx context.Context, client *http.Client, url string, maxBytes int64) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d from %s", resp.StatusCode, url)
	}
	return io.ReadAll(io.LimitReader(resp.Body, maxBytes))
}

func parseSHA256Sums(content, filename string) (string, bool) {
	for _, raw := range strings.Split(strings.ReplaceAll(content, "\r\n", "\n"), "\n") {
		fields := strings.Fields(raw)
		if len(fields) >= 2 && fields[1] == filename && len(fields[0]) == 64 {
			return fields[0], true
		}
	}
	return "", false
}

func readCache(path string) (CacheEntry, bool) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return CacheEntry{}, false
	}
	var e CacheEntry
	if err := json.Unmarshal(raw, &e); err != nil || e.CheckedAtUTC == "" || e.LatestTag == "" {
		return CacheEntry{}, false
	}
	return e, true
}

func writeCache(path string, e CacheEntry) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	raw, err := json.Marshal(e)
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".cache-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	if _, err := tmp.Write(raw); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
		return err
	}
	_ = tmp.Close()
	return os.Rename(tmpName, path)
}

func newHTTPClient(timeout time.Duration) *http.Client {
	var fallbacks []string
	if prefix := strings.TrimSpace(os.Getenv("PREFIX")); prefix != "" {
		fallbacks = append(fallbacks, filepath.Join(prefix, "etc", "resolv.conf"))
	}
	fallbacks = append(fallbacks, "/data/data/com.termux/files/usr/etc/resolv.conf")
	return newHTTPClientWithNameservers(timeout, resolvConfNameservers("/etc/resolv.conf", fallbacks...))
}

func newHTTPClientWithNameservers(timeout time.Duration, nameservers []string) *http.Client {
	if len(nameservers) == 0 {
		return &http.Client{Timeout: timeout}
	}
	baseDialer := &net.Dialer{Timeout: timeout, KeepAlive: 30 * time.Second}
	resolver := &net.Resolver{
		PreferGo: true,
		Dial: func(ctx context.Context, network, _ string) (net.Conn, error) {
			var lastErr error
			for _, ns := range nameservers {
				addr := net.JoinHostPort(ns, "53")
				conn, err := baseDialer.DialContext(ctx, network, addr)
				if err == nil {
					return conn, nil
				}
				lastErr = err
			}
			return nil, lastErr
		},
	}
	dialer := &net.Dialer{
		Timeout:   timeout,
		KeepAlive: 30 * time.Second,
		Resolver:  resolver,
	}
	tr := http.DefaultTransport.(*http.Transport).Clone()
	tr.DialContext = dialer.DialContext
	return &http.Client{
		Timeout:   timeout,
		Transport: tr,
	}
}

func resolvConfNameservers(primary string, fallbacks ...string) []string {
	if _, err := os.Stat(primary); err == nil {
		return nil
	}
	seen := make(map[string]struct{})
	var out []string
	for _, path := range fallbacks {
		raw, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		for _, line := range strings.Split(string(raw), "\n") {
			fields := strings.Fields(line)
			if len(fields) >= 2 && fields[0] == "nameserver" {
				ip := net.ParseIP(fields[1])
				if ip == nil {
					continue
				}
				canon := ip.String()
				if _, ok := seen[canon]; !ok {
					seen[canon] = struct{}{}
					out = append(out, canon)
				}
			}
		}
		if len(out) > 0 {
			return out
		}
	}
	return nil
}
