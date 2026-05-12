# Exercise 23 — Context Package

## Topic
Propagating cancellation, deadlines, and request-scoped values using `context.Context`.

## Concept Explanation
The `context` package provides a standard way to carry cancellation signals and deadlines across API boundaries and goroutines.

**Creating contexts:**
```go
ctx := context.Background()                  // root context, never cancelled
ctx, cancel := context.WithCancel(parent)    // manual cancel
ctx, cancel := context.WithTimeout(parent, 2*time.Second)
ctx, cancel := context.WithDeadline(parent, time.Now().Add(2*time.Second))
defer cancel() // always defer cancel to release resources
```

**Checking for cancellation:**
```go
select {
case <-ctx.Done():
    return ctx.Err() // context.DeadlineExceeded or context.Canceled
case result := <-workCh:
    return result
}
```

**Values** (use sparingly, only for request-scoped data):
```go
ctx = context.WithValue(ctx, keyType{}, value)
v := ctx.Value(keyType{})
```

## What You Will Build
Three demonstration functions: `doWithCancel`, `doWithTimeout`, `doWithDeadline`.

## What Is Missing in main.go
- Bodies of `fetchData`, `doWithCancel`, `doWithTimeout`, `doWithDeadline`.

## Step-by-Step Instructions
1. `fetchData`: `select { case <-time.After(d): return "data payload", nil; case <-ctx.Done(): return "", ctx.Err() }`.
2. `doWithCancel`: `WithCancel`, goroutine cancels after 150ms, fetch takes 500ms → should be cancelled.
3. `doWithTimeout`: `WithTimeout(ctx, 200ms)`, fetch takes 500ms → should time out.
4. `doWithDeadline`: `WithDeadline(ctx, now+300ms)`, fetch takes 100ms → should succeed.
5. Run with `go run main.go`.

## Expected Output
```
=== WithCancel ===
Cancelled: context canceled

=== WithTimeout ===
Timed out: context deadline exceeded

=== WithDeadline (fast fetch) ===
Success: data payload
```

## Optional Challenge
- Pass a request ID via `context.WithValue` and read it inside `fetchData`.
- Implement a function that respects ctx cancellation while computing a long Fibonacci number.
- Chain contexts: deadline + value + cancel, verify all propagate correctly.
