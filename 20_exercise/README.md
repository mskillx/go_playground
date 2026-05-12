# Exercise 20 — Concurrency Patterns: Fan-Out and Fan-In

## Topic
Distributing work across multiple goroutines (fan-out) and collecting results (fan-in).

## Concept Explanation
**Fan-out** — one producer, multiple consumers reading from the same channel:
```
jobs ──┬──► worker1 ──┐
       ├──► worker2 ──┤──► results
       └──► worker3 ──┘
```
All workers read from the same `jobs` channel; Go's scheduler distributes work automatically.

**Fan-in** (merge) — multiple producers writing to a single consumer channel:
```
source1 ──┐
source2 ──┤──► merged
source3 ──┘
```

Together they form the basis of worker pools, map-reduce pipelines, and parallel data processing.

**Closing discipline:** the entity that sends to a channel must close it; never close from the receiver.

## What You Will Build
`fanOut` (distributes jobs across N workers) and `fanIn` (merges multiple channels).

## What Is Missing in main.go
- Body of `fanOut`: launch `numWorkers` goroutines each reading from `jobs`.
- The WaitGroup-based close of `out` in `fanOut`.
- Body of `fanIn`.

## Step-by-Step Instructions
1. `fanOut`: `for i := 0; i < numWorkers; i++ { wg.Add(1); go func() { defer wg.Done(); for j := range jobs { out <- process(j.Input) } }() }`. Then `go func() { wg.Wait(); close(out) }()`.
2. `fanIn`: for each channel, `wg.Add(1); go func(c <-chan int) { defer wg.Done(); for v := range c { out <- v } }(ch)`. Then `go func() { wg.Wait(); close(out) }()`.
3. Run with `go run main.go`.

## Expected Output
```
Squares from 4 workers:
[1 4 9 16 25 36 49 64 81 100 121 144 169 196 225 256 289 324 361 400]
```
(sorted for determinism in main)

## Optional Challenge
- Add cancellation: pass a `context.Context` and stop workers when it's cancelled.
- Implement a rate-limited worker pool using a `time.Ticker`.
- Measure throughput with different numbers of workers and find the optimal concurrency level.
