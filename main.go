package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"
	"time"

	"healcheck/internal/checker"
	"healcheck/internal/input"
	"healcheck/internal/output"
)

var version = "dev"

func main() {
	concurrency := flag.Int("concurrency", 10, "Max parallel checks")
	timeout := flag.Int("timeout", 10, "Per-request timeout in seconds")
	retries := flag.Int("retries", 0, "Number of retries on failure")
	showVersion := flag.Bool("version", false, "Show version")

	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: healcheck [flags] [file]\n\nFlags:\n")
		flag.PrintDefaults()
		fmt.Fprintf(os.Stderr, "\nArguments:\n  file\tPath to URL list file (reads stdin if omitted)\n")
	}

	flag.Parse()

	if *showVersion {
		fmt.Println("healcheck", version)
		return
	}

	// Determine input source
	var r io.Reader
	if flag.NArg() > 0 {
		f, err := os.Open(flag.Arg(0))
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
		defer f.Close()
		r = f
	} else {
		// Check if stdin has data (is not a terminal)
		stat, _ := os.Stdin.Stat()
		if (stat.Mode() & os.ModeCharDevice) != 0 {
			flag.Usage()
			os.Exit(1)
		}
		r = os.Stdin
	}

	// Parse URLs
	urls := input.ReadURLs(r)
	if len(urls) == 0 {
		fmt.Fprintln(os.Stderr, "Error: no URLs found in input")
		os.Exit(1)
	}

	// Set up signal handling
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	go func() {
		<-sigCh
		fmt.Fprintln(os.Stderr, "\nInterrupted, finishing in-flight checks...")
		cancel()
	}()

	// Run checks
	cfg := checker.Config{
		Concurrency: *concurrency,
		Timeout:     time.Duration(*timeout) * time.Second,
		Retries:     *retries,
	}

	results := checker.Run(ctx, urls, cfg)

	// Print results
	output.PrintTable(os.Stdout, results)
}
