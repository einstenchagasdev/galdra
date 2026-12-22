// Package gh is the shared read-only GitHub REST/GraphQL client.
package gh

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

var (
	sleepFn                    = time.Sleep
	nowFn                      = time.Now
	maxRateLimitWait           = 65 * time.Second
	rateLimitNotice  io.Writer = os.Stderr
)

// rateWait derives the wait from Retry-After or X-RateLimit-Reset (0 = no guidance).
func rateWait(h http.Header) time.Duration {
	if n, err := strconv.Atoi(h.Get("Retry-After")); err == nil && n > 0 {
		return time.Duration(n) * time.Second
	}
	if n, err := strconv.ParseInt(h.Get("X-RateLimit-Reset"), 10, 64); err == nil && n > 0 {
		w := time.Unix(n, 0).Sub(nowFn()) + time.Second
		if w < time.Second {
			w = time.Second
		}
		return w
	}
	return 0
}

// Error is a structured probe failure.
type Error struct{ Reason, Message string }

func (e *Error) Error() string { return e.Message }

// Client talks to the GitHub REST API.
type Client struct {
	Base  string
	HTTP  *http.Client
	Token string
}

// NewClient builds a client with a 15s timeout and optional token from env.
func NewClient() *Client {
	t := os.Getenv("GITHUB_TOKEN")
	if t == "" {
		t = os.Getenv("GH_TOKEN")
	}
	return &Client{Base: "https://api.github.com", HTTP: &http.Client{Timeout: 15 * time.Second}, Token: t}
}

// get fetches url (absolute or path) and decodes JSON into v; returns Link next URL.
func (c *Client) Get(url string, v any) (string, error) {
	if strings.HasPrefix(url, "/") {
		url = c.Base + url
	}
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return "", &Error{"err_syntax_invalid", err.Error()}
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	if c.Token != "" {
		req.Header.Set("Authorization", "Bearer "+c.Token)
	}
	var resp *http.Response
	for attempt := 0; ; attempt++ {
		var err error
		resp, err = c.HTTP.Do(req)
		if err != nil {
			return "", &Error{"err_network", err.Error()}
		}
		if resp.StatusCode == 429 || (resp.StatusCode == 403 && resp.Header.Get("X-RateLimit-Remaining") == "0") {
			wait := rateWait(resp.Header)
			resp.Body.Close()
			if attempt < 2 && wait > 0 && wait <= maxRateLimitWait {
				fmt.Fprintf(rateLimitNotice, "rate limit: waiting %ds...\n", int(wait.Seconds()))
				sleepFn(wait)
				continue
			}
			return "", &Error{"err_rate_limit", fmt.Sprintf("rate limit exceeded (reset in %ds)", int(wait.Seconds()))}
		}
		if (resp.StatusCode == 502 || resp.StatusCode == 503 || resp.StatusCode == 504) && attempt < 2 {
			wait := rateWait(resp.Header)
			if wait <= 0 || wait > maxRateLimitWait {
				wait = time.Duration(attempt+1) * time.Second
			}
			resp.Body.Close()
			sleepFn(wait)
			continue
		}
		break
	}
	defer resp.Body.Close()
	switch {
	case resp.StatusCode == 404:
		return "", &Error{"err_not_found", "not found: " + url}
	case resp.StatusCode == 429 || (resp.StatusCode == 403 && resp.Header.Get("X-RateLimit-Remaining") == "0"):
		return "", &Error{"err_rate_limit", "rate limit exceeded"}
	case resp.StatusCode == 403:
		return "", &Error{"err_forbidden", "forbidden: " + url}
	case resp.StatusCode != 200:
		return "", &Error{"err_network", fmt.Sprintf("unexpected status %d", resp.StatusCode)}
	}
	if err := json.NewDecoder(resp.Body).Decode(v); err != nil {
		return "", &Error{"err_network", "decode: " + err.Error()}
	}
	return nextLink(resp.Header.Get("Link")), nil
}

