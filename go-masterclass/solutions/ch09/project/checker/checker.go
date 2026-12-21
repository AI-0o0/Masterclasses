package checker

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sync"
)

var (
	ErrInvalidWorkerCount = errors.New("worker count must be positive")
	ErrNilClient          = errors.New("HTTP client is required")
)

type Result struct {
	URL        string
	StatusCode int
	Err        error
}

type job struct {
	index int
	url   string
}

type indexedResult struct {
	index  int
	result Result
}

func Check(ctx context.Context, urls []string, workers int, client *http.Client) ([]Result, error) {
	if workers < 1 {
		return nil, ErrInvalidWorkerCount
	}
	if client == nil {
		return nil, ErrNilClient
	}
	if len(urls) == 0 {
		return []Result{}, nil
	}
	jobs := make(chan job, len(urls))
	results := make(chan indexedResult, len(urls))
	for index, target := range urls {
		jobs <- job{index: index, url: target}
	}
	close(jobs)

	var group sync.WaitGroup
	for worker := 0; worker < workers; worker++ {
		group.Add(1)
		go func() {
			defer group.Done()
			for work := range jobs {
				result := checkOne(ctx, client, work.url)
				results <- indexedResult{index: work.index, result: result}
			}
		}()
	}
	go func() {
		group.Wait()
		close(results)
	}()

	ordered := make([]Result, len(urls))
	for item := range results {
		ordered[item.index] = item.result
	}
	if err := ctx.Err(); err != nil {
		return ordered, err
	}
	return ordered, nil
}

func checkOne(ctx context.Context, client *http.Client, target string) Result {
	result := Result{URL: target}
	if err := ctx.Err(); err != nil {
		result.Err = err
		return result
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
	if err != nil {
		result.Err = fmt.Errorf("create request: %w", err)
		return result
	}
	response, err := client.Do(request)
	if err != nil {
		result.Err = fmt.Errorf("request URL: %w", err)
		return result
	}
	result.StatusCode = response.StatusCode
	_, copyErr := io.Copy(io.Discard, io.LimitReader(response.Body, 64<<10))
	closeErr := response.Body.Close()
	if copyErr != nil {
		result.Err = fmt.Errorf("read response: %w", copyErr)
	} else if closeErr != nil {
		result.Err = fmt.Errorf("close response: %w", closeErr)
	} else if response.StatusCode < 200 || response.StatusCode >= 300 {
		result.Err = fmt.Errorf("unexpected HTTP status %d", response.StatusCode)
	}
	return result
}
