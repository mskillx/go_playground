# Exercise 1 — Hello World & Go Basics

## Topic
Your first Go program: packages, imports, and printing to the console.

## Concept Explanation
Every Go program starts in the `main` package inside a `main()` function — this is the entry point.
To print output, you need the standard library package `fmt`.
Packages are imported with the `import` keyword.

```go
import "fmt"
```

`fmt.Println` writes a line to standard output followed by a newline.

## What You Will Build
A program that prints `Hello, Go!` to the console.

## What Is Missing in main.go
1. The `import "fmt"` statement at the top of the file.
2. The actual `fmt.Println(...)` call inside `main()`.

## Step-by-Step Instructions
1. Add `import "fmt"` below `package main`.
2. Inside `main()`, call `fmt.Println("Hello, Go!")`.
3. Run with `go run main.go` from inside the `1_exercise/` folder.

## Expected Output
```
Hello, Go!
```

## Optional Challenge
- Print a multi-line greeting using multiple `fmt.Println` calls.
- Use `fmt.Printf("Hello, %s!\n", "Go")` and observe how format verbs work.
- Try `fmt.Print` (no newline) and see how the output differs.
