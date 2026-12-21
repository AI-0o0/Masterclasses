package main

import "fmt"

type WeightGrams int64

type Service string

const (
	Local   Service = "local"
	Express Service = "express"
)

func quoteCents(weight WeightGrams, service Service) (int64, error) {
	if weight <= 0 {
		return 0, fmt.Errorf("weight must be positive")
	}
	if service == Local {
		return 200 + int64(weight+99)/100*25, nil
	}
	if service == Express {
		return 500 + int64(weight+99)/100*40, nil
	}
	return 0, fmt.Errorf("unknown service %q", service)
}

func main() {
	price, err := quoteCents(WeightGrams(800), Local)
	if err != nil {
		panic(err)
	}
	fmt.Println(price)
}
