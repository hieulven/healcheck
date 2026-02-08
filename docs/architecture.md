# Architecture - healcheck

## High-Level Structure

```
┌─────────────────────────────────────────────────┐
│                     main                         │
│  Parse flags → Read input → Run checker → Print  │
└─────────┬───────────┬──────────────┬─────────────┘
          │           │              │
     ┌────▼───┐  ┌────▼─────┐  ┌────▼────┐
     │ input  │  │ checker  │  │ output  │
     │ parser │  │ (pool)   │  │ renderer│
     └────────┘  └────┬─────┘  └─────────┘
                      │
                 ┌────▼─────┐
                 │  http    │
                 │  prober  │
                 └──────────┘
```

## Package Layout

```
healcheck/
├── main.go              # Entry point: flag parsing, orchestration
├── internal/
│   ├── input/
│   │   └── reader.go    # Read & validate URLs from file or stdin
│   ├── checker/
│   │   ├── checker.go   # Concurrency pool, dispatches probes
│   │   └── result.go    # Result type definitions
│   ├── prober/
│   │   └── prober.go    # HTTP HEAD/GET logic, retries, timeout
│   └── output/
│       └── table.go     # Format results as aligned table
├── go.mod
├── Dockerfile
└── docs/
```

## Component Design

### 1. Input Parser (`internal/input`)

**Responsibility**: Read raw text, produce a clean list of URLs.

```go
type URLEntry struct {
    Raw      string // Original line from input
    Parsed   *url.URL
    Valid    bool
}

func ReadURLs(r io.Reader) ([]URLEntry, error)
```

- Reads line by line via `bufio.Scanner`
- Skips blank lines and `#` comments
- Prepends `https://` if no scheme present
- Parses with `net/url.Parse`; sets `Valid=false` on failure (does not error out)

### 2. Checker Pool (`internal/checker`)

**Responsibility**: Orchestrate concurrent health checks with bounded parallelism.

```go
type Config struct {
    Concurrency int
    Timeout     time.Duration
    Retries     int
}

type Result struct {
    URL        string
    Status     Status        // UP, DOWN, INVALID
    StatusCode int           // HTTP code or 0
    Duration   time.Duration // Round-trip time
    Error      string        // Empty if no error
}

func Run(ctx context.Context, urls []input.URLEntry, cfg Config) []Result
```

**Concurrency model**:

```
         urls channel
              │
    ┌─────────┼─────────┐
    ▼         ▼         ▼
 worker 1  worker 2  worker N   (N = --concurrency)
    │         │         │
    └─────────┼─────────┘
              ▼
       results channel
              │
              ▼
        []Result (ordered)
```

- A **producer** sends `URLEntry` values into a buffered channel
- **N worker goroutines** read from the channel, call the prober, send results
- A **collector** receives results and assembles the final slice
- Results are re-ordered to match input order before returning
- Uses `sync.WaitGroup` to coordinate shutdown
- The parent `context.Context` enables clean cancellation (e.g. Ctrl+C / SIGINT)

**Why channels over worker pool libraries**: Standard library only, simple enough for the bounded fan-out pattern.

### 3. HTTP Prober (`internal/prober`)

**Responsibility**: Execute the actual HTTP health check for a single URL.

```go
type ProbeConfig struct {
    Timeout time.Duration
    Retries int
}

type ProbeResult struct {
    StatusCode int
    Duration   time.Duration
    Err        error
}

func Probe(ctx context.Context, rawURL string, cfg ProbeConfig) ProbeResult
```

**Logic flow**:

```
HEAD request
    │
    ├── 2xx/3xx → return UP
    ├── 4xx/5xx → try GET
    │                │
    │                ├── 2xx/3xx → return UP
    │                └── else → RETRY or DOWN
    └── error (timeout/DNS/conn) → RETRY or DOWN
```

- Creates a new `http.Client` per probe with the configured timeout
- HEAD first; if response is 4xx/5xx, retries with GET before counting as failure
- Retries use exponential backoff: `1s * 2^attempt` (capped at retry count)
- Measures duration with `time.Now()` around the request
- Does **not** read response bodies (closes immediately)

### 4. Output Renderer (`internal/output`)

**Responsibility**: Format results into an aligned table.

```go
func PrintTable(w io.Writer, results []checker.Result)
```

- Uses `text/tabwriter` for column alignment
- Color output: green for UP, red for DOWN, yellow for INVALID (only when stdout is a terminal)
- Summary line: `N up, N down, N invalid out of N total`
- Writes to provided `io.Writer` (enables testing)

## Data Flow

```
File/Stdin
    │
    ▼
input.ReadURLs()      →  []URLEntry
    │
    ▼
checker.Run()         →  []Result    (concurrent, bounded)
    │
    ▼
output.PrintTable()   →  stdout
```

All data flows in one direction. No shared mutable state between goroutines — communication happens exclusively through channels.

## Error Handling Strategy

| Error Type | Handling |
|---|---|
| Input file not found | Print to stderr, exit 1 |
| Stdin is empty / no input | Print usage, exit 1 |
| Malformed URL | Include in results as INVALID, continue |
| DNS resolution failure | Mark DOWN, include error message |
| Connection refused/timeout | Mark DOWN, include error message |
| HTTP 4xx/5xx after fallback | Mark DOWN, show status code |
| Context cancelled (Ctrl+C) | Drain in-flight, print partial results, exit 0 |

## Signal Handling

- Trap `SIGINT` and `SIGTERM`
- Cancel the root context on signal
- Workers finish current request (respect timeout), then exit
- Partial results are printed before shutdown

## Dependencies

**Go standard library only**:
- `net/http` — HTTP client
- `net/url` — URL parsing
- `text/tabwriter` — Table formatting
- `flag` — CLI flag parsing
- `bufio`, `os`, `io` — Input reading
- `sync`, `context` — Concurrency
- `time` — Timeouts and measurement
