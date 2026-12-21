package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"

	"example.com/masterclass/logpipe/pipeline"
)

func main() {
	inputPath := flag.String("input", "-", "JSONL path or - for stdin")
	workers := flag.Int("workers", 4, "number of parser workers")
	maxLine := flag.Int("max-line-bytes", 1<<20, "maximum input line bytes")
	flag.Parse()
	var input io.Reader = os.Stdin
	if *inputPath != "-" {
		file, err := os.Open(*inputPath)
		if err != nil {
			fmt.Fprintln(os.Stderr, "open input:", err)
			os.Exit(1)
		}
		defer file.Close()
		input = file
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	summary, err := pipeline.Process(ctx, input, *workers, *maxLine)
	if err != nil {
		fmt.Fprintln(os.Stderr, "process logs:", err)
		os.Exit(1)
	}
	if err := json.NewEncoder(os.Stdout).Encode(summary); err != nil {
		fmt.Fprintln(os.Stderr, "write summary:", err)
		os.Exit(1)
	}
}
