package payments

type Card struct{}

func (Card) MethodName() string                     { return "card" }
func (Card) Pay(amountCents int64) (Receipt, error) { return makeReceipt("card", amountCents, 250) }

type BankTransfer struct{}

func (BankTransfer) MethodName() string { return "bank transfer" }
func (BankTransfer) Pay(amountCents int64) (Receipt, error) {
	return makeReceipt("bank transfer", amountCents, 0)
}

type StoreCredit struct{}

func (StoreCredit) MethodName() string { return "store credit" }
func (StoreCredit) Pay(amountCents int64) (Receipt, error) {
	return makeReceipt("store credit", amountCents, 0)
}
