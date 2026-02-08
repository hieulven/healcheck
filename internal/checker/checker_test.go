package checker

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"healcheck/internal/input"
)

func TestRun_OrderPreserved(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
	}))
	defer srv.Close()

	entries := input.ReadURLsFromStrings([]string{srv.URL, srv.URL, srv.URL})

	cfg := Config{
		Concurrency: 2,
		Timeout:     5 * time.Second,
	}

	results := Run(context.Background(), entries, cfg)

	if len(results) != 3 {
		t.Fatalf("expected 3 results, got %d", len(results))
	}
	for i, r := range results {
		if r.URL != srv.URL {
			t.Errorf("result[%d] URL mismatch: got %q", i, r.URL)
		}
		if r.Status != StatusUp {
			t.Errorf("result[%d] expected UP, got %s", i, r.Status)
		}
	}
}

func TestRun_InvalidEntry(t *testing.T) {
	entries := []input.URLEntry{
		{Raw: "not-valid", Valid: false},
	}

	cfg := Config{
		Concurrency: 1,
		Timeout:     5 * time.Second,
	}

	results := Run(context.Background(), entries, cfg)

	if len(results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(results))
	}
	if results[0].Status != StatusInvalid {
		t.Errorf("expected INVALID, got %s", results[0].Status)
	}
}

func TestRun_ContextCancel(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(5 * time.Second)
		w.WriteHeader(200)
	}))
	defer srv.Close()

	entries := input.ReadURLsFromStrings([]string{srv.URL})

	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()

	cfg := Config{
		Concurrency: 1,
		Timeout:     10 * time.Second,
	}

	results := Run(ctx, entries, cfg)

	if len(results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(results))
	}
	if results[0].Status != StatusDown {
		t.Errorf("expected DOWN on cancel, got %s", results[0].Status)
	}
}
