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
	fmt.Printf("The elements are: %v\n", elements)
	var highresult = htotalValue(elements)
	var lowresult = ltotalValue(elements)
	fmt.Printf("The three most common elements are: %d, %d, and %d\n", elements[0].key, elements[1].key, elements[2].key)
	fmt.Printf("The multiple of these is: %d\n", highresult)
	fmt.Printf("The three least common elements are: %d, %d, and %d\n", elements[len(elements)-1].key, elements[len(elements)-2].key, elements[len(elements)-3].key)
	fmt.Printf("The multiple of these is: %d\n", lowresult)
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

func htotalValue(input []kv) int {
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

func ltotalValue(input []kv) int {
	total := 0
	lenght := len(input)
	for i := 0; i < 3; i++ {
		if total == 0 {
			total = input[lenght-(i+1)].key
		} else {
			total *= input[lenght-(i+1)].key
		}
	}
	return total
}
