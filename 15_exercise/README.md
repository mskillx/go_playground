# Exercise 15 — Defer, Panic, and Recover

## Topic
Resource cleanup with `defer`, controlled failure with `panic`, and recovery with `recover`.

## Concept Explanation
**defer** schedules a function call to run when the enclosing function returns, regardless of how it returns (normal, error, panic):
```go
f, _ := os.Open("file")
defer f.Close()   // guaranteed to run
```

Multiple defers form a **stack** (LIFO — last deferred runs first).

**panic** stops normal execution and unwinds the call stack:
```go
panic("something went wrong")
```

**recover** inside a deferred function catches a panic and allows the program to continue:
```go
defer func() {
    if r := recover(); r != nil {
        fmt.Println("recovered:", r)
    }
}()
```

The canonical use: `panic` for truly unexpected states; `recover` at the boundary of subsystems (e.g., HTTP handler) to convert panics to errors.

## What You Will Build
Three functions: `safeDiv` (panic/recover), `deferOrder` (LIFO demo), `cleanupDemo` (resource simulation).

## What Is Missing in main.go
- The `defer`/`recover` logic in `safeDiv`.
- The panic for `b == 0`.
- Three deferred prints in `deferOrder`.
- The body of `cleanupDemo`.

## Step-by-Step Instructions
1. `safeDiv`: add `defer func() { if r := recover(); r != nil { err = fmt.Sprint(r) } }()` at the top. Then `if b == 0 { panic("division by zero") }`.
2. `deferOrder`: add `defer fmt.Println("third")`, `defer fmt.Println("second")`, `defer fmt.Println("first")`.
3. `cleanupDemo`: print "opening resource", defer "closing resource", print "using resource".
4. Run with `go run main.go`.

## Expected Output
```
10/2 = 5, err = ""
10/0 = 0, err = "division by zero"

Start of deferOrder
End of deferOrder
third
second
first

opening resource
using resource
closing resource
```

## Optional Challenge
- Write a `must(err error)` helper that panics if `err != nil`.
- Use `defer` to measure how long a function takes: record `time.Now()` in a closure.
- Wrap `safeDiv` in a function that re-panics for unexpected errors (only recovering "division by zero").
