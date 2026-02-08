package prober

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestProbe_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
	}))
	defer srv.Close()

	result := Probe(context.Background(), srv.URL, Config{Timeout: 5 * time.Second})

	if result.Err != nil {
		t.Fatalf("unexpected error: %v", result.Err)
	}
	if result.StatusCode != 200 {
		t.Errorf("expected 200, got %d", result.StatusCode)
	}
	if result.Duration == 0 {
		t.Error("expected non-zero duration")
	}
}

func TestProbe_ServerError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(500)
	}))
	defer srv.Close()

	result := Probe(context.Background(), srv.URL, Config{Timeout: 5 * time.Second})

	if result.Err != nil {
		t.Fatalf("unexpected error: %v", result.Err)
	}
	if result.StatusCode != 500 {
		t.Errorf("expected 500, got %d", result.StatusCode)
	}
}

func TestProbe_HEADFailsGETSucceeds(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodHead {
			w.WriteHeader(405)
			return
		}
		w.WriteHeader(200)
	}))
	defer srv.Close()

	result := Probe(context.Background(), srv.URL, Config{Timeout: 5 * time.Second})

	if result.Err != nil {
		t.Fatalf("unexpected error: %v", result.Err)
	}
	if result.StatusCode != 200 {
		t.Errorf("expected 200 from GET fallback, got %d", result.StatusCode)
	}
}

func TestProbe_Timeout(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(2 * time.Second)
		w.WriteHeader(200)
	}))
	defer srv.Close()

	result := Probe(context.Background(), srv.URL, Config{Timeout: 100 * time.Millisecond})

	if result.Err == nil {
		t.Fatal("expected timeout error")
	}
}

func TestProbe_Redirect(t *testing.T) {
	final := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
	}))
	defer final.Close()

	redirect := httptest.NewServer(http.RedirectHandler(final.URL, http.StatusFound))
	defer redirect.Close()

	result := Probe(context.Background(), redirect.URL, Config{Timeout: 5 * time.Second})

	if result.Err != nil {
		t.Fatalf("unexpected error: %v", result.Err)
	}
	if !isUp(result.StatusCode) {
		t.Errorf("expected up status, got %d", result.StatusCode)
	}
}

func TestProbe_RetrySuccess(t *testing.T) {
	attempts := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts++
		if attempts <= 2 {
			w.WriteHeader(500)
			return
		}
		w.WriteHeader(200)
	}))
	defer srv.Close()

	result := Probe(context.Background(), srv.URL, Config{
		Timeout: 5 * time.Second,
		Retries: 2,
	})

	if result.Err != nil {
		t.Fatalf("unexpected error: %v", result.Err)
	}
	if result.StatusCode != 200 {
		t.Errorf("expected 200 after retries, got %d", result.StatusCode)
	}
}
