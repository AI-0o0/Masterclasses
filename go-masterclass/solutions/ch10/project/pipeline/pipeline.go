package pipeline

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"sync"
	"time"

	"golang.org/x/sync/errgroup"
)

var ErrInvalidWorkers = errors.New("worker count must be positive")
var ErrInvalidLineLimit = errors.New("line limit must be positive")

type Event struct {
	Timestamp time.Time `json:"timestamp"`
	Service   string    `json:"service"`
	Level     string    `json:"level"`
	LatencyMS int64     `json:"latency_ms,omitempty"`
}

type Summary struct {
	Total     int            `json:"total"`
	Invalid   int            `json:"invalid"`
	ByService map[string]int `json:"by_service"`
	ByLevel   map[string]int `json:"by_level"`
}

type rawLine struct {
	number int
	value  []byte
}
type parsedLine struct {
	event Event
	valid bool
}

func Process(ctx context.Context, input io.Reader, workers, maxLineBytes int) (Summary, error) {
	if workers < 1 {
		return Summary{}, ErrInvalidWorkers
	}
	if maxLineBytes < 1 {
		return Summary{}, ErrInvalidLineLimit
	}
	jobs := make(chan rawLine, workers)
	parsed := make(chan parsedLine, workers)
	group, workCtx := errgroup.WithContext(ctx)
	group.Go(func() error {
		defer close(jobs)
		scanner := bufio.NewScanner(input)
		initial := 64 << 10
		if maxLineBytes < initial {
			initial = maxLineBytes
		}
		scanner.Buffer(make([]byte, 0, initial), maxLineBytes)
		lineNumber := 0
		for scanner.Scan() {
			lineNumber++
			copyOfLine := append([]byte(nil), scanner.Bytes()...)
			select {
			case jobs <- rawLine{number: lineNumber, value: copyOfLine}:
			case <-workCtx.Done():
				return workCtx.Err()
			}
		}
		if err := scanner.Err(); err != nil {
			return fmt.Errorf("scan log input: %w", err)
		}
		return nil
	})

	var workersDone sync.WaitGroup
	workersDone.Add(workers)
	for worker := 0; worker < workers; worker++ {
		group.Go(func() error {
			defer workersDone.Done()
			for item := range jobs {
				if err := workCtx.Err(); err != nil {
					return err
				}
				var event Event
				valid := json.Unmarshal(item.value, &event) == nil && !event.Timestamp.IsZero() && event.Service != "" && event.Level != ""
				select {
				case parsed <- parsedLine{event: event, valid: valid}:
				case <-workCtx.Done():
					return workCtx.Err()
				}
			}
			return nil
		})
	}
	group.Go(func() error {
		workersDone.Wait()
		close(parsed)
		return nil
	})

	summary := Summary{ByService: make(map[string]int), ByLevel: make(map[string]int)}
	for item := range parsed {
		summary.Total++
		if !item.valid {
			summary.Invalid++
			continue
		}
		summary.ByService[item.event.Service]++
		summary.ByLevel[item.event.Level]++
	}
	if err := group.Wait(); err != nil {
		return summary, err
	}
	return summary, nil
}
