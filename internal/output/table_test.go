package output

import (
	"bytes"
	"strings"
	"testing"
	"time"

	"healcheck/internal/checker"
)

func TestPrintTable_Format(t *testing.T) {
	results := []checker.Result{
		{URL: "https://example.com", Status: checker.StatusUp, StatusCode: 200, Duration: 120 * time.Millisecond},
		{URL: "https://down.example.com", Status: checker.StatusDown, StatusCode: 503, Duration: 340 * time.Millisecond},
		{URL: "not-a-url", Status: checker.StatusInvalid},
	}

	var buf bytes.Buffer
	PrintTable(&buf, results)
	out := buf.String()

	if !strings.Contains(out, "STATUS") {
		t.Error("missing header")
	}
	if !strings.Contains(out, "UP") {
		t.Error("missing UP status")
	}
	if !strings.Contains(out, "DOWN") {
		t.Error("missing DOWN status")
	}
	if !strings.Contains(out, "INVALID") {
		t.Error("missing INVALID status")
	}
	if !strings.Contains(out, "1 up, 1 down, 1 invalid out of 3 total") {
		t.Errorf("unexpected summary in output:\n%s", out)
	}
}

func TestPrintTable_ErrorMessage(t *testing.T) {
	results := []checker.Result{
		{URL: "https://timeout.example.com", Status: checker.StatusDown, Error: "context deadline exceeded"},
	}

	var buf bytes.Buffer
	PrintTable(&buf, results)
	out := buf.String()

	if !strings.Contains(out, "context deadline exceeded") {
		t.Errorf("expected error message in output:\n%s", out)
	}
}

func TestPrintTable_Empty(t *testing.T) {
	var buf bytes.Buffer
	PrintTable(&buf, nil)
	out := buf.String()

	if !strings.Contains(out, "0 up, 0 down, 0 invalid out of 0 total") {
		t.Errorf("unexpected summary for empty results:\n%s", out)
	}
}
