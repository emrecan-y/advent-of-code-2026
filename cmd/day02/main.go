package main

import (
	"aoc2026/internal/utils"
	"fmt"
)

var (
	dayInput []string
)

func main() {
	dayInput = utils.ReadDayInput(2)

	partOne()
	partTwo()
}

func partOne() {
	program := []rune(dayInput[0])
	distance := 0
	for i := -1; i < len(program)-1; i++ {
		if i == -1 {
			distance += getColorDistance('r', program[i+1])
		} else {
			distance += getColorDistance(program[i], program[i+1])

		}
	}

	fmt.Printf("PartOne: %d\n", distance)
}

func partTwo() {
	var m = make(map[rune]int)
	program := []rune(dayInput[0])
	for _, v := range program {
		m[v]++

	}

	distance := 0
	current := 'r'
	for len(m) > 0 {
		var highest rune
		highestDist := 0
		for k := range m {
			dist := getColorDistance(current, k)
			if dist > highestDist {
				highest = k
				highestDist = dist
			}
		}

		distance += highestDist
		current = highest
		m[highest]--
		if m[highest] == 0 {
			delete(m, highest)
		}
	}

	fmt.Printf("PartTwo: %d\n", distance)
}

func getColorDistance(current rune, next rune) int {
	colors := "roygbv"
	iC, iN := 0, 0
	for i, v := range colors {
		if v == current {
			iC = i
		}
		if v == next {
			iN = i
		}
	}

	if iC < iN {
		return iN - iC
	} else {
		return (len(colors) - iC) + (iN)
	}
}
