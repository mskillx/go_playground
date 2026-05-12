# Exercise 18 — Channels

## Topic
Communicating between goroutines using unbuffered and buffered channels.

## Concept Explanation
A channel is a typed conduit for passing values between goroutines:
```go
ch := make(chan int)        // unbuffered — send blocks until receiver is ready
ch := make(chan int, 5)     // buffered — send blocks only when full
ch <- 42                   // send
v := <-ch                  // receive
close(ch)                  // signal no more sends
for v := range ch { ... }  // drain until closed
```

**Direction types** restrict a channel to send-only or receive-only:
```go
func send(ch chan<- int) { ch <- 1 }
func recv(ch <-chan int) { v := <-ch; _ = v }
```

**Never close a channel from the receiver side.** Only the sender should close.

## What You Will Build
A two-stage pipeline (`producer` → `square`) and a buffered channel demo.

## What Is Missing in main.go
- Body of `producer` (goroutine sending 1..n then closing).
- Body of `square` (goroutine reading, squaring, forwarding).
- The two goroutine launches in `main`.
- The buffered channel section.

## Step-by-Step Instructions
1. `producer`: `go func() { for i := 1; i <= n; i++ { ch <- i }; close(ch) }()`.
2. `square`: `go func() { for v := range in { out <- v*v }; close(out) }()`.
3. In `main`: launch both goroutines.
4. Create buffered `ch := make(chan string, 3)`, send three strings, then receive and print.
5. Run with `go run main.go`.

## Expected Output
```
1
4
9
16
25

--- Buffered channel demo ---
ping
pong
pang
```

## Optional Challenge
- Add a third `filter` stage that only forwards odd squares.
- Implement a `done` channel to cancel the pipeline early.
- Benchmark buffered vs. unbuffered channels for throughput.
