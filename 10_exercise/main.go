package main

import (
	"fmt"
	"math"
)

type Circle struct {
	Radius float64
}

type Rectangle struct {
	Width, Height float64
}

// TODO: Add method Area() float64 on Circle
// Formula: π * r²  (use math.Pi)

// TODO: Add method Perimeter() float64 on Circle
// Formula: 2 * π * r

// TODO: Add method Area() float64 on Rectangle
// Formula: width * height

// TODO: Add method Perimeter() float64 on Rectangle
// Formula: 2 * (width + height)

// TODO: Add a pointer receiver method Scale(factor float64) on Circle
// that multiplies the Radius by factor (modifies the original).

func main() {
	c := Circle{Radius: 5}
	r := Rectangle{Width: 4, Height: 6}

	fmt.Printf("Circle    - Area: %.2f, Perimeter: %.2f\n", c.Area(), c.Perimeter())
	fmt.Printf("Rectangle - Area: %.2f, Perimeter: %.2f\n", r.Area(), r.Perimeter())

	c.Scale(2)
	fmt.Printf("Circle after Scale(2) - Radius: %.2f, Area: %.2f\n", c.Radius, c.Area())

	_ = math.Pi
}
