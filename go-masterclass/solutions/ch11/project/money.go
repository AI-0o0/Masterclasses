package currency

import (
	"errors"
	"fmt"
	"math"
	"math/big"
	"sort"
	"strconv"
	"strings"
)

type Currency string

const (
	USD Currency = "USD"
	EUR Currency = "EUR"
	JPY Currency = "JPY"
)

var (
	ErrUnknownCurrency  = errors.New("unknown currency")
	ErrInvalidAmount    = errors.New("invalid amount")
	ErrCurrencyMismatch = errors.New("currency mismatch")
	ErrOverflow         = errors.New("amount overflow")
	ErrInvalidRate      = errors.New("tax rate must not be negative")
)

type Money struct {
	currency Currency
	minor    int64
}

func (currency Currency) scale() (int, error) {
	switch currency {
	case USD, EUR:
		return 2, nil
	case JPY:
		return 0, nil
	default:
		return 0, fmt.Errorf("%w: %s", ErrUnknownCurrency, currency)
	}
}

func NewMoney(currency Currency, minor int64) (Money, error) {
	if _, err := currency.scale(); err != nil {
		return Money{}, err
	}
	return Money{currency: currency, minor: minor}, nil
}

func (money Money) Currency() Currency { return money.currency }
func (money Money) MinorUnits() int64  { return money.minor }

func Parse(currency Currency, input string) (Money, error) {
	scale, err := currency.scale()
	if err != nil {
		return Money{}, err
	}
	if input == "" || strings.TrimSpace(input) != input {
		return Money{}, ErrInvalidAmount
	}
	negative := strings.HasPrefix(input, "-")
	if negative {
		input = strings.TrimPrefix(input, "-")
	}
	whole, fraction, hasDecimal := strings.Cut(input, ".")
	if whole == "" || (hasDecimal && (scale == 0 || fraction == "")) {
		return Money{}, ErrInvalidAmount
	}
	if len(fraction) > scale {
		return Money{}, ErrInvalidAmount
	}
	for _, part := range []string{whole, fraction} {
		for _, digit := range part {
			if digit < '0' || digit > '9' {
				return Money{}, ErrInvalidAmount
			}
		}
	}
	for len(fraction) < scale {
		fraction += "0"
	}
	wholeValue, parseErr := strconv.ParseUint(whole, 10, 64)
	if parseErr != nil {
		return Money{}, ErrInvalidAmount
	}
	var fractionValue uint64
	if fraction != "" {
		fractionValue, parseErr = strconv.ParseUint(fraction, 10, 64)
		if parseErr != nil {
			return Money{}, ErrInvalidAmount
		}
	}
	factor := uint64(1)
	for index := 0; index < scale; index++ {
		factor *= 10
	}
	limit := uint64(math.MaxInt64)
	if negative {
		limit++
	}
	if wholeValue > (limit-fractionValue)/factor {
		return Money{}, ErrOverflow
	}
	magnitude := wholeValue*factor + fractionValue
	var minor int64
	if negative {
		if magnitude == uint64(math.MaxInt64)+1 {
			minor = math.MinInt64
		} else {
			minor = -int64(magnitude)
		}
	} else {
		minor = int64(magnitude)
	}
	return Money{currency: currency, minor: minor}, nil
}

func Add(left, right Money) (Money, error) {
	if left.currency != right.currency {
		return Money{}, fmt.Errorf("%w: %s and %s", ErrCurrencyMismatch, left.currency, right.currency)
	}
	if (right.minor > 0 && left.minor > math.MaxInt64-right.minor) || (right.minor < 0 && left.minor < math.MinInt64-right.minor) {
		return Money{}, ErrOverflow
	}
	return Money{currency: left.currency, minor: left.minor + right.minor}, nil
}

func Tax(amount Money, basisPoints int64) (Money, error) {
	if _, err := amount.currency.scale(); err != nil {
		return Money{}, err
	}
	if basisPoints < 0 {
		return Money{}, ErrInvalidRate
	}
	product := new(big.Int).Mul(big.NewInt(amount.minor), big.NewInt(basisPoints))
	negative := product.Sign() < 0
	product.Abs(product)
	denominator := big.NewInt(10000)
	quotient, remainder := new(big.Int), new(big.Int)
	quotient.QuoRem(product, denominator, remainder)
	twiceRemainder := new(big.Int).Lsh(remainder, 1)
	comparison := twiceRemainder.Cmp(denominator)
	if comparison > 0 || (comparison == 0 && quotient.Bit(0) == 1) {
		quotient.Add(quotient, big.NewInt(1))
	}
	if negative {
		quotient.Neg(quotient)
	}
	if !quotient.IsInt64() {
		return Money{}, ErrOverflow
	}
	return Money{currency: amount.currency, minor: quotient.Int64()}, nil
}

func (money Money) Format() string {
	scale, err := money.currency.scale()
	if err != nil {
		return ""
	}
	magnitude := new(big.Int).Abs(big.NewInt(money.minor))
	factor := new(big.Int).Exp(big.NewInt(10), big.NewInt(int64(scale)), nil)
	whole, fraction := new(big.Int), new(big.Int)
	whole.QuoRem(magnitude, factor, fraction)
	sign := ""
	if money.minor < 0 {
		sign = "-"
	}
	if scale == 0 {
		return fmt.Sprintf("%s %s%s", money.currency, sign, whole.String())
	}
	return fmt.Sprintf("%s %s%s.%0*d", money.currency, sign, whole.String(), scale, fraction.Int64())
}

func Report(values []Money) string {
	ordered := append([]Money(nil), values...)
	sort.SliceStable(ordered, func(i, j int) bool {
		if ordered[i].currency == ordered[j].currency {
			return ordered[i].minor < ordered[j].minor
		}
		return ordered[i].currency < ordered[j].currency
	})
	var report strings.Builder
	for _, value := range ordered {
		report.WriteString(value.Format())
		report.WriteByte('\n')
	}
	return report.String()
}
