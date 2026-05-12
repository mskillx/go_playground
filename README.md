# Go Playground — Learn Go from Beginner to Advanced

A self-contained, hands-on learning repository of 25 progressive exercises covering Go from first principles to advanced concurrency patterns.

## How to Use

Each exercise lives in its own numbered folder. Inside you will find:

- **`main.go`** — partially implemented code with `TODO` comments where you fill in the logic.
- **`README.md`** — concept explanation, step-by-step instructions, and expected output.

Work through the exercises in order. Each one builds on the previous.

### Running an Exercise
```bash
cd 1_exercise
go run main.go
```

For exercises with tests (21, 22):
```bash
go test -v ./21_exercise/
go test -bench=. -benchmem ./22_exercise/
```

### Race Detector (exercises 16-20)
```bash
go run -race ./16_exercise/main.go
```

## Prerequisites
- Go 1.22+ installed (https://go.dev/dl)
- Any text editor or IDE (VS Code + Go extension recommended)

---

## Exercise Map

| #  | Topic                      | Key Concepts                                        |
|----|----------------------------|-----------------------------------------------------|
| 1  | Hello World                | package main, import, fmt.Println                   |
| 2  | Variables & Constants      | var, const, :=, zero values                         |
| 3  | Data Types                 | int, float64, bool, string, type conversion         |
| 4  | Control Flow               | if/else, switch, no fall-through                    |
| 5  | Loops                      | for (3 forms), range, break, continue               |
| 6  | Functions                  | Multiple returns, named returns, variadic ...       |
| 7  | Arrays & Slices            | append, copy, len, cap, slice tricks                |
| 8  | Maps                       | CRUD operations, two-value lookup, delete           |
| 9  | Structs                    | Struct literals, embedding, constructor functions   |
| 10 | Methods                    | Value receivers, pointer receivers                  |
| 11 | Interfaces                 | Implicit satisfaction, type switch, polymorphism    |
| 12 | Packages & Modules         | go.mod, exported identifiers, local imports         |
| 13 | Error Handling             | error interface, sentinel errors, errors.Is/As      |
| 14 | File I/O                   | os.Create/Open, bufio.Scanner, WriteFile            |
| 15 | Defer, Panic, Recover      | LIFO defer, panic/recover, cleanup pattern          |
| 16 | sync Basics                | sync.Mutex, sync.WaitGroup, race detector           |
| 17 | Goroutines                 | go, loop-variable capture, parallel work            |
| 18 | Channels                   | Unbuffered/buffered, direction types, close         |
| 19 | Select                     | Timeout, time.After, fan-in/merge                   |
| 20 | Concurrency Patterns       | Fan-out, fan-in, worker distribution                |
| 21 | Testing                    | testing.T, table-driven tests, t.Run                |
| 22 | Benchmarking               | testing.B, b.N, -bench flag, benchmem               |
| 23 | Context                    | WithCancel, WithTimeout, WithDeadline               |
| 24 | Advanced Patterns          | Worker pools, pipelines, context integration        |
| 25 | Capstone Project           | In-memory task manager CLI                          |

---

## Learning Tips

- Read the README first, then look at the code before writing any solution.
- Run `go vet` after implementing — it catches common mistakes.
- Run with `-race` on any concurrent exercise.
- If stuck, re-read the README hints; the solution path is described step-by-step.
- Try the Optional Challenges to deepen your understanding.
