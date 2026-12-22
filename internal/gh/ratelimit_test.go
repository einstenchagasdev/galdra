package gh

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"testing"
	"time"
)

func setup(t *testing.T) *int {
	slept := 0
	sleepFn = func(d time.Duration) { slept++ }
	rateLimitNotice = io.Discard
	t.Cleanup(func() { sleepFn = time.Sleep; rateLimitNotice = os.Stderr })
	return &slept
}

func srv(limited int, hdr func(http.Header)) (*httptest.Server, *Client) {
	n := 0
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n++
		if n <= limited {
			hdr(w.Header())
			w.WriteHeader(429)
			return
		}
		w.Write([]byte(`{}`))
	}))
	return s, &Client{Base: s.URL, HTTP: s.Client()}
}

func TestRetryAfterAndReset(t *testing.T) {
	slept := setup(t)
	s, c := srv(1, func(h http.Header) { h.Set("Retry-After", "3") })
	defer s.Close()
	var v map[string]any
	if _, err := c.Get("/x", &v); err != nil || *slept != 1 {
		t.Fatal(err, *slept)
	}
	s2, c2 := srv(1, func(h http.Header) {
		h.Set("X-RateLimit-Reset", strconv.FormatInt(time.Now().Add(5*time.Second).Unix(), 10))
	})
	defer s2.Close()
	if _, err := c2.Get("/x", &v); err != nil {
		t.Fatal(err)
	}
}

func TestRateLimitFailClosed(t *testing.T) {
	setup(t)
	var v map[string]any
	s, c := srv(9, func(h http.Header) { h.Set("Retry-After", "120") })
	defer s.Close()
	if _, err := c.Get("/x", &v); err == nil || err.(*Error).Reason != "err_rate_limit" {
		t.Fatal(err)
	}
	s2, c2 := srv(9, func(h http.Header) { h.Set("Retry-After", "1") })
	defer s2.Close()
	if ok, err := c2.GetSearchOptional("/x", &v); ok || err == nil || err.(*Error).Reason != "err_rate_limit" {
		t.Fatal(ok, err)
	}
}
