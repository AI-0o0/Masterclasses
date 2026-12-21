// Package shipping calculates parcel prices in integer cents.
package shipping

import (
	"errors"
	"fmt"
	"math"
)

type Service string

const (
	Local   Service = "local"
	Express Service = "express"
)

var ErrInvalidWeight = errors.New("weight must be positive")

func QuoteCents(weightGrams int64, service Service) (int64, error) {
	if weightGrams <= 0 {
		return 0, ErrInvalidWeight
	}
	units := (weightGrams-1)/100 + 1
	var base, perUnit int64
	switch service {
	case Local:
		base, perUnit = 200, 25
	case Express:
		base, perUnit = 500, 40
	default:
		return 0, fmt.Errorf("unknown shipping service %q", service)
	}
	if units > (math.MaxInt64-base)/perUnit {
		return 0, fmt.Errorf("shipping quote overflows int64")
	}
	return base + units*perUnit, nil
}
