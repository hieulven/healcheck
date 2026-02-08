package input

import (
	"strings"
	"testing"
)

func TestReadURLs_ValidURLs(t *testing.T) {
	input := "https://example.com\nhttps://google.com\n"
	entries := ReadURLs(strings.NewReader(input))

	if len(entries) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(entries))
	}
	for _, e := range entries {
		if !e.Valid {
			t.Errorf("expected valid for %q", e.Raw)
		}
	}
}

func TestReadURLs_SkipsBlanksAndComments(t *testing.T) {
	input := "\n# this is a comment\nhttps://example.com\n\n# another\n"
	entries := ReadURLs(strings.NewReader(input))

	if len(entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(entries))
	}
	if entries[0].Raw != "https://example.com" {
		t.Errorf("unexpected raw: %q", entries[0].Raw)
	}
}

func TestReadURLs_DefaultScheme(t *testing.T) {
	input := "example.com\n"
	entries := ReadURLs(strings.NewReader(input))

	if len(entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(entries))
	}
	if !entries[0].Valid {
		t.Fatal("expected valid")
	}
	if entries[0].Parsed.Scheme != "https" {
		t.Errorf("expected https scheme, got %q", entries[0].Parsed.Scheme)
	}
}

func TestReadURLs_InvalidURL(t *testing.T) {
	input := "://broken\nnot a url at all\n"
	entries := ReadURLs(strings.NewReader(input))

	if len(entries) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(entries))
	}
	for _, e := range entries {
		if e.Valid {
			t.Errorf("expected invalid for %q", e.Raw)
		}
	}
}

func TestReadURLs_Empty(t *testing.T) {
	entries := ReadURLs(strings.NewReader(""))
	if len(entries) != 0 {
		t.Fatalf("expected 0 entries, got %d", len(entries))
	}
}
