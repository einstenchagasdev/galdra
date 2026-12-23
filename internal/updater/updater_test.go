package updater

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/brontesiastudio/galdra/internal/diag"
)

func TestParseAndCompareSemVer(t *testing.T) {
	t.Parallel()

	v100, err := ParseSemVer("v1.0.0")
	if err != nil {
		t.Fatalf("ParseSemVer(v1.0.0) error: %v", err)
	}
	v110, err := ParseSemVer("1.1.0")
	if err != nil {
		t.Fatalf("ParseSemVer(1.1.0) error: %v", err)
	}
	v090, err := ParseSemVer("0.9.0")
	if err != nil {
		t.Fatalf("ParseSemVer(0.9.0) error: %v", err)
	}

	if v110.Compare(v100) <= 0 {
		t.Fatalf("expected 1.1.0 > 1.0.0")
	}
	if v090.Compare(v100) >= 0 {
		t.Fatalf("expected 0.9.0 < 1.0.0 (anti-downgrade)")
	}
	if _, err := ParseSemVer("1.0.0.1"); exitCode(err) != diag.ExitContract {
		t.Fatalf("4-part SemVer must fail closed with exit 2, got %v", err)
	}
}

func TestShouldSkipInteractive(t *testing.T) {
	t.Parallel()

	if !ShouldSkipInteractive(true, false, true) {
		t.Fatal("CI=true must skip interactive prompt")
	}
	if !ShouldSkipInteractive(false, true, true) {
		t.Fatal("--json must skip interactive prompt")
	}
	if !ShouldSkipInteractive(false, false, false) {
		t.Fatal("non-TTY must skip interactive prompt")
	}
	if ShouldSkipInteractive(false, false, true) {
		t.Fatal("interactive TTY without CI/JSON should allow prompt")
	}
}

