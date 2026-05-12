package main

import "fmt"

// TODO: Implement contains(s []string, target string) bool
// Return true if target is found in s, false otherwise.
func contains(s []string, target string) bool {
	return false
}

// TODO: Implement unique(nums []int) []int
// Return a new slice with duplicate values removed, preserving order.
func unique(nums []int) []int {
	return nil
}

// TODO: Implement filter(nums []int, predicate func(int) bool) []int
// Return a new slice containing only elements for which predicate returns true.
func filter(nums []int, predicate func(int) bool) []int {
	return nil
}

func main() {
	fruits := []string{"apple", "banana", "cherry", "date"}
	fmt.Println("Contains 'cherry':", contains(fruits, "cherry"))
	fmt.Println("Contains 'grape':", contains(fruits, "grape"))

	dupes := []int{1, 2, 2, 3, 4, 3, 5}
	fmt.Println("Unique:", unique(dupes))

	numbers := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	evens := filter(numbers, func(n int) bool { return n%2 == 0 })
	fmt.Println("Evens:", evens)

	// TODO: Use append to add "elderberry" to fruits and print the result
	// TODO: Use a 3-element array [3]int and fill it with {10, 20, 30}
}
