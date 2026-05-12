# Exercise 4 — Control Flow: if/else and switch

## Topic
Conditional logic using `if/else` chains and `switch` statements.

## Concept Explanation
**if/else**
```go
if x > 10 {
    fmt.Println("big")
} else if x > 5 {
    fmt.Println("medium")
} else {
    fmt.Println("small")
}
```
Go does not require parentheses around the condition, but braces are mandatory.

**switch**
```go
switch day {
case "Monday", "Tuesday":
    fmt.Println("early week")
case "Friday":
    fmt.Println("end of week")
default:
    fmt.Println("other day")
}
```
Go's `switch` does **not** fall through by default (no `break` needed).
Multiple values can share a `case` separated by commas.

## What You Will Build
Two functions:
1. `classify(score int) string` — returns a letter grade using `if/else` chains.
2. `dayType(day string) string` — returns "weekend" or "weekday" using `switch`.

## What Is Missing in main.go
Both functions return empty strings. You need to implement the logic.

## Step-by-Step Instructions
1. In `classify`: write an `if/else if/else` chain for the grade thresholds.
2. In `dayType`: write a `switch` on `day` with cases for "Saturday" and "Sunday".
3. Run with `go run main.go`.

## Expected Output
```
Score 95 -> Grade: A
Score 83 -> Grade: B
Score 71 -> Grade: C
Score 65 -> Grade: D
Score 42 -> Grade: F
Monday is a weekday
Saturday is a weekend
Wednesday is a weekday
Sunday is a weekend
```

## Optional Challenge
- Rewrite `classify` using a `switch` with expression-less cases (condition in each case).
- Add a "S" grade for score == 100 (special case).
- Use the short-statement form: `if score := getScore(); score > 90 { ... }`.
