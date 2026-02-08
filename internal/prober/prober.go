package prober

import (
	"context"
	"net/http"
	"time"
)

type Config struct {
	Timeout time.Duration
	Retries int
}

type Result struct {
	StatusCode int
	Duration   time.Duration
	Err        error
}

func isUp(code int) bool {
	return code >= 200 && code < 400
}

func Probe(ctx context.Context, rawURL string, cfg Config) Result {
	client := &http.Client{
		Timeout: cfg.Timeout,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 10 {
				return http.ErrUseLastResponse
			}
			return nil
		},
	}

	var lastResult Result

	for attempt := 0; attempt <= cfg.Retries; attempt++ {
		if attempt > 0 {
			backoff := time.Duration(1<<uint(attempt-1)) * time.Second
			select {
			case <-ctx.Done():
				return Result{Err: ctx.Err()}
			case <-time.After(backoff):
			}
		}

		result := doProbe(ctx, client, rawURL)
		lastResult = result

		if result.Err == nil && isUp(result.StatusCode) {
			return result
		}
	}

	return lastResult
}

func doProbe(ctx context.Context, client *http.Client, rawURL string) Result {
	// Try HEAD first
	start := time.Now()
	req, err := http.NewRequestWithContext(ctx, http.MethodHead, rawURL, nil)
	if err != nil {
		return Result{Err: err, Duration: time.Since(start)}
	}

	resp, err := client.Do(req)
	if err != nil {
		return Result{Err: err, Duration: time.Since(start)}
	}
	resp.Body.Close()

	if isUp(resp.StatusCode) {
		return Result{StatusCode: resp.StatusCode, Duration: time.Since(start)}
	}

	// HEAD returned 4xx/5xx — fall back to GET
	start = time.Now()
	req, err = http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return Result{Err: err, Duration: time.Since(start)}
	}

	resp, err = client.Do(req)
	if err != nil {
		return Result{Err: err, Duration: time.Since(start)}
	}
	resp.Body.Close()

	return Result{StatusCode: resp.StatusCode, Duration: time.Since(start)}
}
