# Exercise 7 — Arrays and Slices

## Topic
Fixed-size arrays and dynamic slices — Go's primary sequence types.

## Concept Explanation
**Arrays** have a fixed size that is part of their type:
```go
var a [3]int           // [0 0 0]
b := [3]int{10, 20, 30}
```

**Slices** are dynamic views over an underlying array:
```go
s := []int{1, 2, 3}
s = append(s, 4)       // grows the slice
sub := s[1:3]          // slice of s from index 1..2
```

Key built-ins: `append`, `copy`, `len`, `cap`.
`make([]int, length, capacity)` pre-allocates.

**Slice tricks:**
```go
// remove element at index i
s = append(s[:i], s[i+1:]...)
```

Functions working with slices use value semantics for the slice header, but share the underlying array — use `copy` when you need independence.

## What You Will Build
Three utility functions: `contains`, `unique`, and `filter`.

## What Is Missing in main.go
- Bodies of `contains`, `unique`, `filter`.
- The `append` call to add "elderberry" to `fruits`.
- The 3-element array declaration and print.

## Step-by-Step Instructions
1. `contains`: range over `s`, return `true` when you find `target`.
2. `unique`: use a `map[int]bool` to track seen values; append only unseen.
3. `filter`: range over `nums`, append `v` only when `predicate(v)` is true.
4. Append "elderberry" to `fruits` and print.
5. Declare `arr := [3]int{10, 20, 30}` and print it.
6. Run with `go run main.go`.

## Expected Output
```
Contains 'cherry': true
Contains 'grape': false
Unique: [1 2 3 4 5]
Evens: [2 4 6 8 10]
[apple banana cherry date elderberry]
[10 20 30]
```

## Optional Challenge
- Implement `map(nums []int, f func(int) int) []int` (transform each element).
- Implement `flatten(matrix [][]int) []int`.
- Benchmark `contains` with a linear search vs. a map lookup.
