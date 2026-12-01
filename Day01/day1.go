package main

import (
	"fmt"
	"io"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
)

func main() {
	fmt.Println("AoC Day 1: Part 1")
	fileStrings := fileToString("./index.txt", true)

	//// Testcases
	//part1(fileStrings) // [76, 57, 43] -> 186276

	part1(fileStrings)
}

func fileToString(input string, split bool) []string {
	file, err := os.Open(input)
	if err != nil {
		panic(err)
	}

	builder := new(strings.Builder)
	io.Copy(builder, file)
	fullString := builder.String()
	if split {
		return strings.Split(fullString, "\n") // \r\n
	}
	return []string{fullString}
}

func part1(input []string) {
	// map counts
	counts := map[int]int{}
	for i := 0; i < len(input); i++ {
		candidate, _ := strconv.Atoi(input[i])
		counts[candidate]++
	}

	highToLow := slices.Sorted(maps.Values(counts))
	slices.Reverse(highToLow)

	// find most common 3
	topNums := []int{}
	for i := 0; i < 3; i++ {
		for k, val := range counts {
			if val == highToLow[i] && !slices.Contains(topNums, k) {
				// fmt.Println("top is", k)
				topNums = append(topNums, k)
			}
		}
	}
	fmt.Println(topNums)

	// multiply and return
	total := 1
	for i := 0; i < len(topNums); i++ {
		total *= topNums[i]
	}
	fmt.Println("Final value:", total)
}
