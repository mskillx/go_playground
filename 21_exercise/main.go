package main

import "fmt"

func main() {
	fmt.Println("Add(3, 4)        =", Add(3, 4))
	fmt.Println("Subtract(10, 3)  =", Subtract(10, 3))
	fmt.Println("Multiply(6, 7)   =", Multiply(6, 7))

	result, err := Divide(10, 2)
	fmt.Printf("Divide(10, 2)    = %.2f, err=%v\n", result, err)

	_, err = Divide(5, 0)
	fmt.Printf("Divide(5, 0)     err=%v\n", err)

	fmt.Println("Abs(-9.5)        =", Abs(-9.5))
}
