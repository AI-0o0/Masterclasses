package payments

import "fmt"

type Simulator struct{}

func (Simulator) Process(method PaymentMethod, amountCents int64) (Receipt, error) {
	if method == nil {
		return Receipt{}, fmt.Errorf("payment method is required")
	}
	if amountCents <= 0 {
		return Receipt{}, fmt.Errorf("amount must be positive")
	}
	receipt, err := method.Pay(amountCents)
	if err != nil {
		return Receipt{}, err
	}
	if receipt.Method != method.MethodName() || receipt.AmountCents != amountCents || receipt.FeeCents < 0 || receipt.TotalCents < amountCents || receipt.TotalCents-amountCents != receipt.FeeCents {
		return Receipt{}, fmt.Errorf("payment method returned an invalid receipt")
	}
	return receipt, nil
}
