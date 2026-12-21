package main

import "fmt"

type Account struct {
	Owner string
	Cents int64
}

func changeOwner(account *Account, owner string) {
	account.Owner = owner
}

func main() {
	original := Account{Owner: "Mina", Cents: 5000}
	copyOfValue := original
	sharedAddress := &original
	changeOwner(sharedAddress, "Nadia")
	fmt.Println("original:", original.Owner)
	fmt.Println("value copy:", copyOfValue.Owner)
	fmt.Println("pointer sees:", sharedAddress.Owner)
	var absent *Account
	fmt.Println("optional account is nil:", absent == nil)
}
