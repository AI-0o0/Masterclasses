package report

import "io"

type Summary struct {
	Rows       int
	TotalCents int64
	ByService  map[string]int64
}

func Generate(input io.Reader) (Summary, error)             { return Summary{}, nil /* TODO */ }
func Render(format string, summary Summary) ([]byte, error) { return nil, nil /* TODO */ }
