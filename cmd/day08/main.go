package main

import (
	"aoc2026/internal/utils"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

var (
	seed     string
	pwStart  int64
	pwLength int64
)

func main() {
	dayInput := utils.ReadDayInput(8)
	seed, _ = strings.CutPrefix(dayInput[0], "Seed: ")

	s1, _ := strings.CutPrefix(dayInput[1], "Password start: ")
	pwStart, _ = strconv.ParseInt(s1, 10, 32)

	s2, _ := strings.CutPrefix(dayInput[2], "Password length: ")
	pwLength, _ = strconv.ParseInt(s2, 10, 32)

	partOne()
	partTwo()
}

func partOne() {
	hash := seed

	index := 0
	copyLength := 1

	for int64(len(hash)) < pwStart+pwLength {
		sub := []rune(hash[index : index+copyLength])

		var reversedSub strings.Builder
		for _, s := range slices.Backward(sub) {
			reversedSub.WriteString(string(s))
		}

		hash += reversedSub.String()
		index++
		copyLength++
	}

	fmt.Printf("PartOne: %s\n", hash[pwStart-1:pwStart-1+pwLength])
}

func partTwo() {
	fmt.Printf("PartTwo: %d\n", 0)
}
