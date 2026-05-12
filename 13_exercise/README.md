# Exercise 13 — Error Handling Basics

## Topic
The `error` interface, custom error types, sentinel errors, `errors.Is`, and `errors.As`.

## Concept Explanation
Go signals failure through an explicit `error` return value — there are no exceptions.

**The error interface:**
```go
type error interface { Error() string }
```

**Sentinel errors** — package-level variables for expected conditions:
```go
var ErrNotFound = errors.New("not found")
```

**Custom error types** carry structured information:
```go
type ValidationError struct{ Field, Message string }
func (e *ValidationError) Error() string {
    return fmt.Sprintf("validation error on field '%s': %s", e.Field, e.Message)
}
```

**Wrapping errors** with `fmt.Errorf("...: %w", err)` preserves the chain.

**Unwrapping:**
```go
errors.Is(err, ErrNotFound)    // checks if err (or any wrapped err) == ErrNotFound
errors.As(err, &target)        // extracts a concrete type from the error chain
```

## What You Will Build
A `User` lookup system with custom errors, sentinel errors, and proper error wrapping.

## What Is Missing in main.go
- The `ValidationError` struct definition and its `Error()` method.
- Correct value for `ErrNotFound`.
- Bodies of `findUser` and `validateUser`.

## Step-by-Step Instructions
1. Define `ValidationError` with fields `Field` and `Message`.
2. Implement `Error() string` on `*ValidationError`.
3. Set `ErrNotFound = errors.New("user not found")`.
4. `findUser`: range over `users`, return found user or `ErrNotFound`.
5. `validateUser`: check `Name != ""` and `0 <= Age <= 120`; return `&ValidationError{...}` on first failure.
6. Run with `go run main.go`.

## Expected Output
```
Found: Alice
Correctly got ErrNotFound for id=99
Validation failed: field=Name msg=cannot be empty
```

## Optional Challenge
- Add error wrapping: `fmt.Errorf("findUser: %w", ErrNotFound)` and verify `errors.Is` still works.
- Implement a second validation: `Age < 0` → field "Age", message "must be non-negative".
- Create a multi-error type that collects all validation failures at once.
