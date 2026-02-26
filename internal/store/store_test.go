package store

import "testing"

func TestMemoryStore_SaveAndGet_IncrementsClicks(t *testing.T) {
	s := NewMemoryStore()

	longURL := "https://example.com/some/long/path"
	code := s.Save(longURL)

	if code == "" {
		t.Fatalf("expected non-empty short code")
	}
	if len(code) != 6 {
		t.Fatalf("expected code length 6, got %d (%q)", len(code), code)
	}

	gotURL, err := s.Get(code)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if gotURL != longURL {
		t.Fatalf("expected %q, got %q", longURL, gotURL)
	}

	
	s.mu.RLock()
	clicks := s.data[code].Clicks
	s.mu.RUnlock()

	if clicks != 1 {
		t.Fatalf("expected Clicks=1, got %d", clicks)
	}
}

func TestMemoryStore_Get_NotFound(t *testing.T) {
	s := NewMemoryStore()

	_, err := s.Get("missing")
	if err == nil {
		t.Fatalf("expected error for missing code, got nil")
	}
}