package main

import "fmt"

type Shipment struct {
	Destination string
	weightGrams int64
}

func NewShipment(destination string, weightGrams int64) (Shipment, error) {
	if destination == "" || weightGrams <= 0 {
		return Shipment{}, fmt.Errorf("destination and positive weight are required")
	}
	return Shipment{Destination: destination, weightGrams: weightGrams}, nil
}

func (shipment Shipment) WeightGrams() int64 { return shipment.weightGrams }

func main() {
	shipment, err := NewShipment("Cairo", 850)
	if err != nil {
		panic(err)
	}
	fmt.Println(shipment.Destination, shipment.WeightGrams())
}
