package main

import (
	"context"
	"fmt"
	"time"
)

// fetchData simulates a slow data fetch.
// It takes a context and a duration for how long the "fetch" takes.
// TODO: Use a select to either:
//   - Complete after d duration and return ("data payload", nil)
//   - Return ("", ctx.Err()) if the context is cancelled/times out first
func fetchData(ctx context.Context, d time.Duration) (string, error) {
	return "", nil
}

// doWithCancel demonstrates manual cancellation.
// TODO:
//  1. Create a context with cancel using context.WithCancel
//  2. Launch a goroutine that calls cancel() after 150ms
//  3. Call fetchData with a 500ms delay
//  4. Print whether it succeeded or was cancelled
func doWithCancel() {
}

// doWithTimeout demonstrates automatic timeout.
// TODO:
//  1. Create a context with a 200ms timeout using context.WithTimeout
//  2. Remember to defer cancel()
//  3. Call fetchData with a 500ms delay
//  4. Print whether it succeeded or timed out
func doWithTimeout() {
}

// doWithDeadline demonstrates a deadline.
// TODO:
//  1. Create a context with deadline = now + 300ms using context.WithDeadline
//  2. Remember to defer cancel()
//  3. Call fetchData with a 100ms delay (should succeed)
//  4. Print the result
func doWithDeadline() {
}

func main() {
	fmt.Println("=== WithCancel ===")
	doWithCancel()

	fmt.Println("\n=== WithTimeout ===")
	doWithTimeout()

	fmt.Println("\n=== WithDeadline (fast fetch) ===")
	doWithDeadline()
}
