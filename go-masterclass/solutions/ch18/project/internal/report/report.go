package report

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"math"
	"slices"
	"strconv"
	"strings"
)

type Transaction struct {
	Account, Currency string
	Minor             int64
}
type Summary struct {
	Account  string `json:"account"`
	Currency string `json:"currency"`
	Total    int64  `json:"total_minor"`
}
type key struct{ account, currency string }

func Parse(input io.Reader) ([]Transaction, error) {
	reader := csv.NewReader(input)
	reader.FieldsPerRecord = 3
	header, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("read header: %w", err)
	}
	if strings.Join(header, ",") != "account,currency,minor" {
		return nil, errors.New("invalid header")
	}
	var transactions []Transaction
	for row := 2; ; row++ {
		fields, err := reader.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("row %d: %w", row, err)
		}
		minor, err := strconv.ParseInt(fields[2], 10, 64)
		if err != nil || fields[0] == "" || len(fields[1]) != 3 {
			return nil, fmt.Errorf("row %d: invalid transaction", row)
		}
		transactions = append(transactions, Transaction{Account: fields[0], Currency: fields[1], Minor: minor})
	}
	return transactions, nil
}

func checkedAdd(a, b int64) (int64, error) {
	if b > 0 && a > math.MaxInt64-b || b < 0 && a < math.MinInt64-b {
		return 0, errors.New("minor-unit overflow")
	}
	return a + b, nil
}

// Slow is an intentionally simple linear-search oracle for small data sets.
func Slow(transactions []Transaction) ([]Summary, error) {
	result := []Summary{}
	for _, transaction := range transactions {
		index := -1
		for i := range result {
			if result[i].Account == transaction.Account && result[i].Currency == transaction.Currency {
				index = i
				break
			}
		}
		if index < 0 {
			result = append(result, Summary{Account: transaction.Account, Currency: transaction.Currency})
			index = len(result) - 1
		}
		total, err := checkedAdd(result[index].Total, transaction.Minor)
		if err != nil {
			return nil, err
		}
		result[index].Total = total
	}
	sortSummaries(result)
	return result, nil
}

func Aggregate(transactions []Transaction) ([]Summary, error) {
	totals := make(map[key]int64)
	for _, transaction := range transactions {
		k := key{transaction.Account, transaction.Currency}
		total, err := checkedAdd(totals[k], transaction.Minor)
		if err != nil {
			return nil, err
		}
		totals[k] = total
	}
	result := make([]Summary, 0, len(totals))
	for k, total := range totals {
		result = append(result, Summary{Account: k.account, Currency: k.currency, Total: total})
	}
	sortSummaries(result)
	return result, nil
}

func sortSummaries(result []Summary) {
	slices.SortFunc(result, func(a, b Summary) int {
		if a.Account != b.Account {
			return strings.Compare(a.Account, b.Account)
		}
		return strings.Compare(a.Currency, b.Currency)
	})
}
