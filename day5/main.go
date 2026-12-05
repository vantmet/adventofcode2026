package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
)

// pressButton applies a single microwave button instruction to the current display value.
func pressButton(value int, button string) int {
	// TODO: implement button operations ([A], [*A], [/A], [A->B], [oct], [bksp])

	if button == "[bksp]" {
		if value < 10 {
			return 0
		} else {
			fmt.Println(value / 10)
			return value / 10
		}
	}
	if button == "[oct]" {
		val, err := strconv.Atoi(strconv.FormatInt(int64(value), 8))
		if err != nil {
			log.Fatal("Invalid conversion to Oct....")
		}

		return val
	}

	return 0
}

// sumReachable returns the sum of all distinct numbers reachable from 0
// in at most maxPresses button presses for the given button list input.
func sumReachable(input string, maxPresses int) int {
	// TODO: parse buttons and find all distinct reachable values within maxPresses
	return 0
}

func main() {
	file, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatal("No input")
	}

	fmt.Printf("Sum of reachable numbers (task 1): %d\n", sumReachable(string(file), 3))
}
