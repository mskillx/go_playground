package main

import "fmt"

func sumUpTo(n int) int {
	// TODO: Use a for loop to compute the sum of all integers from 1 to n (inclusive)
	return 0
}

func fizzbuzz(n int) {
	// TODO: Loop from 1 to n.
	// Print "FizzBuzz" if divisible by both 3 and 5,
	// "Fizz" if divisible by 3 only,
	// "Buzz" if divisible by 5 only,
	// otherwise print the number.
}

func reverseSlice(s []int) []int {
	// TODO: Return a new slice with elements in reverse order.
	// Do not modify the original slice.
	return nil
}

func main() {
	fmt.Println("Sum 1..10:", sumUpTo(10))

	fmt.Println("\nFizzBuzz 1..20:")
	fizzbuzz(20)

	original := []int{1, 2, 3, 4, 5}
	fmt.Println("\nOriginal:", original)
	fmt.Println("Reversed:", reverseSlice(original))
}
