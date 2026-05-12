package main

import (
	"errors"
	"fmt"
)

// TODO: Implement divide(a, b float64) (float64, error)
// Return an error if b == 0 (use errors.New or fmt.Errorf)
func divide(a, b float64) (float64, error) {
	return 0, nil
}

// TODO: Implement minMax(nums []int) (min, max int)
// Return the minimum and maximum values from the slice.
// Use named return values.
func minMax(nums []int) (min, max int) {
	return
}

// TODO: Implement sum(nums ...int) int
// Use a variadic parameter to accept any number of ints and return their sum.
func sum(nums ...int) int {
	return 0
}

func main() {
	result, err := divide(10, 3)
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Printf("10 / 3 = %.4f\n", result)
	}

	_, err = divide(5, 0)
	if err != nil {
		fmt.Println("Caught error:", err)
	}

	nums := []int{3, 1, 4, 1, 5, 9, 2, 6}
	lo, hi := minMax(nums)
	fmt.Printf("min=%d  max=%d\n", lo, hi)

	fmt.Println("sum(1,2,3):", sum(1, 2, 3))
	fmt.Println("sum(10,20,30,40):", sum(10, 20, 30, 40))

	_ = errors.New // suppress unused import
}
