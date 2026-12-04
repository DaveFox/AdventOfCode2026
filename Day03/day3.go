package main

import (
	"fmt"
	"io"
	"os"
	"strings"
)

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

func buildGrid(lines []string) [][]string {
	size := len(lines)
	grid := make([][]string, size)
	for g := range grid {
		grid[g] = make([]string, size)
	}
	for i, line := range lines {
		chars := strings.Split(line, "")
		for j, char := range chars {
			grid[i][j] = char
		}
	}
	return grid
}

func printGrid(grid [][]string) {
	for _, row := range grid {
		fmt.Println(row)
	}
	fmt.Println(" ")
}

func main() {
	filetoStrings := fileToString("./input.txt", true)

	//Testcases
	//test1 := "#...#\n.....\n.....\n.....\n#...#"
	//test2 := ".#..#\n.....\n.....\n.#..#\n....."
	//test3 := "#.###\n.##.#\n##.##\n.#.#.\n.##.#"
	//test4 := "#..#\n.##.\n.##.\n#..#"
	//test5 := "#.#.#\n.....\n#.#.#\n.....\n#.#.#"
	//test6 := "#####\n#####\n#####\n#####\n#####"
	//part1(strings.Split(test1, "\n")) // -> 1
	//part1(strings.Split(test2, "\n")) // -> 1
	//part1(strings.Split(test3, "\n")) // -> 1
	//part1(strings.Split(test4, "\n")) // -> 2
	//part1(strings.Split(test5, "\n")) // -> 5
	//part1(strings.Split(test6, "\n")) // -> 30

	part1(filetoStrings)
}

func part1(input []string) {
	// grid := buildGrid(input)
	//printGrid(grid)
	boxCount := 0
	for rowIndex, row := range input {
		treeIndex := strings.Index(row, "#")
		if treeIndex == -1 {
			continue
		}

		for i := 0; i < strings.Count(row, "#"); i++ {
			indexToCut := indexOfNth(row, i)
			stringAfterCurrent := row[indexToCut+1:]
			loopCount := strings.Count(stringAfterCurrent, "#")
			for j := 0; j < loopCount; j++ {
				between, _, _ := strings.Cut(stringAfterCurrent, "#")
				dist := len(between)
				nextIndex := strings.Index(stringAfterCurrent, "#")
				if searchForBoxFromPos(input, indexToCut, row[:indexToCut], stringAfterCurrent, dist, rowIndex) {
					boxCount++
				}
				stringAfterCurrent = stringAfterCurrent[:nextIndex] + "." + stringAfterCurrent[nextIndex+1:]
			}
		}
	}
	fmt.Println("Boxes found: ", boxCount)
	fmt.Println("")
}

func indexOfNth(stringToCheck string, nth int) int {
	for i := 0; i < nth; i++ {
		index := strings.Index(stringToCheck, "#")
		stringToCheck = stringToCheck[:index] + "." + stringToCheck[index+1:]
	}
	return strings.Index(stringToCheck, "#")
}

func searchForBoxFromPos(input []string, firstTreeIndex int, before string, after string, dist int, inputRowIndex int) bool {
	if strings.Contains(after, "#") {
		//fmt.Println("Found # -> # in row", before)
		//fmt.Println("Distance: ", dist)
		if len(input)-1 >= inputRowIndex+dist+1 {
			targetRow := input[inputRowIndex+dist+1]
			if targetRow[firstTreeIndex] == '#' {
				//fmt.Println("Found # v # in col")
				if targetRow[firstTreeIndex+dist+1] == '#' {
					//fmt.Println("Found # -> # in target row", targetRow)
					return true
				}
			}
		}
	}
	return false
}