func nextLink(h string) string {
	for _, p := range strings.Split(h, ",") {
		if strings.Contains(p, `rel="next"`) {
			s, e := strings.Index(p, "<"), strings.Index(p, ">")
			if s >= 0 && e > s {
				return p[s+1 : e]
			}
		}
	}
	return ""
}

// getOptional treats 403/404 as absent (ok=false); other errors still fail.
func (c *Client) GetOptional(url string, v any) (bool, error) {
	_, err := c.Get(url, v)
	if e, ok := err.(*Error); ok && (e.Reason == "err_not_found" || e.Reason == "err_forbidden") {
		return false, nil
	}
	return err == nil, err
}

// getSearchOptional treats 403/404/422 as unavailable (rate limits propagate) (ok=false).
func (c *Client) GetSearchOptional(url string, v any) (bool, error) {
	_, err := c.Get(url, v)
	if e, ok := err.(*Error); ok && (e.Reason == "err_not_found" || e.Reason == "err_forbidden") {
		return false, nil
	}
	if e, ok := err.(*Error); ok && e.Reason == "err_network" && strings.Contains(e.Message, "status 422") {
		return false, nil
	}
	return err == nil, err
}

// postGraphQL posts a query; ok=false on any degradation (no token, HTTP or GraphQL errors).
func (c *Client) PostGraphQL(query string, vars map[string]any, out any) (bool, error) {
	if c.Token == "" {
		return false, nil
	}
	body, _ := json.Marshal(map[string]any{"query": query, "variables": vars})
	req, err := http.NewRequest(http.MethodPost, c.Base+"/graphql", bytes.NewReader(body))
	if err != nil {
		return false, nil
	}
	req.Header.Set("Authorization", "Bearer "+c.Token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return false, nil
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return false, nil
	}
	var env struct {
		Data   json.RawMessage `json:"data"`
		Errors []any           `json:"errors"`
	}
	if json.NewDecoder(resp.Body).Decode(&env) != nil || len(env.Errors) > 0 || len(env.Data) == 0 {
		return false, nil
	}
	return json.Unmarshal(env.Data, out) == nil, nil
}

// GetFile fetches a file via the Contents API and returns its decoded text; ok=false when absent.
func (c *Client) GetFile(repo, path string) (string, bool, error) {
	var f struct {
		Content  string `json:"content"`
		Encoding string `json:"encoding"`
	}
	ok, err := c.GetOptional("/repos/"+repo+"/contents/"+path, &f)
	if !ok || err != nil {
		return "", false, err
	}
	if f.Encoding != "base64" {
		return "", false, nil
	}
	b, derr := base64.StdEncoding.DecodeString(strings.ReplaceAll(f.Content, "\n", ""))
	if derr != nil {
		return "", false, nil
	}
	return string(b), true, nil
}

// Post sends a JSON POST (authenticated) and decodes the response into out when non-nil.
func (c *Client) Post(url string, reqBody, out any) (int, error) {
	if c.Token == "" {
		return 0, &Error{"err_forbidden", "missing GITHUB_TOKEN or GH_TOKEN"}
	}
	if strings.HasPrefix(url, "/") {
		url = c.Base + url
	}
	body, _ := json.Marshal(reqBody)
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return 0, &Error{"err_syntax_invalid", err.Error()}
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+c.Token)
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return 0, &Error{"err_network", err.Error()}
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case 200, 201, 202:
		if out != nil {
			if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
				return resp.StatusCode, &Error{"err_network", "decode: " + err.Error()}
			}
		}
		return resp.StatusCode, nil
	case 401, 403:
		return resp.StatusCode, &Error{"err_forbidden", "forbidden: " + url}
	case 404:
		return resp.StatusCode, &Error{"err_not_found", "not found: " + url}
	case 422:
		return resp.StatusCode, &Error{"err_syntax_invalid", "unprocessable: " + url}
	case 429:
		return resp.StatusCode, &Error{"err_rate_limit", "rate limit exceeded"}
	}
	return resp.StatusCode, &Error{"err_network", fmt.Sprintf("unexpected status %d", resp.StatusCode)}
}
