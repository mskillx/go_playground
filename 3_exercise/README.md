# Exercise 3 — Data Types

## Topic
Go's built-in data types and explicit type conversion.

## Concept Explanation
Go is statically typed. The main primitive types are:

| Type      | Example values         | Zero value |
|-----------|------------------------|------------|
| `int`     | -1, 0, 42              | 0          |
| `float64` | 3.14, -0.5             | 0.0        |
| `bool`    | true, false            | false      |
| `string`  | "hello", ""            | ""         |
| `byte`    | 'A' (alias for uint8)  | 0          |

Go does **not** do implicit type conversion. You must convert explicitly:
```go
var i int = 42
var f float64 = float64(i)  // explicit conversion
```

`fmt.Printf` format verbs:
- `%v` — default format
- `%T` — type of the value
- `%d` — integer, `%f` — float, `%s` — string, `%t` — bool

## What You Will Build
A program that declares variables of multiple types, prints them with their types, converts between types, and checks a condition.

## What Is Missing in main.go
- Declarations and assignments for `score`, `temperature`, `isOnline`, `greeting`.
- The `fmt.Printf` calls printing each variable with its type.
- The `float64(score)` conversion stored in `scoreFloat`.
- An `if` statement that prints `"Fever!"` if `temperature > 37.5`, else `"Normal"`.

## Step-by-Step Instructions
1. Declare and assign all four variables.
2. Use `fmt.Printf("score: %v (type: %T)\n", score, score)` pattern for each.
3. Convert `score` to `float64` and print it.
4. Write the temperature check using an `if/else`.
5. Run with `go run main.go`.

## Expected Output (example values)
```
score: 95 (type: int)
temperature: 38.2 (type: float64)
isOnline: true (type: bool)
greeting: Hello (type: string)
scoreFloat: 95 (type: float64)
Fever!
```

## Optional Challenge
- Declare a `byte` variable with a letter value and print it as a number and as a character.
- Explore `int8`, `int32`, `int64`, `float32` — how do their ranges differ?
- Use `strconv.Itoa(score)` to convert an int to a string.
