package main

import (
	"aoc2026/internal/utils"
	"fmt"
	"strings"
)

var (
	dayInput []string
	colors   []rune = []rune{'r', 'o', 'y', 'g', 'b', 'v'}
)

func main() {
	dayInput = utils.ReadDayInput(4)

	partOne()
	partTwo()
}

func partOne() {
	count := 0
	for _, line := range dayInput {
		bfs := []string{line[0:1]}
		bfsPointer := 0
		for len(bfs) > bfsPointer {
			instruction := bfs[bfsPointer]

			if strings.Contains(instruction, "?") {
				for _, c := range colors {
					bfs = append(bfs, strings.Replace(instruction, "?", string(c), 1))
				}
			} else if isValidInstruction(instruction, line) {
				count += len(instruction)
				break
			} else {
				bfs = append(bfs, instruction+line[len(instruction):len(instruction)+1])
			}

			bfsPointer++
		}
	}
	fmt.Printf("PartOne: %d\n", count)
}

func isValidInstruction(instruction, barcode string) bool {
	multiplier := len(barcode) / len(instruction)
	remainder := len(barcode) % len(instruction)
	if remainder != 0 {
		multiplier++
	}

	instructions := []rune(strings.Repeat(instruction, multiplier))

	for i, b := range barcode {
		if b != '?' && b != instructions[i] {
			return false
		}
	}
	return true
}

func partTwo() {
	barcode := []rune(strings.Join(dayInput, ""))
	for i := range barcode {

		inst := make([]rune, i+1)
		copy(inst, barcode[0:i+1])

		if isValidInstruction2(inst, barcode) {
			fmt.Printf("PartTwo: %v\n", i+1)
			break
		}
	}
}

func isValidInstruction2(inst, barcode []rune) bool {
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
