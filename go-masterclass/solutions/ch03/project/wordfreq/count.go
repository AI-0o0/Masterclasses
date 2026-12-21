package wordfreq

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

const MaxTokenBytes = 4096

type Result struct {
	Word  string
	Count int
}

func AddReader(input io.Reader, counts map[string]int) error {
	if counts == nil {
		return errors.New("counts map must be initialized")
	}
	reader := bufio.NewReader(input)
	token := make([]rune, 0, 32)
	tokenBytes := 0
	flush := func() {
		if len(token) != 0 {
			counts[strings.ToLower(string(token))]++
			token = token[:0]
			tokenBytes = 0
		}
	}
	for {
		character, _, err := reader.ReadRune()
		if err == io.EOF {
			flush()
			return nil
		}
		if err != nil {
			return fmt.Errorf("read text: %w", err)
		}
		if unicode.IsLetter(character) || unicode.IsDigit(character) {
			tokenBytes += utf8.RuneLen(character)
			if tokenBytes > MaxTokenBytes {
				return fmt.Errorf("token exceeds %d bytes", MaxTokenBytes)
			}
			token = append(token, character)
		} else {
			flush()
		}
	}
}

func SortedResults(counts map[string]int, top int) ([]Result, error) {
	if top < 0 {
		return nil, errors.New("top limit cannot be negative")
	}
	rows := make([]Result, 0, len(counts))
	for word, count := range counts {
		rows = append(rows, Result{Word: word, Count: count})
	}
	slices.SortFunc(rows, func(a, b Result) int {
		if a.Count > b.Count {
			return -1
		}
		if a.Count < b.Count {
			return 1
		}
		return strings.Compare(a.Word, b.Word)
	})
	if top > 0 && len(rows) > top {
		rows = rows[:top]
	}
	return rows, nil
}

func Format(rows []Result) string {
	var output strings.Builder
	output.WriteString("WORD COUNT\n")
	for _, row := range rows {
		fmt.Fprintf(&output, "%s %d\n", row.Word, row.Count)
	}
	return output.String()
}
