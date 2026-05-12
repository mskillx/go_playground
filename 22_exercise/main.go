package main

import "fmt"

func main() {
	nums := []int{64, 34, 25, 12, 22, 11, 90}
	sorted := BubbleSort(nums)
	fmt.Println("Sorted:", sorted)

	idx := BinarySearch(sorted, 25)
	fmt.Println("BinarySearch for 25:", idx)

	idx = BinarySearch(sorted, 99)
	fmt.Println("BinarySearch for 99:", idx)
}
