package api

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/fahid/dev-cache/internal/config"
	"github.com/fahid/dev-cache/internal/store"
)

func testConfig(overrides config.Config) config.Config {
	cfg := config.Config{
		CORSOrigins: []string{"*"},
		MaxBody:     1048576,
	}
	if overrides.Token != "" {
		cfg.Token = overrides.Token
	}
	if overrides.CORSOrigins != nil {
		cfg.CORSOrigins = overrides.CORSOrigins
	}
	if overrides.MaxBody != 0 {
		cfg.MaxBody = overrides.MaxBody
	}
	return cfg
}

func newTestServer(t *testing.T, overrides config.Config) *httptest.Server {
	t.Helper()
	return httptest.NewServer(NewRouter(store.New(), testConfig(overrides)))
}

func TestCRUDRoundTrip(t *testing.T) {
	server := newTestServer(t, config.Config{})
	defer server.Close()

	resp, err := http.Post(server.URL+"/users/123", "application/json", strings.NewReader(`{"name":"Ada"}`))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("set status: got %d, want %d", resp.StatusCode, http.StatusCreated)
	}

	resp, err = http.Get(server.URL + "/users/123")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("get status: got %d, want %d", resp.StatusCode, http.StatusOK)
	}
	body, _ := io.ReadAll(resp.Body)
	if string(body) != `{"name":"Ada"}` {
		t.Fatalf("got %q", body)
	}
	if ct := resp.Header.Get("Content-Type"); ct != "application/json" {
		t.Fatalf("content-type: got %q", ct)
	}

	req, _ := http.NewRequest(http.MethodDelete, server.URL+"/users/123", nil)
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("delete status: got %d, want %d", resp.StatusCode, http.StatusNoContent)
	}

	resp, err = http.Get(server.URL + "/users/123")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("get after delete: got %d, want %d", resp.StatusCode, http.StatusNotFound)
	}
}

func TestTTLExpiry(t *testing.T) {
	s := store.New()
	now := time.Unix(100, 0)
	s.SetNow(func() time.Time { return now })

	server := httptest.NewServer(NewRouter(s, testConfig(config.Config{})))
	defer server.Close()

	resp, err := http.Post(server.URL+"/temp?ttl=1", "text/plain", strings.NewReader("hello"))
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()

	resp, err = http.Get(server.URL + "/temp")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("before expiry: got %d", resp.StatusCode)
	}

	now = now.Add(2 * time.Second)
	resp, err = http.Get(server.URL + "/temp")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("after expiry: got %d, want %d", resp.StatusCode, http.StatusNotFound)
	}
}

func TestHead(t *testing.T) {
	server := newTestServer(t, config.Config{})
	defer server.Close()

	req, _ := http.NewRequest(http.MethodHead, server.URL+"/missing", nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusNotFound {
		t.Fatalf("head missing: got %d", resp.StatusCode)
	}

	_, _ = http.Post(server.URL+"/exists", "text/plain", strings.NewReader("x"))
	req, _ = http.NewRequest(http.MethodHead, server.URL+"/exists", nil)
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("head exists: got %d", resp.StatusCode)
	}
}

func TestAuthRequired(t *testing.T) {
	server := newTestServer(t, config.Config{
		Token:       "secret-token",
		CORSOrigins: []string{"http://localhost:3000"},
	})
	defer server.Close()

	resp, err := http.Get(server.URL + "/key")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("unauthenticated: got %d", resp.StatusCode)
	}

	req, _ := http.NewRequest(http.MethodPost, server.URL+"/key", strings.NewReader("val"))
	req.Header.Set("Authorization", "Bearer secret-token")
	resp, err = http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("authenticated set: got %d", resp.StatusCode)
	}

	resp, err = http.Get(server.URL + "/_health")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("health bypass: got %d", resp.StatusCode)
	}
}

func TestCORSPreflight(t *testing.T) {
	server := newTestServer(t, config.Config{CORSOrigins: []string{"http://localhost:3000"}})
	defer server.Close()

	req, _ := http.NewRequest(http.MethodOptions, server.URL+"/key", nil)
	req.Header.Set("Origin", "http://localhost:3000")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()

	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("preflight status: got %d", resp.StatusCode)
	}
	if origin := resp.Header.Get("Access-Control-Allow-Origin"); origin != "http://localhost:3000" {
		t.Fatalf("allow-origin: got %q", origin)
	}
	if methods := resp.Header.Get("Access-Control-Allow-Methods"); !strings.Contains(methods, "GET") {
		t.Fatalf("allow-methods: got %q", methods)
	}
}

func TestHealthAndStats(t *testing.T) {
	server := newTestServer(t, config.Config{})
	defer server.Close()

	resp, err := http.Get(server.URL + "/_health")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if !strings.Contains(string(body), `"status":"ok"`) {
		t.Fatalf("health body: %q", body)
	}

	_, _ = http.Post(server.URL+"/a", "text/plain", strings.NewReader("1"))
	resp, err = http.Get(server.URL + "/_stats")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ = io.ReadAll(resp.Body)
	if !strings.Contains(string(body), `"keys":1`) {
		t.Fatalf("stats body: %q", body)
	}
}
