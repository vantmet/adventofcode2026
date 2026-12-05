package main

import (
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

// pressButton applies a single microwave button instruction to the current display value.
func pressButton(value int, button string) int {
	// TODO: implement button operations ([A], [*A], [/A], [A->B], [oct], [bksp])
	trimmed := strings.Trim(button, "[]")

	if trimmed == "bksp" {
		if value < 10 {
			return 0
		} else {
			return value / 10
		}
	}
	if trimmed == "oct" {
		val, err := strconv.Atoi(strconv.FormatInt(int64(value), 8))
		if err != nil {
			log.Fatal("Invalid conversion to Oct....")
		}

		return val
	}

	// The replacement Button "[A->B]"
	if a, b, ok := strings.Cut(trimmed, "->"); ok {
		replaced := strings.ReplaceAll(strconv.Itoa(value), a, b)
		val, err := strconv.Atoi(replaced)
		if err != nil {
			log.Fatal("Invalid replacement result:", err)
		}
		return val
	}
	if strings.HasPrefix(trimmed, "/") || strings.HasPrefix(trimmed, "*") {
		operand, err := strconv.Atoi(trimmed[1:])
		if err != nil {
			log.Fatal("Invalid operand:", err)
		}
		if trimmed[0] == '/' {
			return value / operand
		}
		return value * operand
	}

	replacement, err := strconv.Atoi(trimmed)
	if err != nil {
		log.Fatal("Not a digit!")
	}

	if value >= 0 && replacement > 0 {
		var exisitingDigit = ""
		if value != 0 {
			exisitingDigit = strconv.Itoa(value)
		}
		val, err := strconv.Atoi(exisitingDigit + trimmed)
		if err != nil {
			log.Fatal("Not a valid answer.")
		}
		return val
	}

	return 0
}

// sumReachable returns the sum of all distinct numbers reachable from 0
// in at most maxPresses button presses for the given button list input.
func sumReachable(input string, maxPresses int) int {
	buttons := strings.Fields(input)
	seen := map[int]bool{0: true}
	frontier := []int{0}

	for press := 0; press < maxPresses && len(frontier) > 0; press++ {
		var nextFrontier []int
		for _, val := range frontier {
			for _, button := range buttons {
				nextVal := pressButton(val, button)
				if !seen[nextVal] {
					seen[nextVal] = true
					nextFrontier = append(nextFrontier, nextVal)
				}
			}
		}
		frontier = nextFrontier
	}

	total := 0
	for val := range seen {
		total += val
	}
	return total
}

func main() {
	file, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatal("No input")
	}

	fmt.Printf("Sum of reachable numbers (task 1): %d\n", sumReachable(string(file), 3))
}
