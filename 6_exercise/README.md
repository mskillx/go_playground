# Exercise 6 — Functions

## Topic
Function declarations, multiple return values, named returns, and variadic functions.

## Concept Explanation
**Multiple return values** — idiomatic Go returns a value *and* an error:
```go
func divide(a, b float64) (float64, error) {
    if b == 0 {
        return 0, errors.New("division by zero")
    }
    return a / b, nil
}
```

**Named return values** — names declared in the signature, `return` with no arguments:
```go
func minMax(nums []int) (min, max int) {
    min, max = nums[0], nums[0]
    // ...
    return  // returns current values of min and max
}
```

**Variadic functions** — accept any number of arguments of one type:
```go
func sum(nums ...int) int {
    total := 0
    for _, n := range nums { total += n }
    return total
}
sum(1, 2, 3)         // 6
sum(nums...)         // expand a slice
```

## What You Will Build
Three functions: `divide`, `minMax`, and `sum`.

## What Is Missing in main.go
All three functions return placeholder values. Implement their bodies.

## Step-by-Step Instructions
1. `divide`: check `b == 0`, return `fmt.Errorf(...)` as error; otherwise return `a/b, nil`.
2. `minMax`: initialize min and max to `nums[0]`, loop and update.
3. `sum`: loop over `nums ...int` accumulating total.
4. Run with `go run main.go`.

## Expected Output
```
10 / 3 = 3.3333
Caught error: division by zero
min=1  max=9
sum(1,2,3): 6
sum(10,20,30,40): 100
```

## Optional Challenge
- Add a `power(base, exp float64) float64` function using a loop.
- Make `sum` accept a variadic of any numeric type using generics (`[T int | float64]`).
- Write a higher-order function `apply(f func(int) int, nums []int) []int`.
