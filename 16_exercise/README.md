# Exercise 16 — Concurrency Basics: sync Package

## Topic
Safe concurrent access to shared state using `sync.Mutex` and `sync.WaitGroup`.

## Concept Explanation
When multiple goroutines read and write the same variable, you have a **data race** — the result is undefined. The `sync` package provides primitives to prevent this.

**sync.Mutex** — mutual exclusion lock:
```go
var mu sync.Mutex
mu.Lock()
// critical section — only one goroutine here at a time
mu.Unlock()
```
Use `defer mu.Unlock()` right after `Lock()` to prevent forgetting it.

**sync.RWMutex** — allows multiple concurrent readers, exclusive writers.

**sync.WaitGroup** — waits for a group of goroutines to finish:
```go
var wg sync.WaitGroup
wg.Add(1)
go func() {
    defer wg.Done()
    // work
}()
wg.Wait()
```

**Detect races:** run with `go run -race main.go` to enable the race detector.

## What You Will Build
A thread-safe counter type `safeCounter` with `Increment()` and `Value()` methods.

## What Is Missing in main.go
- Fields `mu sync.Mutex` and `value int` inside `safeCounter`.
- Bodies of `Increment()` and `Value()`.
- The `wg.Wait()` call in `main`.

## Step-by-Step Instructions
1. Add `mu sync.Mutex` and `value int` to `safeCounter`.
2. `Increment`: `c.mu.Lock(); defer c.mu.Unlock(); c.value++`.
3. `Value`: `c.mu.Lock(); defer c.mu.Unlock(); return c.value`.
4. In `main`: add `wg.Wait()` before the final print.
5. Run: `go run -race main.go` — no race errors should appear.

## Expected Output
```
Expected: 1000, Got: 1000
```

## Optional Challenge
- Replace `sync.Mutex` with `sync.RWMutex` and use `RLock`/`RUnlock` in `Value`.
- Use `sync/atomic.AddInt64` instead of a mutex — when is this preferable?
- Add a `Reset()` method and call it from one goroutine while others increment.
