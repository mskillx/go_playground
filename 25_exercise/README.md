# Exercise 25 — Capstone: In-Memory Task Manager CLI

## Topic
Final project — integrating all learned concepts into a working command-line application.

## Concept Explanation
This capstone exercise synthesises everything from the previous 24 exercises:

| Concept               | Used in                                      |
|-----------------------|----------------------------------------------|
| Structs & methods     | `Task`, `TaskStore`                          |
| Interfaces            | `fmt.Stringer` via `Priority.String()`       |
| Error handling        | `ErrNotFound`, method error returns          |
| Slices & maps         | `tasks []Task` storage, filtering            |
| Control flow          | `switch` in CLI dispatcher                   |
| Iota/constants        | `Priority` enum                              |
| Variadic / closures   | `parsePriority` helper                       |
| File I/O patterns     | `bufio.Scanner` for reading stdin            |
| Sorting               | `ByPriority` with insertion sort             |

## What You Will Build
A fully interactive CLI task manager with these commands:

```
add <title> [low|medium|high]   — add a new task
done <id>                        — mark task as completed
delete <id>                      — remove a task
list [all|pending]               — show tasks
sort                             — show tasks sorted by priority
quit                             — exit
```

## What Is Missing in main.go
- Body of `Add` — create and append a new `Task`.
- Body of `Complete` — find by id, set `Done = true`.
- Body of `Delete` — find by id, remove from slice.
- Body of `List` — filter by `onlyPending`.
- Body of `ByPriority` — sort descending by `Priority`.

## Step-by-Step Instructions
1. `Add`: create `Task{ID: ts.nextID, Title: title, Priority: priority, CreatedAt: time.Now()}`, append, increment `ts.nextID`, return the task.
2. `Complete`: range over `ts.tasks` with index; if `t.ID == id`, set `ts.tasks[i].Done = true`, return nil; after loop return `ErrNotFound`.
3. `Delete`: find the index; use `append(ts.tasks[:i], ts.tasks[i+1:]...)` to remove; return `ErrNotFound` if not found.
4. `List`: if `!onlyPending`, return all; otherwise build a filtered slice of undone tasks.
5. `ByPriority`: copy the slice, then insertion sort by `Priority` descending.
6. Run with `go run main.go` and try all commands interactively.

## Example Session
```
Task Manager - commands: add <title> [low|medium|high], done <id>, delete <id>, list [all|pending], sort, quit
> add Buy groceries low
Added task #1
> add Deploy hotfix high
Added task #2
> add Write tests medium
Added task #3
> list
  [ ] #1 [Low]    Buy groceries  (created: 10:30:01)
  [ ] #2 [High]   Deploy hotfix  (created: 10:30:03)
  [ ] #3 [Medium] Write tests    (created: 10:30:05)
> sort
  [ ] #2 [High]   Deploy hotfix
  [ ] #3 [Medium] Write tests
  [ ] #1 [Low]    Buy groceries
> done 2
Task #2 marked done
> list pending
  [ ] #1 [Low]    Buy groceries
  [ ] #3 [Medium] Write tests
> quit
Bye!
```

## Optional Challenge
- Persist tasks to a JSON file using `encoding/json` and reload on startup.
- Add a `due <id> <date>` command and a `DueDate time.Time` field.
- Add a search command: `find <keyword>` returning tasks whose title contains the keyword.
- Write a full test suite for `TaskStore` covering all methods.
