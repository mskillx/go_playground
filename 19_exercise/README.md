# Exercise 19 — Select Statement

## Topic
Multiplexing channel operations with `select` and handling timeouts.

## Concept Explanation
`select` waits on multiple channel operations, executing the first one that is ready (or choosing randomly if several are ready simultaneously):
```go
select {
case v := <-ch1:
    fmt.Println("from ch1:", v)
case ch2 <- x:
    fmt.Println("sent to ch2")
case <-time.After(500 * time.Millisecond):
    fmt.Println("timeout")
default:
    fmt.Println("nothing ready")
}
```

`time.After(d)` returns a channel that receives a value after duration `d` — the idiomatic timeout pattern.

A `select {}` with no cases blocks forever (useful to keep main alive).

## What You Will Build
`ticker`, `withTimeout`, and `merge` functions using `select`.

## What Is Missing in main.go
- Body of `ticker` (periodic sends using `time.NewTicker`).
- Body of `withTimeout` (select with `time.After`).
- Body of `merge` (fan-in two channels using select or goroutines).

## Step-by-Step Instructions
1. `ticker`: `t := time.NewTicker(interval); defer t.Stop()`. Loop `count` times, send `t.C` value to `ch`, then close.
2. `withTimeout`: `select { case t, ok := <-ch: if !ok { return "done", false }; return t.Format(...), false; case <-time.After(timeout): return "", true }`.
3. `merge`: launch one goroutine per input channel; each goroutine drains its channel into `out`; use WaitGroup to close `out` when both finish.
4. Run with `go run main.go`.

## Expected Output
```
Received: <time>
Received: <time>
Received: <time>
Received: <time>
Received: <time>
Timeout!

--- merge demo ---
hello
world
foo
bar
```
(merge output order may vary)

## Optional Challenge
- Add a `quit` channel: stop the ticker when a value is sent on `quit`.
- Implement a retry loop with exponential backoff using `select` and `time.After`.
- Use `select` with a `default` case for a non-blocking channel check.
