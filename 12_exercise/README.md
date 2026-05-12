# Exercise 12 — Packages and Modules

## Topic
Organising code into packages, Go modules (`go.mod`), and importing local packages.

## Concept Explanation
Every `.go` file belongs to a package declared at the top:
```go
package mathutils
```

**Exported vs unexported:** identifiers starting with an uppercase letter are exported (public); lowercase is package-private.

A **module** is a collection of packages defined by a `go.mod` file:
```
module go_playground

go 1.22
```

Import a local package using the full module path:
```go
import "go_playground/12_exercise/mathutils"
```

## Project Structure
```
12_exercise/
  main.go              ← imports mathutils
  mathutils/
    mathutils.go       ← the package to implement
```

## What You Will Build
Three math utility functions in the `mathutils` package:
- `IsPrime(n int) bool`
- `Fibonacci(n int) []int`
- `GCD(a, b int) int`

## What Is Missing
In `mathutils/mathutils.go`:
- Bodies of all three functions.

## Step-by-Step Instructions
1. `IsPrime`: return false for n ≤ 1; loop from 2 to √n checking divisibility.
2. `Fibonacci`: handle n==0 and n==1 as edge cases; use a loop building the slice.
3. `GCD`: Euclid's algorithm — `for b != 0 { a, b = b, a%b }; return a`.
4. Run from the `12_exercise/` directory: `go run main.go` (or `go run .`).

## Expected Output
```
IsPrime(1) = false
IsPrime(2) = true
IsPrime(3) = true
IsPrime(4) = false
IsPrime(13) = true
IsPrime(17) = true
IsPrime(20) = false
IsPrime(97) = true

First 10 Fibonacci numbers: [0 1 1 2 3 5 8 13 21 34]

GCD(12, 8) = 4
GCD(100, 75) = 25
GCD(17, 5) = 1
```

## Optional Challenge
- Add `LCM(a, b int) int` using the relationship `LCM = a*b / GCD(a,b)`.
- Write a test file `mathutils_test.go` inside the `mathutils` package.
- Add a `Primes(max int) []int` that returns all primes up to max (Sieve of Eratosthenes).
