package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

// writeFile creates (or truncates) a file at path and writes lines to it,
// one per line. Returns an error if writing fails.
// TODO: Implement using os.Create and a bufio.Writer (or os.WriteFile).
func writeFile(path string, lines []string) error {
	return nil
}

// readLines opens the file at path and returns its lines as a string slice.
// Returns an error if the file cannot be opened or read.
// TODO: Implement using os.Open and bufio.Scanner.
func readLines(path string) ([]string, error) {
	return nil, nil
}

// countWords reads the file at path and returns the total number of words.
// Words are separated by whitespace.
// TODO: Implement this function.
func countWords(path string) (int, error) {
	return 0, nil
}

func main() {
	path := "sample.txt"

	content := []string{
		"Go is an open source programming language.",
		"It makes it easy to build simple, reliable, and efficient software.",
		"Go was designed at Google.",
	}

	if err := writeFile(path, content); err != nil {
		fmt.Println("Write error:", err)
		os.Exit(1)
	}
	fmt.Println("File written successfully.")

	lines, err := readLines(path)
	if err != nil {
		fmt.Println("Read error:", err)
		os.Exit(1)
	}
	fmt.Printf("Read %d lines:\n", len(lines))
	for i, l := range lines {
		fmt.Printf("  %d: %s\n", i+1, l)
	}

	words, err := countWords(path)
	if err != nil {
		fmt.Println("Count error:", err)
		os.Exit(1)
	}
	fmt.Println("Total words:", words)

	os.Remove(path)

	_ = bufio.NewWriter
	_ = strings.Fields
}
