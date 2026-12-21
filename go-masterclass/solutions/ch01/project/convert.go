package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

const maxDistanceKM = 1_000_000

func Convert(mode, text string) (string, error) {
	value, err := strconv.ParseFloat(text, 64)
	if err != nil || math.IsNaN(value) || math.IsInf(value, 0) {
		return "", fmt.Errorf("value must be a finite number")
	}
	switch mode {
	case "c-to-f":
		if value < -273.15 {
			return "", fmt.Errorf("temperature is below absolute zero")
		}
		return fmt.Sprintf("%s C = %s F", formatNumber(value), formatNumber(value*9/5+32)), nil
	case "km-to-m":
		if value < 0 {
			return "", fmt.Errorf("distance cannot be negative")
		}
		if value > maxDistanceKM {
			return "", fmt.Errorf("distance exceeds 1000000 km")
		}
		return fmt.Sprintf("%s km = %s m", formatNumber(value), formatNumber(value*1000)), nil
	default:
		return "", fmt.Errorf("unknown mode %q", mode)
	}
}

func formatNumber(value float64) string {
	text := strconv.FormatFloat(value, 'f', 2, 64)
	text = strings.TrimRight(text, "0")
	return strings.TrimSuffix(text, ".")
}
