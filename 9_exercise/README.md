# Exercise 9 — Structs

## Topic
Defining and using structs, struct literals, embedded structs, and constructor functions.

## Concept Explanation
A struct groups related fields into a single type:
```go
type Point struct {
    X, Y float64
}
p := Point{X: 1.0, Y: 2.0}  // named literal (preferred)
p2 := Point{1.0, 2.0}        // positional (fragile, avoid)
```

**Embedding** lets one struct include another by value:
```go
type Named struct{ Name string }
type Person struct {
    Named          // embedded — fields promoted
    Age int
}
p := Person{Named: Named{Name: "Alice"}, Age: 30}
fmt.Println(p.Name) // promoted field
```

**Constructor functions** are the idiomatic Go pattern (no classes):
```go
func NewPoint(x, y float64) Point { return Point{X: x, Y: y} }
```

## What You Will Build
Three struct types (`Person`, `Address`, `Employee`) and a constructor function.

## What Is Missing in main.go
- The struct type definitions for `Person`, `Address`, and `Employee`.
- The implementation of `newPerson`.
- Code in `main` to create and print instances.

## Step-by-Step Instructions
1. Define `Person`, `Address`, and `Employee` structs as described in the TODO comments.
2. Change the return type of `newPerson` from `interface{}` to `Person` and implement it.
3. In `main`: create a `Person` via `newPerson`, print all its fields.
4. Create an `Employee` using a struct literal, access `emp.Name`, `emp.Address.City`, etc.
5. Run with `go run main.go`.

## Expected Output
```
Person: {Alice 30 alice@example.com}
Employee: Bob works at Acme in Rome earning 75000.00
```

## Optional Challenge
- Add a `String() string` method to `Person` (implementing `fmt.Stringer`) so it prints nicely.
- Create a slice of `Employee` and sort it by `Salary`.
- Try using a pointer to a struct (`*Person`) and observe how modifications propagate.
