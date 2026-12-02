package main

import (
	"aoc2026/internal/utils"
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strconv"
)

var (
	dayInput []string
)

func main() {
	dayInput = utils.ReadDayInput(1)

	partOne()
	partTwo()
}

func partOne() {
	var m = make(map[int]int)
	for _, line := range dayInput {
		num, _ := strconv.ParseInt(line, 10, 32)
		m[int(num)]++
	}

	keys := slices.SortedFunc(maps.Keys(m), func(a, b int) int {
		return cmp.Compare(m[b], m[a]) // descending
	})

	var res = 1
	for i := range 3 {
		res *= keys[i]
	}

	fmt.Printf("PartOne: %d\n", res)
}

func partTwo() {
	var m = make(map[int]int)
	for _, line := range dayInput {
		num, _ := strconv.ParseInt(line, 10, 32)
		m[int(num)]++
	}

	keys := slices.SortedFunc(maps.Keys(m), func(a, b int) int {
		return cmp.Compare(m[a], m[b]) // ascending
	})

	var res = 1
	for i := range 3 {
		res *= keys[i]
	}

	fmt.Printf("PartTwo: %d\n", res)
}
