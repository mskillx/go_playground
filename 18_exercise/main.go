package main

import "fmt"

// producer sends integers 1..n to ch, then closes it.
// TODO: Implement using a goroutine. Send values in a loop, then close ch.
func producer(n int, ch chan<- int) {
}

// square reads from in, squares each value, and sends to out.
// Closes out when in is closed.
// TODO: Implement using a for-range loop on in.
func square(in <-chan int, out chan<- int) {
}

func main() {
	// Pipeline: producer -> square -> print

	naturals := make(chan int)
	squares := make(chan int)

	// TODO: Launch producer(5, naturals) as a goroutine
	// TODO: Launch square(naturals, squares) as a goroutine

	// Drain the squares channel
	for v := range squares {
		fmt.Println(v)
	}
	// Expected output: 1 4 9 16 25

	fmt.Println("\n--- Buffered channel demo ---")

	// TODO: Create a buffered channel with capacity 3
	// TODO: Send "ping", "pong", "pang" to it WITHOUT a goroutine (buffered allows this)
	// TODO: Receive and print all three values
}
