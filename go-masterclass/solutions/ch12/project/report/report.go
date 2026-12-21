package report

import (
	_ "embed"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"text/template"
	"time"
)

var (
	ErrInvalidHeader     = errors.New("invalid CSV header")
	ErrInvalidRow        = errors.New("invalid CSV row")
	ErrUnsupportedFormat = errors.New("unsupported report format")
	ErrOverflow          = errors.New("report total overflows int64")
	servicePattern       = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_-]{0,40}$`)
)

//go:embed report.tmpl
var templateText string

type Row struct {
	Date        time.Time
	Service     string
	AmountCents int64
}
type Summary struct {
	Rows       int
	TotalCents int64
	ByService  map[string]int64
}
type serviceTotal struct {
	Name        string
	AmountCents int64
}
type textSummary struct {
	Rows       int
	TotalCents int64
	Services   []serviceTotal
}

func (summary Summary) MarshalJSON() ([]byte, error) {
	return json.Marshal(map[string]any{"rows": summary.Rows, "total_cents": summary.TotalCents, "by_service": summary.ByService})
}

func Generate(input io.Reader) (Summary, error) {
	summary := Summary{ByService: make(map[string]int64)}
	reader := csv.NewReader(input)
	reader.FieldsPerRecord = 3
	header, err := reader.Read()
	if errors.Is(err, io.EOF) {
		return summary, nil
	}
	if err != nil {
		return Summary{}, fmt.Errorf("read CSV header: %w", err)
	}
	if len(header) != 3 || header[0] != "date" || header[1] != "service" || header[2] != "amount_cents" {
		return Summary{}, ErrInvalidHeader
	}
	line := 1
	for {
		record, readErr := reader.Read()
		if errors.Is(readErr, io.EOF) {
			break
		}
		line++
		if readErr != nil {
			return Summary{}, fmt.Errorf("line %d: %w", line, readErr)
		}
		if _, err := time.Parse(time.RFC3339, record[0]); err != nil {
			return Summary{}, fmt.Errorf("line %d: %w: invalid date", line, ErrInvalidRow)
		}
		service := record[1]
		if !servicePattern.MatchString(service) {
			return Summary{}, fmt.Errorf("line %d: %w: invalid service", line, ErrInvalidRow)
		}
		amount, err := strconv.ParseInt(record[2], 10, 64)
		if err != nil {
			return Summary{}, fmt.Errorf("line %d: %w: invalid amount", line, ErrInvalidRow)
		}
		total, ok := add(summary.TotalCents, amount)
		if !ok {
			return Summary{}, fmt.Errorf("line %d: %w", line, ErrOverflow)
		}
		serviceTotal, ok := add(summary.ByService[service], amount)
		if !ok {
			return Summary{}, fmt.Errorf("line %d: %w for service %s", line, ErrOverflow, service)
		}
		summary.TotalCents = total
		summary.ByService[service] = serviceTotal
		summary.Rows++
	}
	return summary, nil
}

func add(left, right int64) (int64, bool) {
	if (right > 0 && left > math.MaxInt64-right) || (right < 0 && left < math.MinInt64-right) {
		return 0, false
	}
	return left + right, true
}

func Render(format string, summary Summary) ([]byte, error) {
	switch format {
	case "json":
		encoded, err := json.MarshalIndent(summary, "", "  ")
		if err != nil {
			return nil, err
		}
		return append(encoded, '\n'), nil
	case "text":
		services := make([]serviceTotal, 0, len(summary.ByService))
		for name, amount := range summary.ByService {
			services = append(services, serviceTotal{Name: name, AmountCents: amount})
		}
		sort.Slice(services, func(i, j int) bool { return services[i].Name < services[j].Name })
		reportTemplate, err := template.New("report").Parse(templateText)
		if err != nil {
			return nil, fmt.Errorf("parse embedded report template: %w", err)
		}
		var output strings.Builder
		if err := reportTemplate.Execute(&output, textSummary{Rows: summary.Rows, TotalCents: summary.TotalCents, Services: services}); err != nil {
			return nil, fmt.Errorf("execute report template: %w", err)
		}
		return []byte(output.String()), nil
	default:
		return nil, fmt.Errorf("%w: %s", ErrUnsupportedFormat, format)
	}
}
