package main

// BubbleSort sorts a copy of nums in ascending order using bubble sort.
// TODO: Implement bubble sort. Remember to work on a copy so the original is unchanged.
func BubbleSort(nums []int) []int {
	cp := make([]int, len(nums))
	copy(cp, nums)
	// TODO: implement bubble sort on cp
	return cp
}

// BinarySearch searches for target in the sorted slice nums.
// Returns the index if found, or -1 if not present.
// TODO: Implement iterative binary search.
func BinarySearch(nums []int, target int) int {
	return -1
}
