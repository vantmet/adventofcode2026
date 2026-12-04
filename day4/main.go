package main

import "fmt"

func minInstructions(barcode string) int {
	var minInLen int
	colourmap := make(map[rune]int)
	/*colourmap["r"] = 0
	colourmap["o"] = 0
	colourmap["y"] = 0
	colourmap["g"] = 0
	colourmap["b"] = 0
	colourmap["v"] = 0
	colourmap["?"] = 0*/

	for _, r := range barcode {
		colourmap[r]++
	}

	if len(colourmap) == 1 {
		minInLen = 1
	}

	return minInLen
}

func totalInstructions(input string) int {
	return 0
}

func main() {
	fmt.Println("vim-go")
}
