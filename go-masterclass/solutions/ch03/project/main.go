package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"example.com/go-masterclass/ch03-wordfreq/wordfreq"
)

func run(args []string, stdin io.Reader, stdout, stderr io.Writer) error {
	flags := flag.NewFlagSet("wordfreq", flag.ContinueOnError)
	flags.SetOutput(stderr)
	top := flags.Int("top", 0, "show only the N most frequent words (zero means all)")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if *top < 0 {
		return fmt.Errorf("top must not be negative")
	}
	counts := make(map[string]int)
	paths := flags.Args()
	if len(paths) == 0 {
		if err := wordfreq.AddReader(stdin, counts); err != nil {
			return err
		}
	} else {
		for _, path := range paths {
			if err := addFile(path, counts); err != nil {
				return err
			}
		}
	}
	rows, err := wordfreq.SortedResults(counts, *top)
	if err != nil {
		return err
	}
	_, err = io.WriteString(stdout, wordfreq.Format(rows))
	return err
}

func addFile(path string, counts map[string]int) error {
	file, err := os.Open(path)
	if err != nil {
		return fmt.Errorf("open %s: %w", path, err)
	}
	readErr := wordfreq.AddReader(file, counts)
	closeErr := file.Close()
	if readErr != nil {
		return fmt.Errorf("read %s: %w", path, readErr)
	}
	if closeErr != nil {
		return fmt.Errorf("close %s: %w", path, closeErr)
	}
	return nil
}

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
}
