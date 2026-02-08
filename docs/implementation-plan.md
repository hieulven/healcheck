# Implementation Plan - healcheck

## Phase 1: Project Skeleton

**Goal**: Compilable binary that prints "hello" and exits.

1. `go mod init healcheck`
2. Create `main.go` with flag parsing (`--concurrency`, `--timeout`, `--retries`, `--version`, `--help`)
3. Create `internal/` directory structure
4. Verify: `go build -o healcheck && ./healcheck --help`

**Files**: `go.mod`, `main.go`

---

## Phase 2: Input Parser

**Goal**: Read URLs from file or stdin into a structured slice.

1. Implement `internal/input/reader.go`:
   - `ReadURLs(r io.Reader) ([]URLEntry, error)`
   - Line-by-line scanning, skip blanks and `#` comments
   - Default scheme to `https://` if missing
   - Parse and validate each URL
2. Write `internal/input/reader_test.go`:
   - Valid URLs, blank lines, comments, missing scheme, malformed URLs
3. Wire into `main.go`: detect file arg vs stdin, call `ReadURLs`, print entries for verification

**Files**: `internal/input/reader.go`, `internal/input/reader_test.go`

---

## Phase 3: HTTP Prober

**Goal**: Check a single URL and return status + timing.

1. Implement `internal/prober/prober.go`:
   - `Probe(ctx, url, cfg) ProbeResult`
   - HEAD request with configured timeout
   - GET fallback on 4xx/5xx
   - Exponential backoff retries
   - Duration measurement
2. Write `internal/prober/prober_test.go`:
   - Use `net/http/httptest` for: 200 response, 500 response, HEAD-fails-GET-succeeds, timeout, redirect chain

**Files**: `internal/prober/prober.go`, `internal/prober/prober_test.go`

---

## Phase 4: Checker Pool

**Goal**: Run probes concurrently with bounded parallelism.

1. Implement `internal/checker/result.go`:
   - `Status` type (UP/DOWN/INVALID), `Result` struct
2. Implement `internal/checker/checker.go`:
   - `Run(ctx, urls, cfg) []Result`
   - Fan-out to N workers via channel
   - Collect results, re-order to match input
   - Handle context cancellation
3. Write `internal/checker/checker_test.go`:
   - Verify concurrency bound (track peak goroutines)
   - Verify result ordering matches input
   - Verify context cancellation stops workers

**Files**: `internal/checker/result.go`, `internal/checker/checker.go`, `internal/checker/checker_test.go`

---

## Phase 5: Output Renderer

**Goal**: Print results as an aligned, readable table.

1. Implement `internal/output/table.go`:
   - `PrintTable(w io.Writer, results []Result)`
   - Tabwriter-based alignment
   - Terminal color detection (check `os.Stdout` is a tty)
   - Summary line
2. Write `internal/output/table_test.go`:
   - Capture output to buffer, verify format and summary counts

**Files**: `internal/output/table.go`, `internal/output/table_test.go`

---

## Phase 6: Integration & Main Wiring

**Goal**: End-to-end working CLI.

1. Wire all components together in `main.go`:
   - Parse flags
   - Open file or use stdin
   - Call `input.ReadURLs`
   - Call `checker.Run`
   - Call `output.PrintTable`
   - Set up signal handling (SIGINT/SIGTERM → context cancel)
2. Handle edge cases:
   - No input (print usage)
   - File not found (error + exit 1)
3. Manual end-to-end test with a real URL file

**Files**: `main.go`

---

## Phase 7: Docker

**Goal**: Multi-stage Docker build producing a minimal image.

1. Write `Dockerfile` (see docker-strategy.md)
2. Create `testdata/urls.txt` with sample URLs for testing
3. Build and run:
   ```
   docker build -t healcheck .
   docker run healcheck < urls.txt
   ```

**Files**: `Dockerfile`, `testdata/urls.txt`

---

## Build Order & Dependencies

```
Phase 1 (skeleton)
    │
    ├── Phase 2 (input)     ── independent
    ├── Phase 3 (prober)    ── independent
    │
    Phase 4 (checker)       ── depends on 2 + 3
    Phase 5 (output)        ── depends on 4 (uses Result type)
    Phase 6 (main wiring)   ── depends on 2 + 4 + 5
    Phase 7 (docker)        ── depends on 6
```

Phases 2 and 3 can be built in parallel since they have no shared dependencies.

## Definition of Done

- [ ] `go build` succeeds with zero warnings
- [ ] `go test ./...` passes all tests
- [ ] `go vet ./...` is clean
- [ ] Manual test: `./healcheck testdata/urls.txt` produces correct table
- [ ] Docker: `docker run healcheck` works with piped input
