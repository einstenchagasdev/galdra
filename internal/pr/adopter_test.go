package pr

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParseAdoptersJSONLValid(t *testing.T) {
	h1 := HashAdopterIdentity("galdra-adopter-v1", "101")
	h2 := HashAdopterIdentity("galdra-adopter-v1", "202")
	raw := fmt.Sprintf(
		"{\"user_number\":1,\"id_hash\":%q,\"registered_at\":\"2026-12-25T00:00:00Z\"}\n\n{\"user_number\":2,\"id_hash\":%q,\"handle\":\"dev2\",\"version\":\"v1.2.0\",\"registered_at\":\"2026-12-25T01:00:00Z\"}\n",
		h1, h2,
	)

	recs, err := ParseAdoptersJSONL(raw)
	if err != nil {
		t.Fatalf("ParseAdoptersJSONL failed: %v", err)
	}
	if len(recs) != 2 || recs[0].UserNumber != 1 || recs[1].UserNumber != 2 {
		t.Fatalf("unexpected records: %+v", recs)
	}
}

func TestParseAdoptersJSONLRejectsGapsDuplicatesAndInvalidHash(t *testing.T) {
	h1 := HashAdopterIdentity("galdra-adopter-v1", "101")
	h2 := HashAdopterIdentity("galdra-adopter-v1", "202")

	cases := []struct {
		name string
		raw  string
	}{
		{
			name: "gap_in_user_number",
			raw: fmt.Sprintf(
				"{\"user_number\":1,\"id_hash\":%q,\"registered_at\":\"2026-12-25T00:00:00Z\"}\n{\"user_number\":3,\"id_hash\":%q,\"registered_at\":\"2026-12-25T01:00:00Z\"}\n",
				h1, h2,
			),
		},
		{
			name: "duplicate_id_hash",
			raw: fmt.Sprintf(
				"{\"user_number\":1,\"id_hash\":%q,\"registered_at\":\"2026-12-25T00:00:00Z\"}\n{\"user_number\":2,\"id_hash\":%q,\"registered_at\":\"2026-12-25T01:00:00Z\"}\n",
				h1, strings.ToUpper(h1),
			),
		},
		{
			name: "short_invalid_hash",
			raw:  "{\"user_number\":1,\"id_hash\":\"deadbeef\",\"registered_at\":\"2026-12-25T00:00:00Z\"}\n",
		},
		{
			name: "malformed_json",
			raw:  "{not-valid-json}\n",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := ParseAdoptersJSONL(tc.raw); err == nil {
				t.Fatalf("expected error for %s, got nil", tc.name)
			}
		})
	}
}

func TestNextAdopterNumberIdempotentAndNext(t *testing.T) {
	h1 := HashAdopterIdentity("galdra-adopter-v1", "101")
	h2 := HashAdopterIdentity("galdra-adopter-v1", "202")
	recs := []AdopterRecord{
		{UserNumber: 1, IDHash: h1, RegisteredAt: "2026-12-25T00:00:00Z"},
	}

	num, existing, err := NextAdopterNumber(recs, strings.ToUpper(h1))
	if err != nil || !existing || num != 1 {
		t.Fatalf("expected existing #1, got num=%d existing=%v err=%v", num, existing, err)
	}

	num, existing, err = NextAdopterNumber(recs, h2)
	if err != nil || existing || num != 2 {
		t.Fatalf("expected new #2, got num=%d existing=%v err=%v", num, existing, err)
	}

	if _, _, err := NextAdopterNumber(recs, "not-a-hash"); err == nil {
		t.Fatalf("expected error for invalid id_hash")
	}
}

func TestHashAdopterIdentityDeterministic(t *testing.T) {
	a := HashAdopterIdentity("galdra-adopter-v1", "42")
	b := HashAdopterIdentity(" galdra-adopter-v1 ", " 42 ")
	c := HashAdopterIdentity("galdra-adopter-v1", "43")
	if len(a) != 64 || a != b || a == c {
		t.Fatalf("unexpected hashes: a=%q b=%q c=%q", a, b, c)
	}
}

func TestLoadLocalAdopter(t *testing.T) {
	dir := t.TempDir()
	missing := filepath.Join(dir, "adopter.json")
	rec, err := LoadLocalAdopter(missing)
	if err != nil || rec != nil {
		t.Fatalf("expected (nil, nil) for absent file, got (%+v, %v)", rec, err)
	}

	want := AdopterRecord{
		UserNumber:   7,
		IDHash:       HashAdopterIdentity("galdra-adopter-v1", "777"),
		Version:      "v1.2.0",
		RegisteredAt: "2026-12-25T02:00:00Z",
	}
	encoded, err := json.Marshal(want)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if err := os.WriteFile(missing, encoded, 0o600); err != nil {
		t.Fatalf("write: %v", err)
	}
	got, err := LoadLocalAdopter(missing)
	if err != nil || got == nil || got.UserNumber != 7 || got.IDHash != want.IDHash {
		t.Fatalf("unexpected local adopter: got=%+v err=%v", got, err)
	}
}

func TestFetchReleaseDownloadsLocalHTTPServer(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/releases":
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`[
				{"assets":[{"download_count":12},{"download_count":8}]},
				{"assets":[{"download_count":25}]}
			]`))
		default:
			w.WriteHeader(http.StatusInternalServerError)
		}
	}))
	defer srv.Close()

	total, err := FetchReleaseDownloads(context.Background(), srv.URL+"/releases")
	if err != nil {
		t.Fatalf("FetchReleaseDownloads failed: %v", err)
	}
	if total != 45 {
		t.Fatalf("expected 45 total downloads, got %d", total)
	}

	if _, err := FetchReleaseDownloads(context.Background(), srv.URL+"/fail"); err == nil {
		t.Fatalf("expected error on HTTP 500")
	}
}
