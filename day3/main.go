package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

type point struct {
	x int
	y int
}

type Tree struct {
	id       int
	position point
}

func main() {
	s := ReadInput("input.txt")
	c := countSquares(s)
	fmt.Printf("There are %d squares.\n", c)
}

func ReadInput(filename string) string {
	file, err := os.ReadFile(filename)
	if err != nil {
		log.Fatal("No input")
	}

	return string(file)

}

func countSquares(input string) int {
	var grid [][]byte = StringToArray(input)
	var gridMaxX int = len(grid)
	var gridMaxY int = len(grid[0])
	var squareCount int = 0

	for x := 0; x < gridMaxX; x++ {
		for y := 0; y < gridMaxY; y++ {
			if grid[x][y] == '#' {
				for stepsize := 1; stepsize+x < gridMaxX; stepsize++ {
					if stepsize+y < gridMaxY {
						if grid[x+stepsize][y] == '#' &&
							grid[x][y+stepsize] == '#' &&
							grid[x+stepsize][y+stepsize] == '#' {
							squareCount++
						}
					}
				}
			}
		}
	}
	return squareCount
}

func IsTree(coord point, gridMaxX int, gridMaxY int, grid [][]byte) bool {
	var result = false

	if coord.x <= gridMaxX && coord.y <= gridMaxY {
		if grid[coord.x][coord.y] == '#' {
			result = true
		}

	}
	return result

}

func StringToArray(input string) [][]byte {
	var grid [][]byte

	for line := range strings.Lines(input) {
		line = strings.TrimSpace(line)
		if len(line) == 0 {
			continue
		}
		grid = append(grid, []byte(line))
	}
	return grid
}
