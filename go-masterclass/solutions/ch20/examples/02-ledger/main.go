package main

import "fmt"

type Posting struct { AccountID, Side string; Minor int64 }
func balanced(entries []Posting) bool {
	var debits, credits int64
	for _, entry := range entries { if entry.Side == "debit" { debits += entry.Minor }; if entry.Side == "credit" { credits += entry.Minor } }
	return debits == credits && debits > 0
}
func main() {
	entries := []Posting{{"wallet-ada","debit",875},{"wallet-lee","credit",875}}
	fmt.Printf("transfer_balanced=%t\n", balanced(entries))
}
