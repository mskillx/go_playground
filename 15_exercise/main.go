package main

import "fmt"

// safeDiv divides a by b and recovers from any panic, returning an error message.
// TODO: Use defer + recover to catch a panic if b == 0.
// If b == 0, panic with "division by zero".
// The deferred recover should set the named return value 'err'.
func safeDiv(a, b int) (result int, err string) {
	// TODO: add defer/recover here

	// TODO: panic if b == 0
	result = a / b
	return
}

// deferOrder demonstrates that deferred calls execute LIFO (last-in, first-out).
// TODO: defer three fmt.Println calls: "first", "second", "third"
// and observe they print in reverse order: third, second, first.
func deferOrder() {
	fmt.Println("Start of deferOrder")
	// TODO: add three deferred Println calls
	fmt.Println("End of deferOrder")
}

// cleanupDemo simulates opening a resource and always closing it via defer.
// TODO: Print "opening resource", then defer a print of "closing resource",
// then print "using resource".
func cleanupDemo() {
}

func main() {
	r, e := safeDiv(10, 2)
	fmt.Printf("10/2 = %d, err = %q\n", r, e)

	r, e = safeDiv(10, 0)
	fmt.Printf("10/0 = %d, err = %q\n", r, e)

	fmt.Println()
	deferOrder()

	fmt.Println()
	cleanupDemo()
}
