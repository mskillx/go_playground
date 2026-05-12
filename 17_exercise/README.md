# Exercise 17 — Goroutines

## Topic
Launching concurrent functions with `go`, coordinating with `sync.WaitGroup`, and parallelising work.

## Concept Explanation
A **goroutine** is a lightweight thread managed by the Go runtime. Launching one is cheap (a few KB of stack):
```go
go someFunction(args)
go func() { /* anonymous */ }()
```

Goroutines run concurrently; the runtime schedules them across OS threads.

**Common mistake — loop variable capture:**
```go
for i := 0; i < 3; i++ {
    go func() { fmt.Println(i) }()  // BUG: all print the same i
}
// Fix: pass i as an argument
for i := 0; i < 3; i++ {
    go func(id int) { fmt.Println(id) }(i)
}
```

Use `sync.WaitGroup` to wait for all goroutines to finish before proceeding.

## What You Will Build
`slowTask` (goroutine with WaitGroup) and `parallelSum` (split work across goroutines).

## What Is Missing in main.go
- Body of `slowTask` (sleep, print, WaitGroup done).
- The goroutine launch for each task in `main`.
- Body of `parallelSum` (split into halves, goroutines, combine).

## Step-by-Step Instructions
1. `slowTask`: `defer wg.Done()`, `time.Sleep(d)`, `fmt.Printf("Task %d done after %v\n", id, d)`.
2. In `main`'s loop: `go slowTask(i, d, &wg)`.
3. `parallelSum`: create a channel `ch := make(chan int, 2)`, launch two goroutines each summing a half, read two values from ch and add them.
4. Run with `go run main.go`.

## Expected Output (approximate — tasks run concurrently)
```
Task 1 done after 100ms
Task 3 done after 150ms
Task 2 done after 200ms
Task 0 done after 300ms
All tasks finished in ~300ms
Parallel sum: 55
```

## Optional Challenge
- Measure the speedup: compare `parallelSum` time vs. a sequential sum.
- Run with `go run -race main.go` to verify no data races.
- Implement a parallel map: apply a function to each element of a slice using one goroutine per element.
