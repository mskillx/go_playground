package main

import "fmt"

func classify(score int) string {
	// TODO: Return a grade string based on score:
	//   score >= 90  -> "A"
	//   score >= 80  -> "B"
	//   score >= 70  -> "C"
	//   score >= 60  -> "D"
	//   otherwise    -> "F"
	return ""
}

func dayType(day string) string {
	// TODO: Use a switch statement to return "weekend" for "Saturday" and "Sunday",
	// and "weekday" for any other value.
	return ""
}

func main() {
	scores := []int{95, 83, 71, 65, 42}
	for _, s := range scores {
		fmt.Printf("Score %d -> Grade: %s\n", s, classify(s))
	}

	days := []string{"Monday", "Saturday", "Wednesday", "Sunday"}
	for _, d := range days {
		fmt.Printf("%s is a %s\n", d, dayType(d))
	}
}
