package main

import (
	"sort"
	"testing"
)

var bigSlice []int

func init() {
	bigSlice = make([]int, 1000)
	for i := range bigSlice {
		bigSlice[i] = 1000 - i
	}
}

func TestBubbleSort(t *testing.T) {
	input := []int{5, 3, 1, 4, 2}
	got := BubbleSort(input)
	want := []int{1, 2, 3, 4, 5}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("index %d: got %d want %d", i, got[i], want[i])
		}
	}
}

func TestBinarySearch(t *testing.T) {
	sorted := []int{1, 3, 5, 7, 9, 11}
	if idx := BinarySearch(sorted, 7); idx != 3 {
		t.Errorf("expected 3, got %d", idx)
	}
	if idx := BinarySearch(sorted, 6); idx != -1 {
		t.Errorf("expected -1, got %d", idx)
	}
}

// BenchmarkBubbleSort measures bubble sort on 1000 elements.
func BenchmarkBubbleSort(b *testing.B) {
	for i := 0; i < b.N; i++ {
		BubbleSort(bigSlice)
	}
}

// BenchmarkStdSort measures the standard library sort for comparison.
func BenchmarkStdSort(b *testing.B) {
	for i := 0; i < b.N; i++ {
		cp := make([]int, len(bigSlice))
		copy(cp, bigSlice)
		sort.Ints(cp)
	}
}

// TODO: Write a benchmark for BinarySearch called BenchmarkBinarySearch.
