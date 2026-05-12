# Exercise 2 — Variables and Constants

## Topic
Declaring variables, constants, and Go's short variable declaration syntax.

## Concept Explanation
Go has three ways to declare a variable:

```go
var name string = "Alice"   // explicit type + value
var age int                 // zero value (0 for int)
city := "Rome"              // short declaration, type inferred
```

Constants are declared with `const` and cannot be reassigned:
```go
const pi = 3.14159
const maxRetries int = 5
```

Go is strictly typed — you cannot assign a `string` to an `int` variable.
Every variable must be used; unused variables cause a compilation error.

## What You Will Build
A program that declares several variables and a constant, then prints them.

## What Is Missing in main.go
- The value assigned to `name` (currently zero value `""`).
- The value assigned to `age`.
- The `const pi` declaration.
- The short declaration `city := "Rome"`.
- The two commented-out `fmt.Println` calls must be uncommented.

## Step-by-Step Instructions
1. Assign your name to `name` and your age to `age`.
2. Add `const pi = 3.14159` below the `age` declaration.
3. Add `city := "Rome"` using short declaration.
4. Uncomment the two `fmt.Println` lines for `pi` and `city`.
5. Run with `go run main.go`.

## Expected Output
```
Name: <your name>
Age: <your age>
Pi: 3.14159
City: Rome
```

## Optional Challenge
- Declare multiple variables in a single `var` block:
  ```go
  var (
      x int    = 10
      y string = "hello"
  )
  ```
- Try reassigning a `const` and observe the compilation error.
- Explore Go's zero values: declare variables without assigning and print them.
