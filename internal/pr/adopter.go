// Zero-DB sovereign adopter ledger parsing, identity hashing, and release download stats.
package pr

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/brontesiastudio/galdra/internal/diag"
)

type AdopterRecord struct {
	UserNumber   int    `json:"user_number"`
	IDHash       string `json:"id_hash"`
	Handle       string `json:"handle,omitempty"`
	Version      string `json:"version,omitempty"`
	RegisteredAt string `json:"registered_at"`
}

type AdopterStats struct {
	OK               bool           `json:"ok"`
	Command          string         `json:"command"`
	TotalAdopters    int            `json:"total_adopters"`
	LatestNumber     int            `json:"latest_number"`
	LocalAdopter     *AdopterRecord `json:"local_adopter,omitempty"`
	ReleaseDownloads int            `json:"release_downloads,omitempty"`
	OnlineFetched    bool           `json:"online_fetched"`
}

// ParseAdoptersJSONL enforces strict 1..N monotonicity, 64-hex id_hash, and zero duplicates.
func ParseAdoptersJSONL(raw string) ([]AdopterRecord, error) {
	records, seen := []AdopterRecord{}, make(map[string]int)
	for i, line := range strings.Split(raw, "\n") {
		if line = strings.TrimSpace(line); line == "" {
			continue
		}
		var rec AdopterRecord
		if err := json.Unmarshal([]byte(line), &rec); err != nil {
			return nil, diag.Contract("adopter", diag.ReasonDAGImmutability, fmt.Sprintf("line %d: malformed JSONL: %v", i+1, err))
		}
		h, ok := normalizeSHA256Hex(rec.IDHash)
		if rec.UserNumber != len(records)+1 || !ok {
			return nil, diag.Contract("adopter", diag.ReasonDAGImmutability, fmt.Sprintf("line %d: expected monotonic user_number %d and 64-hex id_hash", i+1, len(records)+1))
		}
		if prev, dup := seen[h]; dup {
			return nil, diag.Contract("adopter", diag.ReasonDAGImmutability, fmt.Sprintf("line %d: duplicate id_hash (already #%d)", i+1, prev))
		}
		rec.IDHash, seen[h] = h, rec.UserNumber
		records = append(records, rec)
	}
	return records, nil
}

// NextAdopterNumber deduplicates existing idHash idempotently or returns len(records)+1.
func NextAdopterNumber(records []AdopterRecord, idHash string) (int, bool, error) {
	h, ok := normalizeSHA256Hex(idHash)
	if !ok {
		return 0, false, diag.Contract("adopter", diag.ReasonInvalidFlag, fmt.Sprintf("invalid 64-hex id_hash %q", idHash))
	}
	for _, rec := range records {
		if strings.EqualFold(rec.IDHash, h) {
			return rec.UserNumber, true, nil
		}
	}
	return len(records) + 1, false, nil
}

// HashAdopterIdentity computes a deterministic salted SHA-256 hex digest without storing PII.
func HashAdopterIdentity(repoSalt, numericID string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(repoSalt) + ":" + strings.TrimSpace(numericID)))
	return hex.EncodeToString(sum[:])
}

// LoadLocalAdopter reads ~/.config/galdra/adopter.json; returns (nil, nil) when absent.
func LoadLocalAdopter(path string) (*AdopterRecord, error) {
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, diag.Runtime("adopter", diag.ReasonIO, fmt.Sprintf("read %s: %v", path, err))
	}
	var rec AdopterRecord
	if err := json.Unmarshal(raw, &rec); err != nil {
		return nil, diag.Contract("adopter", diag.ReasonInvalidFlag, fmt.Sprintf("parse %s: %v", path, err))
	}
	h, ok := normalizeSHA256Hex(rec.IDHash)
	if rec.UserNumber < 1 || !ok {
		return nil, diag.Contract("adopter", diag.ReasonInvalidFlag, fmt.Sprintf("invalid adopter record in %s", path))
	}
	rec.IDHash = h
	return &rec, nil
}

// FetchReleaseDownloads sums assets[].download_count from a GitHub Releases API URL.
func FetchReleaseDownloads(ctx context.Context, apiURL string) (int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, apiURL, nil)
	if err != nil {
		return 0, diag.Contract("adopter", diag.ReasonInvalidFlag, fmt.Sprintf("invalid API URL: %v", err))
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "galdra-adopter-stats")
	resp, err := (&http.Client{Timeout: 5 * time.Second}).Do(req)
	if err != nil {
		return 0, diag.Runtime("adopter", diag.ReasonIO, fmt.Sprintf("fetch releases: %v", err))
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 0, diag.Runtime("adopter", diag.ReasonIO, fmt.Sprintf("releases API HTTP %d", resp.StatusCode))
	}
	var releases []struct {
		Assets []struct {
			DownloadCount int `json:"download_count"`
		} `json:"assets"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&releases); err != nil {
		return 0, diag.Runtime("adopter", diag.ReasonIO, fmt.Sprintf("decode releases: %v", err))
	}
	total := 0
	for _, rel := range releases {
		for _, a := range rel.Assets {
			if a.DownloadCount > 0 {
				total += a.DownloadCount
			}
		}
	}
	return total, nil
}

func normalizeSHA256Hex(raw string) (string, bool) {
	s := strings.ToLower(strings.TrimSpace(raw))
	_, err := hex.DecodeString(s)
	return s, len(s) == 64 && err == nil
}
