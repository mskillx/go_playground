package main

import (
	"fmt"
	"sync"
)

// fanOut distributes jobs from the jobs channel across numWorkers goroutines.
// Each worker applies process to each job and sends the result to the returned channel.
// TODO: Implement. Hint: launch numWorkers goroutines; use a sync.WaitGroup to
// close the output channel once all workers are done.
func fanOut(jobs <-chan int, numWorkers int, process func(int) int) <-chan int {
	out := make(chan int)
	var wg sync.WaitGroup
	// TODO: launch numWorkers goroutines, each reading from jobs and sending to out
	// TODO: close out when all workers finish (use wg + goroutine)
	return out
}

// fanIn merges multiple input channels into a single output channel.
// TODO: Implement. Hint: for each channel, launch a goroutine that drains it
// into out; close out when all are done.
func fanIn(channels ...<-chan int) <-chan int {
	out := make(chan int)
	var wg sync.WaitGroup
	// TODO: implement
	_ = wg
	return out
}

// pipeline: generate -> square -> filter (evens only) -> print
func main() {
	jobs := make(chan int, 20)
	for i := 1; i <= 20; i++ {
		jobs <- i
	}
	close(jobs)

	squared := fanOut(jobs, 4, func(n int) int { return n * n })

	fmt.Println("Squares from 4 workers:")
	results := make([]int, 0, 20)
	for v := range squared {
		results = append(results, v)
	}
	// Sort before printing so output is deterministic
	// (goroutine order is not guaranteed)
	for i := 0; i < len(results); i++ {
		for j := i + 1; j < len(results); j++ {
			if results[i] > results[j] {
				results[i], results[j] = results[j], results[i]
			}
		}
	}
	fmt.Println(results)
}
