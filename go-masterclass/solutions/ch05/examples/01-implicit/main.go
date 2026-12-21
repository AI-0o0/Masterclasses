package main

import "fmt"

type Payer interface {
	Pay(amountCents int64) (Receipt, error)
}

type Receipt struct {
	Method      string
	AmountCents int64
}

type StoreCredit struct{}

func (StoreCredit) Pay(amountCents int64) (Receipt, error) {
	if amountCents <= 0 {
		return Receipt{}, fmt.Errorf("amount must be positive")
	}
	return Receipt{Method: "store credit", AmountCents: amountCents}, nil
}

func charge(payer Payer, amountCents int64) (Receipt, error) {
	return payer.Pay(amountCents)
}

func main() {
	receipt, err := charge(StoreCredit{}, 2500)
	if err != nil {
		fmt.Println("payment failed:", err)
		return
	}
	fmt.Println(receipt.Method, receipt.AmountCents)
}
