package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"sort"
	"strconv"
)

type kv struct {
	key   int
	value int
}

func main() {
	var input = getInput()
	var elements = mapElements(input)
	var result = totalValue(elements)
	fmt.Printf("The three most common elements are: %d, %d, and %d\n", elements[0].key, elements[1].key, elements[2].key)
	fmt.Printf("The multiple of these is: %d\n", result)
}

func getInput() []int {
	var input []int

	file, err := os.Open("input.txt")
	if err != nil {
		fmt.Println("Error fetching input:", err)
		return nil
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	scanner.Split(bufio.ScanWords)
	for scanner.Scan() {
		x, err := strconv.Atoi(scanner.Text())
		if err != nil {
			log.Fatal(err)
		}
		input = append(input, x)
	}

	if err = scanner.Err(); err != nil {
		log.Fatal(err)
	}

	return input

}

func mapElements(input []int) []kv {
	hash := make(map[int]int)

	for _, value := range input {
		hash[value]++
	}

	var sorted []kv
	for k, v := range hash {
		sorted = append(sorted, kv{k, v})
	}
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].value > sorted[j].value
	})

	return sorted

}

func totalValue(input []kv) int {
	total := 0
	for i := 0; i < 3; i++ {
		if total == 0 {
			total = input[i].key
		} else {
			total *= input[i].key
		}
	}
	return total
}
