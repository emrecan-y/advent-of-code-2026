package main

import (
	"aoc2026/internal/utils"
	"fmt"
)

var (
	dayInput []string
)

func main() {
	dayInput = utils.ReadDayInput(0)
	for _, line := range dayInput {
		fmt.Println(line)
	}

	partOne()
	partTwo()
}

func partOne() {
	fmt.Printf("PartOne: %d\n", 0)
}

func partTwo() {
	fmt.Printf("PartTwo: %d\n", 0)
}
