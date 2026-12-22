package gh

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPost(t *testing.T) {
	code := 201
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer t" {
			w.WriteHeader(401)
			return
		}
		w.WriteHeader(code)
		w.Write([]byte(`{"a":"b"}`))
	}))
	defer s.Close()
	c := &Client{Base: s.URL, HTTP: s.Client()}
	if _, err := c.Post("/x", nil, nil); err.(*Error).Reason != "err_forbidden" {
		t.Fatal(err)
	}
	c.Token = "t"
	var o map[string]string
	if st, err := c.Post("/x", map[string]int{"q": 1}, &o); err != nil || st != 201 || o["a"] != "b" {
		t.Fatal(st, err, o)
	}
	for c2, want := range map[int]string{404: "err_not_found", 422: "err_syntax_invalid", 429: "err_rate_limit", 500: "err_network", 403: "err_forbidden"} {
		code = c2
		if _, err := c.Post("/x", nil, nil); err.(*Error).Reason != want {
			t.Fatal(c2, err)
		}
	}
}
