package main

import (
	"fmt"
)

func grade(score int) (string, error) {
	if score < 0 || score > 100 {
		return "", fmt.Errorf("score %d is outside 0..100", score)
	}
	switch {
	case score >= 90:
		return "A", nil
	case score >= 80:
		return "B", nil
	case score >= 70:
		return "C", nil
	case score >= 60:
		return "D", nil
	default:
		return "F", nil
	}
}

func main() {
	result, err := grade(100)
	if err != nil {
		fmt.Println("grade unavailable")
		return
	}
	fmt.Println(result)
}
