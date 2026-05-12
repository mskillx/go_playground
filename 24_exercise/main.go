package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// Job represents a unit of work: an ID and an input value.
type Job struct {
	ID    int
	Input int
}

// Result pairs a job with its computed output.
type Result struct {
	Job    Job
	Output int
}

// worker is a single pool worker.
// It reads Jobs from jobs, applies process, and sends Results to results.
// It stops when jobs is closed or ctx is cancelled.
// TODO: Implement. Use a select with ctx.Done() and reading from jobs.
func worker(ctx context.Context, id int, jobs <-chan Job, results chan<- Result, process func(int) int, wg *sync.WaitGroup) {
	defer wg.Done()
	// TODO: loop with select
}

// workerPool creates numWorkers workers, sends all jobs to them, collects results.
// Returns a slice of Results (order may vary).
// TODO: Implement:
//  1. Create jobs and results channels
//  2. Launch numWorkers goroutines via worker()
//  3. Send all jobs to the jobs channel, then close it
//  4. Close results once all workers finish (use WaitGroup + goroutine)
//  5. Collect all results from the results channel and return them
func workerPool(ctx context.Context, jobs []Job, numWorkers int, process func(int) int) []Result {
	return nil
}

// pipeline stage: generate numbers 1..n
func generate(ctx context.Context, n int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		for i := 1; i <= n; i++ {
			select {
			case <-ctx.Done():
				return
			case out <- i:
			}
		}
	}()
	return out
}

// pipeline stage: square each number
// TODO: Implement. Read from in, send n*n to out. Close out when in closes.
func squareStage(ctx context.Context, in <-chan int) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		// TODO: implement
	}()
	return out
}

// pipeline stage: filter — only pass through values divisible by predicate
// TODO: Implement similarly to squareStage.
func filterStage(ctx context.Context, in <-chan int, predicate func(int) bool) <-chan int {
	out := make(chan int)
	go func() {
		defer close(out)
		// TODO: implement
	}()
	return out
}

func main() {
	ctx := context.Background()

	// Worker pool demo
	jobs := make([]Job, 10)
	for i := range jobs {
		jobs[i] = Job{ID: i + 1, Input: i + 1}
	}

	results := workerPool(ctx, jobs, 3, func(n int) int {
		time.Sleep(10 * time.Millisecond)
		return n * n
	})
	fmt.Println("Worker pool results (unordered):")
	for _, r := range results {
		fmt.Printf("  job %d: %d² = %d\n", r.Job.ID, r.Job.Input, r.Output)
	}

	// Pipeline demo: generate 1..20, square, keep multiples of 3
	fmt.Println("\nPipeline (squares divisible by 3):")
	nums := generate(ctx, 20)
	squares := squareStage(ctx, nums)
	filtered := filterStage(ctx, squares, func(n int) bool { return n%3 == 0 })
	for v := range filtered {
		fmt.Print(v, " ")
	}
	fmt.Println()
}
