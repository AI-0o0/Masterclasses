package main

import (
	"fmt"
	"strings"
	"time"
)

type Report struct {
	Label   string
	OS      string
	Version string
	At      time.Time
}

func NewReport(label, goos, version string, at time.Time) (Report, error) {
	label = strings.TrimSpace(label)
	if label == "" || strings.ContainsAny(label, "\r\n") {
		return Report{}, fmt.Errorf("label must be nonempty and contain no line breaks")
	}
	return Report{Label: label, OS: goos, Version: version, At: at}, nil
}
func (r Report) String() string {
	return fmt.Sprintf("label: %s\ntime: %s\nos: %s\ngo: %s\n", r.Label, r.At.UTC().Format(time.RFC3339), r.OS, r.Version)
}
