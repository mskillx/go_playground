# Exercise 10 — Methods

## Topic
Attaching behaviour to types using value receivers and pointer receivers.

## Concept Explanation
A method is a function with a receiver argument declared before the function name:
```go
type Counter struct{ n int }

// Value receiver — works on a copy
func (c Counter) Value() int { return c.n }

// Pointer receiver — can modify the original
func (c *Counter) Increment() { c.n++ }
```

**Rules of thumb:**
- Use a **pointer receiver** when the method needs to mutate the struct, or when the struct is large.
- Use a **value receiver** for small read-only structs.
- Be consistent: if any method uses a pointer receiver, prefer all methods to do so.

Go automatically takes the address when calling a pointer receiver on an addressable value:
```go
c := Counter{}
c.Increment()  // Go rewrites as (&c).Increment()
```

## What You Will Build
`Circle` and `Rectangle` types with `Area()`, `Perimeter()` methods, plus a `Scale()` pointer receiver on `Circle`.

## What Is Missing in main.go
All six method bodies. Add them between the struct definitions and `main`.

## Step-by-Step Instructions
1. `(c Circle) Area() float64`: return `math.Pi * c.Radius * c.Radius`.
2. `(c Circle) Perimeter() float64`: return `2 * math.Pi * c.Radius`.
3. `(r Rectangle) Area() float64`: return `r.Width * r.Height`.
4. `(r Rectangle) Perimeter() float64`: return `2 * (r.Width + r.Height)`.
5. `(c *Circle) Scale(factor float64)`: `c.Radius *= factor`.
6. Run with `go run main.go`.

## Expected Output
```
Circle    - Area: 78.54, Perimeter: 31.42
Rectangle - Area: 24.00, Perimeter: 20.00
Circle after Scale(2) - Radius: 10.00, Area: 314.16
```

## Optional Challenge
- Add a `String() string` method to both types implementing `fmt.Stringer`.
- Add a `Triangle` struct and its methods.
- Create a `[]interface{ Area() float64 }` slice and sum all areas.
