# Exercise 14 — File I/O

## Topic
Reading and writing files using the `os` and `bufio` standard library packages.

## Concept Explanation
**Writing a file:**
```go
f, err := os.Create("file.txt")  // creates or truncates
defer f.Close()
w := bufio.NewWriter(f)
fmt.Fprintln(w, "line 1")
w.Flush()                         // must flush the buffer
```

Or simply:
```go
os.WriteFile("file.txt", []byte("content"), 0644)
```

**Reading a file line-by-line:**
```go
f, err := os.Open("file.txt")    // read-only
defer f.Close()
scanner := bufio.NewScanner(f)
for scanner.Scan() {
    line := scanner.Text()
}
```

**Appending:**
```go
f, _ = os.OpenFile("file.txt", os.O_APPEND|os.O_WRONLY, 0644)
```

Always `defer f.Close()` immediately after opening.

## What You Will Build
Three functions: `writeFile`, `readLines`, and `countWords`.

## What Is Missing in main.go
The bodies of all three functions.

## Step-by-Step Instructions
1. `writeFile`: use `os.Create` + `bufio.NewWriter`. Write each line with `fmt.Fprintln`, then `Flush`.
2. `readLines`: use `os.Open` + `bufio.NewScanner`. Range over scanner; collect `scanner.Text()` lines.
3. `countWords`: call `readLines`, then use `strings.Fields(line)` on each line; accumulate the length.
4. Run with `go run main.go`.

## Expected Output
```
File written successfully.
Read 3 lines:
  1: Go is an open source programming language.
  2: It makes it easy to build simple, reliable, and efficient software.
  3: Go was designed at Google.
Total words: 22
```

## Optional Challenge
- Implement `appendToFile(path, line string) error`.
- Count the frequency of each word across the file using a `map[string]int`.
- Implement a `copyFile(src, dst string) error` function using `io.Copy`.
