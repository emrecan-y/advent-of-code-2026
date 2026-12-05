package main

import (
	"aoc2026/internal/utils"
	"fmt"
	"strings"
)

var (
	dayInput []string
)

func main() {
	dayInput = utils.ReadDayInput(4)

	partOne()
	partTwo()
}

func partOne() {
	count := 0

	for _, line := range dayInput {
		barcode := []rune(line)
		for i := range barcode {

			inst := make([]rune, i+1)
			copy(inst, barcode[0:i+1])

			if isValidInstruction(inst, barcode) {
				count += i + 1
				break
			}
		}
	}

	fmt.Printf("PartOne: %v\n", count)
}

func partTwo() {
	barcode := []rune(strings.Join(dayInput, ""))
	for i := range barcode {

		inst := make([]rune, i+1)
		copy(inst, barcode[0:i+1])

		if isValidInstruction(inst, barcode) {
			fmt.Printf("PartTwo: %v\n", i+1)
			break
		}
	}
}

func isValidInstruction(inst, barcode []rune) bool {
	for mutli := 1; len(barcode) > len(inst)*mutli; mutli++ {
		for l, v := range inst {
			if len(inst)*mutli+l >= len(barcode) {
				break
			}

			if v == '?' {
				inst[l] = barcode[len(inst)*mutli+l]
			} else if barcode[len(inst)*mutli+l] != '?' && v != barcode[len(inst)*mutli+l] {
				return false
			}
		}
	}
	return true
}