func TestUpdaterHappyPathCacheTamperDowngradeAndOffline(t *testing.T) {
	t.Parallel()

	assetName := fmt.Sprintf("galdra-%s-%s", runtime.GOOS, runtime.GOARCH)
	goodBin := []byte("#!/bin/sh\necho upgraded-1.1.0\n")
	goodSum := sha256.Sum256(goodBin)
	goodHex := hex.EncodeToString(goodSum[:])

	mode := "good"
	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/latest":
			tag := "v1.1.0"
			if mode == "downgrade" {
				tag = "v0.9.0"
			}
			_ = json.NewEncoder(w).Encode(ReleasePayload{
				TagName: tag,
				Assets: []ReleaseAsset{
					{Name: assetName, BrowserDownloadURL: srv.URL + "/bin"},
					{Name: "SHA256SUMS", BrowserDownloadURL: srv.URL + "/sums"},
				},
			})
		case "/bin":
			if mode == "tamper" {
				_, _ = w.Write([]byte("EVIL TAMPERED BINARY"))
				return
			}
			_, _ = w.Write(goodBin)
		case "/sums":
			fmt.Fprintf(w, "%s  %s\n", goodHex, assetName)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	tmp := t.TempDir()
	cachePath := filepath.Join(tmp, "cache.json")
	prefixDir := filepath.Join(tmp, "prefix")
	origBinPath := filepath.Join(prefixDir, "bin", "galdra")
	if err := os.MkdirAll(filepath.Dir(origBinPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(origBinPath, []byte("original-1.0.0"), 0o755); err != nil {
		t.Fatal(err)
	}

	now := time.Date(2026, 12, 21, 23, 0, 0, 0, time.UTC)

	// 1. Adversarial: Tampered SHA-256 MUST fail closed (exit 2) and preserve original binary
	mode = "tamper"
	res, err := Apply(context.Background(), Options{
		CurrentVersion: "1.0.0",
		APIURL:         srv.URL + "/latest",
		CacheFile:      cachePath,
		PrefixDir:      prefixDir,
		Now:            func() time.Time { return now },
	})
	if exitCode(err) != diag.ExitContract || res.State != StateVerifyFailed {
		t.Fatalf("tamper expected exit 2 / VERIFY_FAILED, got err=%v state=%s", err, res.State)
	}
	gotOrig, _ := os.ReadFile(origBinPath)
	if string(gotOrig) != "original-1.0.0" {
		t.Fatalf("tamper mutated original binary: %q", string(gotOrig))
	}

	// 2. Adversarial: Downgrade v0.9.0 MUST be refused (UP_TO_DATE)
	mode = "downgrade"
	res, err = Apply(context.Background(), Options{
		CurrentVersion: "1.0.0",
		APIURL:         srv.URL + "/latest",
		CacheFile:      cachePath,
		PrefixDir:      prefixDir,
		Now:            func() time.Time { return now },
	})
	if err != nil || res.State != StateUpToDate {
		t.Fatalf("downgrade expected UP_TO_DATE, got err=%v state=%s", err, res.State)
	}

	// 3. Happy path: verified SHA-256 atomic upgrade 1.0.0 -> v1.1.0
	mode = "good"
	res, err = Apply(context.Background(), Options{
		CurrentVersion: "1.0.0",
		APIURL:         srv.URL + "/latest",
		CacheFile:      cachePath,
		PrefixDir:      prefixDir,
		Now:            func() time.Time { return now },
	})
	if err != nil || res.State != StateUpgraded || res.SHA256 != goodHex {
		t.Fatalf("happy-path Apply failed: err=%v res=%+v", err, res)
	}
	gotNew, _ := os.ReadFile(origBinPath)
	if !bytes.Equal(gotNew, goodBin) {
		t.Fatalf("upgraded binary bytes mismatch")
	}

	// 4. TTL Cache Freshness: immediate check on v1.1.0 returns CACHE_FRESH without network
	res, _ = Check(context.Background(), Options{
		CurrentVersion: "1.1.0",
		APIURL:         "http://127.0.0.1:1/unreachable",
		CacheFile:      cachePath,
		Now:            func() time.Time { return now.Add(5 * time.Minute) },
	})
	if res.State != StateCacheFresh {
		t.Fatalf("expected CACHE_FRESH, got %s", res.State)
	}

	// 5. Adversarial: Corrupt cache + unreachable network degrades cleanly (OFFLINE_DEGRADED)
	if err := os.WriteFile(cachePath, []byte("{corrupt-json"), 0o644); err != nil {
		t.Fatal(err)
	}
	res, _ = Check(context.Background(), Options{
		CurrentVersion: "1.0.0",
		APIURL:         "http://127.0.0.1:1/unreachable",
		CacheFile:      cachePath,
		Now:            func() time.Time { return now.Add(48 * time.Hour) },
	})
	if res.State != StateOfflineDegraded || !res.OK {
		t.Fatalf("expected graceful OFFLINE_DEGRADED, got %+v", res)
	}

	// 6. Interactive prompt parser
	var promptOut bytes.Buffer
	if !PromptYesNo(strings.NewReader("y\n"), &promptOut, "1.0.0", "v1.1.0") {
		t.Fatal("PromptYesNo('y') expected true")
	}
	if PromptYesNo(strings.NewReader("n\n"), &promptOut, "1.0.0", "v1.1.0") {
		t.Fatal("PromptYesNo('n') expected false")
	}
}

func exitCode(err error) int {
	if err == nil {
		return diag.ExitOK
	}
	var de *diag.Error
	if errors.As(err, &de) {
		return de.Kind.ExitCode()
	}
	return diag.ExitRuntime
}

func TestResolvConfNameserversAndFallbackClient(t *testing.T) {
	dir := t.TempDir()
	missingPrimary := filepath.Join(dir, "no-etc-resolv.conf")
	termuxResolv := filepath.Join(dir, "termux-resolv.conf")
	if err := os.WriteFile(termuxResolv, []byte("# Termux DNS\nnameserver 8.8.8.8\nnameserver 2001:4860:4860::8888\nnameserver invalid-ip\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	// When primary is missing, fallback nameservers MUST be extracted.
	ns := resolvConfNameservers(missingPrimary, termuxResolv)
	if len(ns) != 2 || ns[0] != "8.8.8.8" || ns[1] != "2001:4860:4860::8888" {
		t.Fatalf("resolvConfNameservers fallback = %v, want [8.8.8.8 2001:4860:4860::8888]", ns)
	}

	// When primary exists, no fallback override is needed (returns nil).
	existingPrimary := filepath.Join(dir, "etc-resolv.conf")
	if err := os.WriteFile(existingPrimary, []byte("nameserver 1.1.1.1\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if ns := resolvConfNameservers(existingPrimary, termuxResolv); len(ns) != 0 {
		t.Fatalf("expected nil when primary resolv.conf exists, got %v", ns)
	}

	// Fallback HTTP client MUST preserve timeout and install custom transport when nameservers are provided.
	client := newHTTPClientWithNameservers(3*time.Second, []string{"8.8.8.8"})
	if client.Timeout != 3*time.Second {
		t.Fatalf("timeout = %v, want 3s", client.Timeout)
	}
	if client.Transport == nil {
		t.Fatalf("expected custom http.Transport when fallback nameservers are configured")
	}
}

func TestSessionHookMultiProfileResolution(t *testing.T) {
	hookPath := filepath.Join("..", "..", "scripts", "galdra-session-hook.sh")
	if _, err := os.Stat(hookPath); err != nil {
		t.Fatalf("missing session hook script: %v", err)
	}

	tmp := t.TempDir()
	primaryBinDir := filepath.Join(tmp, ".local", "bin")
	profileHome := filepath.Join(tmp, ".agy-profiles", "account2")
	pathBinDir := filepath.Join(tmp, "path-bin")
	isolatedHome := filepath.Join(tmp, "isolated-home")
	for _, d := range []string{primaryBinDir, profileHome, pathBinDir, isolatedHome} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}

	mockScript := "#!/usr/bin/env bash\necho '{\"state\":\"UPDATE_AVAILABLE\",\"current_version\":\"1.0.0\",\"latest_version\":\"1.1.4\"}'\n"
	for _, bin := range []string{
		filepath.Join(primaryBinDir, "galdra"),
		filepath.Join(pathBinDir, "galdra"),
	} {
		if err := os.WriteFile(bin, []byte(mockScript), 0o755); err != nil {
			t.Fatal(err)
		}
	}

	// Case 1: Redirected multi-profile HOME (~/.agy-profiles/account2) without GALDRA_BIN or PATH entry.
	cmd1 := exec.Command("bash", hookPath)
	cmd1.Env = []string{"PATH=/usr/bin:/bin", "HOME=" + profileHome}
	out1, err := cmd1.CombinedOutput()
	if err != nil {
		t.Fatalf("multi-profile hook exited non-zero: %v (%s)", err, string(out1))
	}
	if !strings.Contains(string(out1), "[GALDRA UPDATE AVAILABLE] 1.0.0 -> 1.1.4") {
		t.Fatalf("multi-profile hook output = %q, want update notice", string(out1))
	}

	// Case 2: PATH fallback when HOME has no .local/bin/galdra and GALDRA_BIN is unset.
	cmd2 := exec.Command("bash", hookPath)
	cmd2.Env = []string{"PATH=" + pathBinDir + ":/usr/bin:/bin", "HOME=" + isolatedHome}
	out2, err := cmd2.CombinedOutput()
	if err != nil {
		t.Fatalf("PATH fallback hook exited non-zero: %v (%s)", err, string(out2))
	}
	if !strings.Contains(string(out2), "[GALDRA UPDATE AVAILABLE] 1.0.0 -> 1.1.4") {
		t.Fatalf("PATH fallback hook output = %q, want update notice", string(out2))
	}

	// Case 3: CI=true must remain strictly silent.
	cmd3 := exec.Command("bash", hookPath)
	cmd3.Env = []string{"PATH=" + pathBinDir + ":/usr/bin:/bin", "HOME=" + profileHome, "CI=true"}
	out3, err := cmd3.CombinedOutput()
	if err != nil {
		t.Fatalf("CI=true hook exited non-zero: %v (%s)", err, string(out3))
	}
	if strings.TrimSpace(string(out3)) != "" {
		t.Fatalf("CI=true hook output = %q, want empty", string(out3))
	}
}
