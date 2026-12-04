package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

func minInstructions(barcode string) int {
	var minInLen int
	colourmap := make(map[rune]int)

	for _, r := range barcode {
		if r != '?' {
			colourmap[r]++
		}
	}
	if len(colourmap) == 0 {
		return 1 //we know this barcode is all '?'
	}

	slots := make([]byte, len(barcode))

	for p := len(colourmap); p <= len(barcode); p++ {
		disagreements := false
		for i, c := range barcode {
			if c == '?' {
				continue
			}
			slot := i % p
			if slots[slot] == 0 {
				slots[slot] = byte(c)
			} else if slots[slot] != byte(c) {
				disagreements = true
				break
			}
		}
		if !disagreements {
			minInLen = p
			break
		}
		clear(slots[:p])
	}

	return minInLen
}

func totalInstructions(input string, stripNewlines bool) int {
	if stripNewlines {
		var barcode string = strings.Join(strings.Fields(input), "")
		return minInstructions(barcode)
	}

	var total int
	for line := range strings.Lines(input) {
		line = strings.TrimSpace(line)
		if len(line) == 0 {
			continue
		}
		total = total + minInstructions(line)
	}

	return total
}

func main() {
	file, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatal("No input")
	}

	fmt.Printf("Total Instructions for task 1: %d\n", totalInstructions(string(file), false))
	fmt.Printf("Total Instructions for task 2: %d\n", totalInstructions(string(file), true))

}
