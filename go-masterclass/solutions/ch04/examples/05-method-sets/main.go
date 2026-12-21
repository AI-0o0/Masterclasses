package main

import "fmt"

type Dimensions struct {
	Width  int
	Height int
}

func (d Dimensions) Area() int {
	return d.Width * d.Height
}

func (d *Dimensions) Resize(width, height int) {
	d.Width = width
	d.Height = height
}

func main() {
	dimensions := Dimensions{Width: 4, Height: 3}
	dimensions.Resize(5, 2)
	fmt.Println("area:", dimensions.Area())
	fmt.Println("dimensions:", dimensions)
}
