package main

import (
	"fmt"

	"go_playground/12_exercise/mathutils"
)

func main() {
	// Test IsPrime
	primes := []int{1, 2, 3, 4, 13, 17, 20, 97}
	for _, n := range primes {
		fmt.Printf("IsPrime(%d) = %v\n", n, mathutils.IsPrime(n))
	}

	// Test Fibonacci
	fmt.Println("\nFirst 10 Fibonacci numbers:", mathutils.Fibonacci(10))

	// Test GCD
	pairs := [][2]int{{12, 8}, {100, 75}, {17, 5}}
	for _, p := range pairs {
		fmt.Printf("GCD(%d, %d) = %d\n", p[0], p[1], mathutils.GCD(p[0], p[1]))
	}
}
