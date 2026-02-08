# Requirements - healcheck

## Overview

A CLI tool that reads a list of URLs and concurrently checks their HTTP health status, reporting which are up or down with response times.

## Functional Requirements

### FR-1: Input

- Read URLs from a text file (one URL per line) specified as a CLI argument
- Read URLs from stdin when no file is provided (supports piping)
- Blank lines and lines starting with `#` are ignored
- URLs missing a scheme default to `https://`

### FR-2: Health Checking

- Use HTTP **HEAD** as the primary check method
- **Fall back to GET** if HEAD returns a 4xx/5xx or connection error
- A URL is **up** if the final response status code is 2xx or 3xx
- A URL is **down** if the status code is 4xx/5xx or the request fails entirely
- Malformed/invalid URLs are included in results with status **invalid**
- Follow redirects (up to a reasonable limit, e.g. 10 hops)

### FR-3: Retries

- Support a `--retries` flag (default: `0`, no retries)
- On failure, retry up to N times before marking as down
- Use exponential backoff between retries (base 1s: 1s, 2s, 4s, ...)

### FR-4: Concurrency

- Check URLs concurrently using goroutines
- `--concurrency` flag controls max parallel checks (default: `10`)
- `--timeout` flag sets per-request timeout in seconds (default: `10`)

### FR-5: Output

- Default output is a human-readable table to stdout:
  ```
  STATUS  CODE  TIME     URL
  UP      200   120ms    https://example.com
  DOWN    503   340ms    https://broken.example.com
  DOWN    ---   timeout  https://unreachable.example.com
  INVALID ---   ---      not-a-url
  ```
- Summary line at the end: `N up, N down, N invalid out of N total`
- Warnings and errors go to stderr

### FR-6: Exit Code

- Always exit `0` on successful execution regardless of URL health results
- Exit non-zero only on fatal errors (e.g. input file not found)

## Non-Functional Requirements

### NFR-1: Performance

- Should handle 100+ URLs without noticeable lag
- Concurrency model must not leak goroutines

### NFR-2: Portability

- Build as a static binary (no CGO dependencies)
- Run in a minimal Docker container (scratch or distroless)

### NFR-3: Simplicity

- Single-binary, zero config file, flags only
- No external dependencies beyond the Go standard library (if feasible)

## CLI Interface

```
healcheck [flags] [file]

Flags:
  --concurrency int   Max parallel checks (default 10)
  --timeout int       Per-request timeout in seconds (default 10)
  --retries int       Number of retries on failure (default 0)
  --help              Show help
  --version           Show version

Arguments:
  file                Path to URL list file (reads stdin if omitted)
```

## Use Cases

| # | Actor | Action | Expected Result |
|---|-------|--------|-----------------|
| UC-1 | Dev | `healcheck urls.txt` | Table of results printed to terminal |
| UC-2 | Dev | `cat urls.txt \| healcheck` | Same results via stdin pipe |
| UC-3 | CI script | `healcheck --timeout=5 --retries=2 urls.txt` | Checks with 5s timeout, 2 retries |
| UC-4 | Dev | `healcheck` (no file, no stdin pipe) | Prints help/usage and exits |
| UC-5 | Dev | `healcheck missing.txt` | Error to stderr, exit non-zero |

## Out of Scope (for POC)

- JSON/CSV output formats
- Custom HTTP headers or authentication
- Persistent history or scheduling
- TLS certificate validation reporting
- Webhook/notification integration
