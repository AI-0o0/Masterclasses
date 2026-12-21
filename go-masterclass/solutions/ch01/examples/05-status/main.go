package main

import "fmt"

type PaymentStatus string

const (
	PaymentPending PaymentStatus = "pending"
	PaymentSettled PaymentStatus = "settled"
	PaymentFailed PaymentStatus = "failed"
)

func canRefund(status PaymentStatus) bool {
	return status == PaymentSettled
}

func main() {
	status := PaymentStatus("settled")
	fmt.Println("status:", status, "refundable:", canRefund(status))
}
