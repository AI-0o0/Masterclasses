package main

import (
	"context"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"time"

	"example.com/masterclass/urlcheck/checker"
)

func run(args []string, stdout, stderr *os.File) int {
	flags := flag.NewFlagSet("urlcheck", flag.ContinueOnError)
	flags.SetOutput(stderr)
	workers := flags.Int("workers", 4, "maximum concurrent requests")
	timeout := flags.Duration("timeout", 5*time.Second, "per-request timeout")
	if err := flags.Parse(args); err != nil {
		return 2
	}
	if flags.NArg() == 0 {
		fmt.Fprintln(stderr, "provide at least one URL")
		return 2
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	client := &http.Client{Timeout: *timeout}
	results, err := checker.Check(ctx, flags.Args(), *workers, client)
	failed := err != nil
	if err != nil {
		fmt.Fprintln(stderr, "check:", err)
	}
	for _, result := range results {
		if result.Err != nil {
			fmt.Fprintf(stderr, "%s error=%v\n", result.URL, result.Err)
			failed = true
			continue
		}
		fmt.Fprintf(stdout, "%s status=%d\n", result.URL, result.StatusCode)
	}
	if failed {
		return 1
	}
	return 0
}

func main() { os.Exit(run(os.Args[1:], os.Stdout, os.Stderr)) }
