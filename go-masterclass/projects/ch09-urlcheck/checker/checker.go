package checker

import (
	"context"
	"errors"
	"net/http"
)

var ErrInvalidWorkerCount = errors.New("worker count must be positive")

type Result struct {
	URL        string
	StatusCode int
	Err        error
}

func Check(ctx context.Context, urls []string, workers int, client *http.Client) ([]Result, error) {
	// TODO: validate, schedule indexed jobs to a bounded pool, and collect in input order.
	return nil, errors.New("TODO: implement checker")
}
