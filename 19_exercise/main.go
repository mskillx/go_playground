package main

import (
	"fmt"
	"time"
)

// ticker simulates a periodic event by sending the current time every interval.
// It stops after count ticks.
// TODO: Implement using time.NewTicker. Send count values to ch then close it.
func ticker(interval time.Duration, count int, ch chan<- time.Time) {
}

// withTimeout reads from ch using select.
// If no value arrives within timeout, it returns ("", true) indicating a timeout.
// If ch closes cleanly it returns ("done", false).
// Otherwise it formats and returns the received time.
// TODO: Implement using a select with two cases:
//   case t, ok := <-ch:
//   case <-time.After(timeout):
func withTimeout(ch <-chan time.Time, timeout time.Duration) (string, bool) {
	return "", false
}

// merge combines two string channels into one.
// TODO: Implement using goroutines and a select (or separate goroutines).
// Close the output channel when both inputs are exhausted.
func merge(a, b <-chan string) <-chan string {
	out := make(chan string)
	// TODO: launch goroutine(s)
	return out
}

func main() {
	ch := make(chan time.Time, 5)
	go ticker(100*time.Millisecond, 5, ch)

	for i := 0; i < 6; i++ {
		msg, timedOut := withTimeout(ch, 200*time.Millisecond)
		if timedOut {
			fmt.Println("Timeout!")
		} else {
			fmt.Println("Received:", msg)
		}
	}

	fmt.Println("\n--- merge demo ---")
	ca := make(chan string, 2)
	cb := make(chan string, 2)
	ca <- "hello"
	ca <- "world"
	close(ca)
	cb <- "foo"
	cb <- "bar"
	close(cb)

	for v := range merge(ca, cb) {
		fmt.Println(v)
	}
}
