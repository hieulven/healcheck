package input

import (
	"bufio"
	"io"
	"net/url"
	"strings"
)

type URLEntry struct {
	Raw    string   // Original line from input
	Parsed *url.URL // nil if invalid
	Valid  bool
}

func ReadURLs(r io.Reader) []URLEntry {
	var entries []URLEntry
	scanner := bufio.NewScanner(r)

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		entry := URLEntry{Raw: line}

		// Default scheme to https if missing
		normalized := line
		if !strings.Contains(normalized, "://") {
			normalized = "https://" + normalized
		}

		parsed, err := url.Parse(normalized)
		if err != nil || parsed.Host == "" {
			entry.Valid = false
		} else {
			entry.Parsed = parsed
			entry.Valid = true
		}

		entries = append(entries, entry)
	}

	return entries
}

// ReadURLsFromStrings is a convenience wrapper for creating entries from a string slice.
func ReadURLsFromStrings(urls []string) []URLEntry {
	return ReadURLs(strings.NewReader(strings.Join(urls, "\n")))
}
