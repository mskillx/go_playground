package main

import "fmt"

// wordCount returns a map of word -> frequency for the given string slice.
// TODO: Implement this function.
func wordCount(words []string) map[string]int {
	return nil
}

// invert returns a new map with keys and values swapped.
// Assume all values in the original map are unique.
// TODO: Implement this function.
func invert(m map[string]int) map[int]string {
	return nil
}

func main() {
	words := []string{"go", "is", "great", "go", "is", "fast", "go"}
	counts := wordCount(words)
	fmt.Println("Word counts:", counts)

	scores := map[string]int{
		"Alice": 95,
		"Bob":   87,
		"Carol": 72,
	}
	fmt.Println("Scores:", scores)

	// TODO: Delete "Bob" from scores and print the updated map

	// TODO: Check if "Alice" exists in scores using the two-value map lookup
	// Hint: val, ok := scores["Alice"]

	inverted := invert(scores)
	fmt.Println("Inverted:", inverted)
}
