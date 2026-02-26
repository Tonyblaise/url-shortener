package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Tonyblaise/url-shortener/internal/handlers"
	"github.com/Tonyblaise/url-shortener/internal/store"
)

func newTestMux() http.Handler {
	db := store.NewMemoryStore()
	api := &handlers.API{Store: db}

	mux := http.NewServeMux()
	mux.HandleFunc("/shorten", api.HandleShorten)
	mux.HandleFunc("/", api.HandleRedirect)
	return mux
}

func TestMux_ShorteningThenRedirectFlow(t *testing.T) {
	mux := newTestMux()

	
	shortenReq := httptest.NewRequest(http.MethodPost, "/shorten", bytes.NewBufferString(`{"url":"https://example.com/x"}`))
	shortenRes := httptest.NewRecorder()
	mux.ServeHTTP(shortenRes, shortenReq)

	if shortenRes.Code != http.StatusOK {
		t.Fatalf("expected %d, got %d. body=%s", http.StatusOK, shortenRes.Code, shortenRes.Body.String())
	}

	var payload map[string]string
	if err := json.NewDecoder(shortenRes.Body).Decode(&payload); err != nil {
		t.Fatalf("decode shorten response: %v", err)
	}


	code := payload["short_code"]
	if code == "" {
		t.Fatalf(`expected "short_code" in response, got %#v`, payload)
	}

	redirectReq := httptest.NewRequest(http.MethodGet, "/"+code, nil)
	redirectRes := httptest.NewRecorder()
	mux.ServeHTTP(redirectRes, redirectReq)

	if redirectRes.Code != http.StatusFound {
		t.Fatalf("expected %d, got %d", http.StatusFound, redirectRes.Code)
	}
	if loc := redirectRes.Header().Get("Location"); loc != "https://example.com/x" {
		t.Fatalf("expected Location %q, got %q", "https://example.com/x", loc)
	}
}
