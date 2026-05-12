package main

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Priority levels for tasks
type Priority int

const (
	Low Priority = iota
	Medium
	High
)

func (p Priority) String() string {
	switch p {
	case Low:
		return "Low"
	case Medium:
		return "Medium"
	case High:
		return "High"
	default:
		return "Unknown"
	}
}

// Task represents a single to-do item.
type Task struct {
	ID        int
	Title     string
	Done      bool
	Priority  Priority
	CreatedAt time.Time
}

// TaskStore manages a collection of tasks in memory.
type TaskStore struct {
	tasks  []Task
	nextID int
}

// NewTaskStore returns an initialized TaskStore.
func NewTaskStore() *TaskStore {
	return &TaskStore{nextID: 1}
}

// Add creates a new task with the given title and priority.
// TODO: Append a new Task to ts.tasks and increment ts.nextID.
func (ts *TaskStore) Add(title string, priority Priority) Task {
	return Task{}
}

// Complete marks the task with the given id as done.
// Returns ErrNotFound if no task has that id.
// TODO: Implement. Find task by id, set Done=true.
var ErrNotFound = errors.New("task not found")

func (ts *TaskStore) Complete(id int) error {
	return nil
}

// Delete removes the task with the given id.
// Returns ErrNotFound if not present.
// TODO: Implement. Remove the task from the slice.
func (ts *TaskStore) Delete(id int) error {
	return nil
}

// List returns all tasks, optionally filtered.
// If onlyPending is true, return only tasks where Done==false.
// TODO: Implement filtering.
func (ts *TaskStore) List(onlyPending bool) []Task {
	return ts.tasks
}

// ByPriority returns tasks sorted by priority descending (High first).
// TODO: Implement without importing sort (simple insertion sort is fine).
func (ts *TaskStore) ByPriority() []Task {
	return ts.tasks
}

// --- CLI helpers (already implemented — do not modify) ---

func printTask(t Task) {
	status := "[ ]"
	if t.Done {
		status = "[x]"
	}
	fmt.Printf("  %s #%d [%s] %s  (created: %s)\n",
		status, t.ID, t.Priority, t.Title,
		t.CreatedAt.Format("15:04:05"))
}

func parsePriority(s string) (Priority, error) {
	switch strings.ToLower(s) {
	case "low", "l":
		return Low, nil
	case "medium", "med", "m":
		return Medium, nil
	case "high", "h":
		return High, nil
	}
	return Low, fmt.Errorf("unknown priority %q (use low/medium/high)", s)
}

func run(store *TaskStore, scanner *bufio.Scanner) {
	fmt.Println("Task Manager - commands: add <title> [low|medium|high], done <id>, delete <id>, list [all|pending], sort, quit")
	for {
		fmt.Print("> ")
		if !scanner.Scan() {
			break
		}
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			continue
		}
		parts := strings.Fields(line)
		cmd := parts[0]

		switch cmd {
		case "quit", "q", "exit":
			fmt.Println("Bye!")
			return

		case "add":
			if len(parts) < 2 {
				fmt.Println("Usage: add <title> [low|medium|high]")
				continue
			}
			priority := Medium
			title := strings.Join(parts[1:], " ")
			if len(parts) >= 3 {
				if p, err := parsePriority(parts[len(parts)-1]); err == nil {
					priority = p
					title = strings.Join(parts[1:len(parts)-1], " ")
				}
			}
			t := store.Add(title, priority)
			fmt.Printf("Added task #%d\n", t.ID)

		case "done":
			if len(parts) != 2 {
				fmt.Println("Usage: done <id>")
				continue
			}
			id, err := strconv.Atoi(parts[1])
			if err != nil {
				fmt.Println("Invalid id")
				continue
			}
			if err := store.Complete(id); errors.Is(err, ErrNotFound) {
				fmt.Println("Task not found")
			} else {
				fmt.Printf("Task #%d marked done\n", id)
			}

		case "delete", "del":
			if len(parts) != 2 {
				fmt.Println("Usage: delete <id>")
				continue
			}
			id, err := strconv.Atoi(parts[1])
			if err != nil {
				fmt.Println("Invalid id")
				continue
			}
			if err := store.Delete(id); errors.Is(err, ErrNotFound) {
				fmt.Println("Task not found")
			} else {
				fmt.Printf("Task #%d deleted\n", id)
			}

		case "list", "ls":
			onlyPending := len(parts) >= 2 && parts[1] == "pending"
			tasks := store.List(onlyPending)
			if len(tasks) == 0 {
				fmt.Println("  (no tasks)")
			}
			for _, t := range tasks {
				printTask(t)
			}

		case "sort":
			for _, t := range store.ByPriority() {
				printTask(t)
			}

		default:
			fmt.Println("Unknown command:", cmd)
		}
	}
}

func main() {
	store := NewTaskStore()
	scanner := bufio.NewScanner(os.Stdin)
	run(store, scanner)
}
