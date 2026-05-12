# Exercise 24 — Advanced Patterns: Worker Pools and Pipelines

## Topic
Combining goroutines, channels, and context into production-ready concurrency patterns.

## Concept Explanation
**Worker Pool** — a fixed number of goroutines that process a stream of jobs:
```
                ┌─ worker 1 ─┐
jobs ──────────►├─ worker 2 ─┤──► results
                └─ worker 3 ─┘
```
Benefits: bounded concurrency, back-pressure, resource control.

**Pipeline** — stages connected by channels, each stage transforming data:
```
generate ──► transform ──► filter ──► consume
```
Each stage runs in its own goroutine(s). The pipeline is naturally lazy and memory-efficient.

**Context integration** — every stage accepts a `context.Context` and stops when it's cancelled, enabling graceful shutdown.

**Golden rules:**
- Only the sender closes a channel.
- Use WaitGroup + goroutine to close the output channel after all workers finish.
- Always respect `ctx.Done()` in loops.

## What You Will Build
`workerPool`, `squareStage`, and `filterStage` to complete the pipeline+pool demo.

## What Is Missing in main.go
- Body of `worker`.
- Body of `workerPool` (channels, goroutines, collection).
- Body of `squareStage`.
- Body of `filterStage`.

## Step-by-Step Instructions
1. `worker`: `for { select { case <-ctx.Done(): return; case j, ok := <-jobs: if !ok { return }; results <- Result{j, process(j.Input)} } }`.
2. `workerPool`: create buffered channels, launch workers, send jobs in a goroutine (then close), start a closer goroutine, drain results.
3. `squareStage`: `for v := range in { select { case <-ctx.Done(): return; case out <- v*v: } }`.
4. `filterStage`: same pattern, only forward when `predicate(v)` is true.
5. Run with `go run main.go`.

## Expected Output
```
Worker pool results (unordered):
  job 1: 1² = 1
  job 2: 2² = 4
  ...
  job 10: 10² = 100

Pipeline (squares divisible by 3):
9 36 81 144 225 324
```
(pool results in random order; pipeline results are in order)

## Optional Challenge
- Add a second pipeline stage: `addStage` that adds a constant to each value.
- Implement retry logic in the worker: if `process` panics, recover and re-queue the job.
- Use `errgroup.Group` (from `golang.org/x/sync`) to propagate errors from workers.
