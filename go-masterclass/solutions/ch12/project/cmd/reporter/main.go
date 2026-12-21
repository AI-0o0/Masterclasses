package main

import (
	"flag"
	"io"
	"log/slog"
	"os"

	"example.com/masterclass/reporter/report"
)

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) int {
	flags := flag.NewFlagSet("reporter", flag.ContinueOnError)
	flags.SetOutput(stderr)
	inputPath := flags.String("input", "-", "CSV path or - for stdin")
	format := flags.String("format", "json", "json or text")
	if err := flags.Parse(args); err != nil {
		return 2
	}
	input := stdin
	if *inputPath != "-" {
		file, err := os.Open(*inputPath)
		if err != nil {
			slog.New(slog.NewTextHandler(stderr, nil)).Error("open report input", "error", err)
			return 1
		}
		defer file.Close()
		input = file
	}
	summary, err := report.Generate(input)
	if err != nil {
		slog.New(slog.NewTextHandler(stderr, nil)).Error("generate report", "error", err)
		return 1
	}
	output, err := report.Render(*format, summary)
	if err != nil {
		slog.New(slog.NewTextHandler(stderr, nil)).Error("render report", "error", err)
		return 1
	}
	if _, err := stdout.Write(output); err != nil {
		slog.New(slog.NewTextHandler(stderr, nil)).Error("write report", "error", err)
		return 1
	}
	return 0
}

func main() { os.Exit(run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr)) }
