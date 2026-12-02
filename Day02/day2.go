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

func main() {
	fmt.Println("AoC Day 2: Part 1")
	fileStrings := fileToString("./input.txt", false)

	//// Testcases
	//part1("roygbv") // 11
	//part1("vbgyor") // 30
	//part1("vvvvvv") // 35

	part1(fileStrings[0])
}

func part1(input string) {
	waypointOrder := "roygbv"
	currentDist := 0
	currentPos := "r"

	for _, target := range strings.Split(input, "") {
		delta := 0
		if target == currentPos {
			delta = 6
		} else {
			delta = strings.Index(waypointOrder, target) - strings.Index(waypointOrder, currentPos)
		}
		// wrapping
		if delta < 0 {
			delta = 6 + delta
		}
		currentDist += delta
		// fmt.Println(currentPos, "to", target, "delta:", delta, "current distance:", currentDist)
		currentPos = target
	}
	fmt.Println("part1 total distance:", currentDist, "\n")
}
