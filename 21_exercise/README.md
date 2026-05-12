# Exercise 21 — Testing Basics

## Topic
Writing unit tests and table-driven tests using the `testing` package.

## Concept Explanation
Go has a built-in test framework. Test files end in `_test.go` and are compiled only during `go test`.

**Test function signature:**
```go
func TestFunctionName(t *testing.T) { ... }
```

**Table-driven tests** — the idiomatic Go pattern:
```go
tests := []struct {
    name     string
    input    int
    expected int
}{
    {"positive", 3, 6},
    {"zero", 0, 0},
}
for _, tc := range tests {
    t.Run(tc.name, func(t *testing.T) {
        got := double(tc.input)
        if got != tc.expected {
            t.Errorf("double(%d) = %d; want %d", tc.input, got, tc.expected)
        }
    })
}
```

**t.Error / t.Errorf** — marks test as failed but continues.
**t.Fatal / t.Fatalf** — marks as failed and stops immediately.

Run: `go test ./21_exercise/` or `go test -v ./21_exercise/`.

## What You Will Build
Implement `Divide` and `Abs` in `calculator.go`, then complete the test file.

## What Is Missing
- `Divide` and `Abs` implementations in `calculator.go`.
- `TestAbs` table-driven test in `calculator_test.go`.
- `TestMultiply` in `calculator_test.go`.

## Step-by-Step Instructions
1. `Divide`: if `b == 0`, return `0, ErrDivByZero`; else return `a/b, nil`.
2. `Abs`: if `x < 0`, return `-x`; else return `x`.
3. `TestAbs`: add cases for positive (5 → 5), negative (-9.5 → 9.5), zero (0 → 0).
4. `TestMultiply`: add at least 3 cases.
5. Run: `go test -v ./21_exercise/`.

## Expected Output
```
--- PASS: TestAdd/positive
--- PASS: TestAdd/negative
--- PASS: TestAdd/zero
--- PASS: TestDivide/normal
--- PASS: TestDivide/by_zero
--- PASS: TestAbs/...
--- PASS: TestMultiply/...
PASS
```

## Optional Challenge
- Use `t.Parallel()` in subtests to run them concurrently.
- Add `TestSubtract` with edge cases like `math.MaxFloat64`.
- Explore `testify/assert` as an alternative to manual `t.Errorf` (requires adding a dependency).
