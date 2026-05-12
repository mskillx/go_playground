package main

import (
	"fmt"
	"sync"
)

// safeCounter is a thread-safe counter.
// TODO: Add a sync.Mutex field named 'mu' and an int field named 'value'.
type safeCounter struct{}

// TODO: Add an Increment() method (pointer receiver) that locks the mutex,
// increments value by 1, then unlocks.
func (c *safeCounter) Increment() {}

// TODO: Add a Value() int method (pointer receiver) that locks, reads, unlocks.
func (c *safeCounter) Value() int { return 0 }

func main() {
	counter := &safeCounter{}
	var wg sync.WaitGroup

	// Launch 100 goroutines, each incrementing the counter 10 times.
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < 10; j++ {
				counter.Increment()
			}
		}()
	}

	// TODO: Wait for all goroutines to finish using wg.Wait()

	fmt.Println("Expected: 1000, Got:", counter.Value())
}
