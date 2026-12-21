package currency

import "errors"

type Currency string

const (
	USD Currency = "USD"
	EUR Currency = "EUR"
	JPY Currency = "JPY"
)

type Money struct {
	currency Currency
	minor    int64
}

var ErrNotImplemented = errors.New("TODO: implement currency operation")

func NewMoney(currency Currency, minor int64) (Money, error) { return Money{}, ErrNotImplemented }
func Parse(currency Currency, input string) (Money, error)   { return Money{}, ErrNotImplemented }
func (money Money) Currency() Currency                       { return money.currency }
func (money Money) MinorUnits() int64                        { return money.minor }
func (money Money) Format() string                           { return "TODO" }
func Add(left, right Money) (Money, error)                   { return Money{}, ErrNotImplemented }
func Tax(amount Money, basisPoints int64) (Money, error)     { return Money{}, ErrNotImplemented }
func Report(values []Money) string                           { return "TODO" }
