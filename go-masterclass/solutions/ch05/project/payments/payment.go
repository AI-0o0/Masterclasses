package payments

import (
	"fmt"
	"math"
)

type PaymentMethod interface {
	MethodName() string
	Pay(amountCents int64) (Receipt, error)
}
type Receipt struct {
	Method      string
	AmountCents int64
	FeeCents    int64
	TotalCents  int64
}

func (receipt Receipt) String() string {
	return fmt.Sprintf("%s: amount=%d cents fee=%d cents total=%d cents", receipt.Method, receipt.AmountCents, receipt.FeeCents, receipt.TotalCents)
}
func makeReceipt(method string, amountCents, rateBPS int64) (Receipt, error) {
	if amountCents <= 0 {
		return Receipt{}, fmt.Errorf("amount must be positive")
	}
	if rateBPS < 0 || rateBPS > 10_000 {
		return Receipt{}, fmt.Errorf("fee rate out of range")
	}
	fee := int64(0)
	if rateBPS != 0 {
		if amountCents > math.MaxInt64/rateBPS {
			return Receipt{}, fmt.Errorf("fee calculation overflows int64")
		}
		fee = amountCents * rateBPS / 10_000
	}
	if amountCents > math.MaxInt64-fee {
		return Receipt{}, fmt.Errorf("total overflows int64")
	}
	return Receipt{Method: method, AmountCents: amountCents, FeeCents: fee, TotalCents: amountCents + fee}, nil
}
