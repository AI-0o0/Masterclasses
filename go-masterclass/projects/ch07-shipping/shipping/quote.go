package shipping

import "errors"

type Service string

const (
	Local   Service = "local"
	Express Service = "express"
)

var ErrInvalidWeight = errors.New("weight must be positive")

// QuoteCents returns a deterministic quote. Replace this compiling stub with the rate rules.
func QuoteCents(weightGrams int64, service Service) (int64, error) {
	return 0, errors.New("TODO: implement quote calculation")
}
