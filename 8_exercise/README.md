# Exercise 8 — Maps

## Topic
Go's built-in hash map type: creation, reading, writing, deleting, and iterating.

## Concept Explanation
A map stores key-value pairs with O(1) average lookup:
```go
m := map[string]int{}            // empty map literal
m["alice"] = 42                  // set
val := m["alice"]                // get (zero value if missing)
val, ok := m["bob"]              // safe get; ok=false if missing
delete(m, "alice")               // remove key
```

Create with `make` when you know the approximate size:
```go
m := make(map[string]int, 100)
```

**Iteration order is not guaranteed** — use a sorted key slice if you need determinism.

Map zero value is `nil`; writing to a nil map panics. Always initialise with `{}` or `make`.

## What You Will Build
Two functions: `wordCount` and `invert`, plus map manipulation in `main`.

## What Is Missing in main.go
- Bodies of `wordCount` and `invert`.
- Deleting `"Bob"` from `scores`.
- The safe two-value lookup for `"Alice"`.

## Step-by-Step Instructions
1. `wordCount`: range over `words`, increment `result[word]` for each occurrence.
2. `invert`: range over `m`, build new map swapping keys and values.
3. In `main`: `delete(scores, "Bob")` and print.
4. Use `val, ok := scores["Alice"]` and print whether it was found.
5. Run with `go run main.go`.

## Expected Output
```
Word counts: map[go:3 great:1 is:2 fast:1]
Scores: map[Alice:95 Bob:87 Carol:72]
After delete: map[Alice:95 Carol:72]
Alice exists: true, score=95
Inverted: map[95:Alice 72:Carol]
```

## Optional Challenge
- Group a list of strings by their first letter: `map[rune][]string`.
- Implement a simple in-memory cache with a `map[string]string` and a miss counter.
- Detect if two strings are anagrams by comparing their character frequency maps.
