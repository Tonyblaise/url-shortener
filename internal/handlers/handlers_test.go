package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Tonyblaise/url-shortener/internal/store"
)

func TestHandleShorten_MethodNotAllowed(t *testing.T) {
	api := &API{Store: store.NewMemoryStore()}


	req := httptest.NewRequest(http.MethodGet, "/shorten", nil)
	rr := httptest.NewRecorder()

	api.HandleShorten(rr, req)

	if rr.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected %d, got %d", http.StatusMethodNotAllowed, rr.Code)
	}
}

func TestHandleShorten_BadJSON(t *testing.T) {
	api := &API{Store: store.NewMemoryStore()}

	req := httptest.NewRequest(http.MethodPost, "/shorten", bytes.NewBufferString("{bad json"))
	rr := httptest.NewRecorder()

	api.HandleShorten(rr, req)

	if rr.Code != http.StatusBadRequest {
		t.Fatalf("expected %d, got %d", http.StatusBadRequest, rr.Code)
	}
}

func TestHandleShorten_ReturnsShortCode_AndStoresURL(t *testing.T) {
	api := &API{Store: store.NewMemoryStore()}

	body := []byte(`{"url":"https://example.com/abc"}`)
	req := httptest.NewRequest(http.MethodPost, "/shorten", bytes.NewReader(body))
	rr := httptest.NewRecorder()

	api.HandleShorten(rr, req)

	if rr.Code != http.StatusOK {
		t.Fatalf("expected %d, got %d. body=%s", http.StatusOK, rr.Code, rr.Body.String())
	}
	if ct := rr.Header().Get("Content-Type"); ct != "application/json" {
		t.Fatalf("expected Content-Type application/json, got %q", ct)
	}

	
	var resp map[string]string
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("failed decoding response JSON: %v", err)
	}

	code := resp["short_code"]
	if code == "" {
		t.Fatalf(`expected response to include "short_code", got %#v`, resp)
	}

	
	gotURL, err := api.Store.Get(code)
	if err != nil {
		t.Fatalf("expected stored code to exist, got error: %v", err)
	}
	if gotURL != "https://example.com/abc" {
		t.Fatalf("expected stored URL %q, got %q", "https://example.com/abc", gotURL)
	}
}

func TestHandleRedirect_MethodNotAllowed(t *testing.T) {
	api := &API{Store: store.NewMemoryStore()}

	req := httptest.NewRequest(http.MethodPost, "/anything", nil)
	rr := httptest.NewRecorder()

	api.HandleRedirect(rr, req)

	if rr.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected %d, got %d", http.StatusMethodNotAllowed, rr.Code)
	}
}

func TestHandleRedirect_NotFound(t *testing.T) {
	api := &API{Store: store.NewMemoryStore()}

	req := httptest.NewRequest(http.MethodGet, "/missing", nil)
	rr := httptest.NewRecorder()

	api.HandleRedirect(rr, req)

	if rr.Code != http.StatusNotFound {
		t.Fatalf("expected %d, got %d", http.StatusNotFound, rr.Code)
	}
}

func TestHandleRedirect_Redirects(t *testing.T) {
	api := &API{Store: store.NewMemoryStore()}

	original := "https://example.com/original"
	code := api.Store.Save(original)

	req := httptest.NewRequest(http.MethodGet, "/"+code, nil)
	rr := httptest.NewRecorder()

	api.HandleRedirect(rr, req)

	if rr.Code != http.StatusFound {
		t.Fatalf("expected %d, got %d", http.StatusFound, rr.Code)
	}
	if loc := rr.Header().Get("Location"); loc != original {
		t.Fatalf("expected Location %q, got %q", original, loc)
	}
}