package main

import (
	"errors"
	"testing"
)

func TestAdd(t *testing.T) {
	tests := []struct {
		name     string
		a, b     float64
		expected float64
	}{
		{"positive", 3, 4, 7},
		{"negative", -1, -2, -3},
		{"zero", 0, 5, 5},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := Add(tc.a, tc.b)
			if got != tc.expected {
				t.Errorf("Add(%v, %v) = %v; want %v", tc.a, tc.b, got, tc.expected)
			}
		})
	}
}

func TestDivide(t *testing.T) {
	t.Run("normal", func(t *testing.T) {
		got, err := Divide(10, 2)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got != 5 {
			t.Errorf("got %v; want 5", got)
		}
	})
	t.Run("by zero", func(t *testing.T) {
		_, err := Divide(5, 0)
		if !errors.Is(err, ErrDivByZero) {
			t.Errorf("expected ErrDivByZero, got %v", err)
		}
	})
}

// TODO: Write a table-driven test for Abs() covering positive, negative, and zero inputs.
func TestAbs(t *testing.T) {
}

// TODO: Write a test for Multiply using at least 3 cases.
func TestMultiply(t *testing.T) {
}
