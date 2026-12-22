package gh

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestGet5xxRetry(t *testing.T) {
	var n int
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n++
		if r.URL.Path == "/nf" {
			w.WriteHeader(404)
			return
		}
		if n < 3 {
			w.WriteHeader(503)
			return
		}
		w.Write([]byte(`{}`))
	}))
	defer s.Close()
	var slept []time.Duration
	old := sleepFn
	sleepFn = func(d time.Duration) { slept = append(slept, d) }
	defer func() { sleepFn = old }()
	c := &Client{Base: s.URL, HTTP: s.Client()}
	var v map[string]any
	if _, err := c.Get("/ok", &v); err != nil || len(slept) != 2 || slept[0] != time.Second || slept[1] != 2*time.Second {
		t.Fatal(err, slept)
	}
	n = 0
	if _, err := c.Get("/nf", &v); err == nil || n != 1 {
		t.Fatal("404 must not retry", n)
	}
}
