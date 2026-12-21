package main

import (
	"example.com/course/temperature-task/temperature"
	"fmt"
	"math"
	"os"
	"strconv"
)

func main() {
	if len(os.Args) != 2 {
		fmt.Fprintln(os.Stderr, "usage: temperature CELSIUS")
		os.Exit(2)
	}
	value, err := strconv.ParseFloat(os.Args[1], 64)
	if err != nil || math.IsNaN(value) || math.IsInf(value, 0) {
		fmt.Fprintln(os.Stderr, "invalid finite temperature")
		os.Exit(2)
	}
	fmt.Printf("%g C = %g F\n", value, temperature.Fahrenheit(value))
}
