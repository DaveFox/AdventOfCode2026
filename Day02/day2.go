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

	fmt.Println("AoC Day 2: Part 2")
	//part2("rybryb")             // -> rrbbyy -> 32
	//part2("vrvbvg")             // -> rvvvbg -> 33
	//part2("vrovo")              // -> rvvoo -> 25
	//part2("groovyyoyo")         // -> rvgyyyoooo -> 55
	//part2("roygbvroygbvroygbv") // ->> 103
	part2(fileStrings[0])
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
		//fmt.Println(currentPos, "to", target, "delta:", delta, "current distance:", currentDist)
		currentPos = target
	}
	fmt.Println("Total distance:", currentDist, "\n")
}

func part2(input string) {
	//order input
	fmt.Println(input)
	ordered := []string{""}
	input, ordered = dealWith(input, ordered, 'r')
	input, ordered = dealWith(input, ordered, 'v')
	input, ordered = dealWith(input, ordered, 'b')
	input, ordered = dealWith(input, ordered, 'g')
	input, ordered = dealWith(input, ordered, 'y')
	input, ordered = dealWith(input, ordered, 'o')
	fmt.Println(ordered)
	part1(strings.Join(ordered, ""))
}

func dealWith(input string, ordered []string, waypoint rune) (string, []string) {
	for len(input) > 0 {
		waypointIndex := strings.IndexRune(input, waypoint)
		if waypointIndex != -1 {
			ordered = append(ordered, string(waypoint))
			before := input[:waypointIndex]
			after := input[waypointIndex+1:]
			input = before + after
		} else {
			break
		}
	}
	return input, ordered
}
