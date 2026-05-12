package main

import (
	"fmt"
	"sync"
	"time"
)

// slowTask simulates work by sleeping for duration d, then printing a message.
// TODO: Implement this function. Print: "Task <id> done after <d>"
func slowTask(id int, d time.Duration, wg *sync.WaitGroup) {
	// TODO: Remember to call wg.Done() when finished (use defer)
}

// parallelSum splits nums into halves, computes each half's sum in a separate
// goroutine, then combines the results.
// TODO: Implement using goroutines and a channel (or WaitGroup + shared vars).
func parallelSum(nums []int) int {
	return 0
}

func main() {
	var wg sync.WaitGroup

	tasks := []time.Duration{
		300 * time.Millisecond,
		100 * time.Millisecond,
		200 * time.Millisecond,
		150 * time.Millisecond,
	}

	start := time.Now()
	for i, d := range tasks {
		wg.Add(1)
		// TODO: Launch slowTask as a goroutine
		_ = i
		_ = d
	}
	wg.Wait()
	fmt.Printf("All tasks finished in %v\n", time.Since(start).Round(time.Millisecond))

	nums := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	fmt.Println("Parallel sum:", parallelSum(nums)) // expected: 55
}
