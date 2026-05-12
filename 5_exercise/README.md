# Exercise 5 — Loops

## Topic
Go's single loop construct — the `for` statement — and its three forms.

## Concept Explanation
Go has only one loop keyword: `for`. It covers all loop styles:

**C-style loop**
```go
for i := 0; i < 10; i++ { ... }
```

**While-style loop**
```go
for condition { ... }
```

**Infinite loop**
```go
for { ... }  // use break to exit
```

**Range loop** (over slices, maps, strings, channels)
```go
for i, v := range slice { ... }
for _, v := range slice { ... }  // ignore index with _
```

`break` exits the loop, `continue` skips to the next iteration.

## What You Will Build
Three functions:
1. `sumUpTo(n int) int` — sums 1 to n.
2. `fizzbuzz(n int)` — classic FizzBuzz from 1 to n.
3. `reverseSlice(s []int) []int` — returns a reversed copy of a slice.

## What Is Missing in main.go
All three function bodies are stubs returning zero/nil values.

## Step-by-Step Instructions
1. `sumUpTo`: use a `for` loop accumulating into a variable.
2. `fizzbuzz`: use `for i := 1; i <= n; i++` with `if/else` chains and `%` (modulo).
3. `reverseSlice`: create a result slice of the same length, fill it from the end.
4. Run with `go run main.go`.

## Expected Output
```
Sum 1..10: 55

FizzBuzz 1..20:
1 2 Fizz 4 Buzz Fizz 7 8 Fizz Buzz 11 Fizz 13 14 FizzBuzz 16 17 Fizz 19 Buzz

Original: [1 2 3 4 5]
Reversed: [5 4 3 2 1]
```

## Optional Challenge
- Implement `reverseSlice` using two pointers (swap in place on a copy).
- Add a `label` to a nested loop and use `break label` to exit both loops.
- Rewrite `sumUpTo` without a loop using the formula `n*(n+1)/2`.
