# Exercise 11 — Interfaces

## Topic
Defining behaviour with interfaces and achieving polymorphism in Go.

## Concept Explanation
An interface declares a set of method signatures. Any type that implements all of them satisfies the interface **implicitly** (no `implements` keyword):
```go
type Stringer interface {
    String() string
}
type Dog struct{ Name string }
func (d Dog) String() string { return "Dog: " + d.Name }

var s Stringer = Dog{Name: "Rex"} // Dog satisfies Stringer
```

**Empty interface** `interface{}` (or `any` in Go 1.18+) accepts any value.

**Type assertion** extracts the concrete type:
```go
d, ok := s.(Dog)
```

**Type switch** branches on the concrete type:
```go
switch v := s.(type) {
case Dog:  fmt.Println("dog:", v.Name)
case Cat:  fmt.Println("cat:", v.Name)
}
```

## What You Will Build
A `Shape` interface with `Area()` and `Perimeter()` methods, implemented by `Circle`, `Rectangle`, and `Triangle`.

## What Is Missing in main.go
- The method signatures inside the `Shape` interface.
- All six method implementations (Area + Perimeter for each shape).
- The body of `printShapeInfo`.

## Step-by-Step Instructions
1. Add `Area() float64` and `Perimeter() float64` to the `Shape` interface.
2. Implement both methods for all three types.
   - Triangle area: Heron's formula — `s := (A+B+C)/2; return math.Sqrt(s*(s-A)*(s-B)*(s-C))`
3. In `printShapeInfo`, print the type name, area, and perimeter.
   - Hint: use a type switch or `fmt.Sprintf("%T", s)`.
4. Run with `go run main.go`.

## Expected Output
```
Circle     - Area: 153.94, Perimeter: 43.98
Rectangle  - Area: 15.00,  Perimeter: 16.00
Triangle   - Area: 6.00,   Perimeter: 12.00
```

## Optional Challenge
- Add a `Describe() string` method to the interface and implement it for each shape.
- Write a function `totalArea(shapes []Shape) float64`.
- Implement `fmt.Stringer` for each shape to customise `fmt.Println` output.
