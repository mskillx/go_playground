package main

import (
	"fmt"
	"math"
)

// Shape is an interface that defines geometric shapes.
// TODO: Add Area() float64 and Perimeter() float64 to this interface.
type Shape interface{}

type Circle struct{ Radius float64 }
type Rectangle struct{ Width, Height float64 }
type Triangle struct{ A, B, C float64 } // side lengths

// TODO: Implement Area() and Perimeter() for Circle
// TODO: Implement Area() and Perimeter() for Rectangle
// TODO: Implement Area() and Perimeter() for Triangle
//   Triangle area: Heron's formula
//     s = (A+B+C)/2 ;  area = sqrt(s*(s-A)*(s-B)*(s-C))
//   Triangle perimeter: A+B+C

// printShapeInfo accepts any Shape and prints its area and perimeter.
// TODO: Implement this function.
func printShapeInfo(s Shape) {
}

func main() {
	shapes := []Shape{
		Circle{Radius: 7},
		Rectangle{Width: 5, Height: 3},
		Triangle{A: 3, B: 4, C: 5},
	}

	for _, s := range shapes {
		printShapeInfo(s)
	}

	_ = math.Sqrt
}
