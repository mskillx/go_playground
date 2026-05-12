# Exercise 22 — Benchmarking

## Topic
Measuring performance using Go's built-in benchmark framework.

## Concept Explanation
A benchmark function has this signature:
```go
func BenchmarkXxx(b *testing.B) {
    for i := 0; i < b.N; i++ {
        functionUnderTest()
    }
}
```
The testing framework automatically adjusts `b.N` until results are statistically stable.

**Run benchmarks:**
```
go test -bench=. ./22_exercise/
go test -bench=. -benchmem ./22_exercise/   # include memory allocations
go test -bench=BenchmarkBubble -count=5     # repeat 5 times
```

**Reset the timer** when setup takes time:
```go
b.ResetTimer()
```

**Report allocations** manually:
```go
b.ReportAllocs()
```

Benchmarks are only run when `-bench` flag is passed; they never run with plain `go test`.

## What You Will Build
Implement `BubbleSort` and `BinarySearch`, run benchmarks, and compare against `sort.Ints`.

## What Is Missing
- Body of `BubbleSort` in `sort.go`.
- Body of `BinarySearch` in `sort.go`.
- `BenchmarkBinarySearch` in `sort_test.go`.

## Step-by-Step Instructions
1. `BubbleSort`: two nested loops; swap `cp[j]` and `cp[j+1]` if out of order.
2. `BinarySearch`: `lo, hi := 0, len(nums)-1`; loop while `lo <= hi`; compare mid element.
3. Add `BenchmarkBinarySearch` looping over `BinarySearch(sorted1000, target)`.
4. Run `go test -bench=. -benchmem ./22_exercise/` and compare `BubbleSort` vs `StdSort`.

## Expected Test Output
```
PASS
ok  go_playground/22_exercise
```

## Expected Benchmark Output (approximate)
```
BenchmarkBubbleSort-8      1000    1200000 ns/op
BenchmarkStdSort-8        50000      25000 ns/op
BenchmarkBinarySearch-8  5000000        240 ns/op
```
(O(n²) bubble sort is ~50x slower than the standard library's O(n log n) sort)

## Optional Challenge
- Add a `QuickSort` implementation and benchmark it against bubble sort.
- Use `b.ResetTimer()` to exclude the `make`/`copy` setup time from `BubbleSort` benchmark.
- Explore `pprof`: `go test -bench=. -cpuprofile cpu.out && go tool pprof cpu.out`.
