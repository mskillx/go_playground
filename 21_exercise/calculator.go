package main

import "errors"

var ErrDivByZero = errors.New("division by zero")

// Add returns a + b.
func Add(a, b float64) float64 {
	return a + b
}

// Subtract returns a - b.
func Subtract(a, b float64) float64 {
	return a - b
}

// Multiply returns a * b.
func Multiply(a, b float64) float64 {
	return a * b
}

// Divide returns a / b. Returns ErrDivByZero if b == 0.
// TODO: Implement this function. Return (0, ErrDivByZero) when b == 0.
func Divide(a, b float64) (float64, error) {
	return 0, nil
}

// Abs returns the absolute value of x.
// TODO: Implement without using math package.
func Abs(x float64) float64 {
	return 0
}
