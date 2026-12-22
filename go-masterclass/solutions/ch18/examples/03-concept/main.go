package main

import "fmt"

type Amount struct{ Cents int64 }

func newAmount(cents int64) *Amount { amount := Amount{Cents: cents}; return &amount }
func main()                         { fmt.Printf("amount_cents=%d\n", newAmount(875).Cents) }
