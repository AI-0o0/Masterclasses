package report

import (
	"fmt"
	"testing"
)

var sink []Summary

func benchmarkData() []Transaction {
	transactions := make([]Transaction, 10000)
	for i := range transactions {
		transactions[i] = Transaction{Account: fmt.Sprintf("account-%04d", i%1000), Currency: "USD", Minor: int64(i % 100)}
	}
	return transactions
}
func BenchmarkAggregate(b *testing.B) {
	transactions := benchmarkData()
	for _, implementation := range []struct {
		name      string
		aggregate func([]Transaction) ([]Summary, error)
	}{{"slow", Slow}, {"map", Aggregate}} {
		b.Run(implementation.name, func(b *testing.B) {
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				var err error
				sink, err = implementation.aggregate(transactions)
				if err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
