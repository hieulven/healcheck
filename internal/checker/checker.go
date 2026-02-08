package checker

import (
	"context"
	"sync"
	"time"

	"healcheck/internal/input"
	"healcheck/internal/prober"
)

type Config struct {
	Concurrency int
	Timeout     time.Duration
	Retries     int
}

type indexedResult struct {
	index  int
	result Result
}

func Run(ctx context.Context, urls []input.URLEntry, cfg Config) []Result {
	results := make([]Result, len(urls))

	jobs := make(chan int, len(urls))
	collected := make(chan indexedResult, len(urls))

	var wg sync.WaitGroup
	for w := 0; w < cfg.Concurrency; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				entry := urls[i]
				collected <- indexedResult{
					index:  i,
					result: checkOne(ctx, entry, cfg),
				}
			}
		}()
	}

	for i := range urls {
		jobs <- i
	}
	close(jobs)

	go func() {
		wg.Wait()
		close(collected)
	}()

	for ir := range collected {
		results[ir.index] = ir.result
	}

	return results
}

func checkOne(ctx context.Context, entry input.URLEntry, cfg Config) Result {
	if !entry.Valid {
		return Result{
			URL:    entry.Raw,
			Status: StatusInvalid,
		}
	}

	probeCfg := prober.Config{
		Timeout: cfg.Timeout,
		Retries: cfg.Retries,
	}

	pr := prober.Probe(ctx, entry.Parsed.String(), probeCfg)

	r := Result{
		URL:        entry.Raw,
		StatusCode: pr.StatusCode,
		Duration:   pr.Duration,
	}

	if pr.Err != nil {
		r.Status = StatusDown
		r.Error = pr.Err.Error()
	} else if pr.StatusCode >= 200 && pr.StatusCode < 400 {
		r.Status = StatusUp
	} else {
		r.Status = StatusDown
	}

	return r
}
