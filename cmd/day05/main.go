package main

import (
	"aoc2026/internal/utils"
	"fmt"
	"strconv"
	"strings"
)

var (
	dayInput []string
)

func main() {
	dayInput = utils.ReadDayInput(5)

	partOne()
	partTwo()
}

func partOne() {
	s := strings.ReplaceAll(dayInput[0], "[", "")
	s = strings.ReplaceAll(s, "]", "")
	btns := strings.Split(s, " ")

	set := make(map[int]struct{})

	for i := range btns {
		for k := range btns {
			for j := range btns {
				int1 := pressBtn(btns[i], 0)
				int2 := pressBtn(btns[k], int1)
				int3 := pressBtn(btns[j], int2)
				set[int1] = struct{}{}
				set[int2] = struct{}{}
				set[int3] = struct{}{}
			}
		}
	}

	sum := 0
	for n := range set {
		sum += n
	}
	fmt.Printf("PartOne: %d\n", sum)
}

func partTwo() {
	s := strings.ReplaceAll(dayInput[0], "[", "")
	s = strings.ReplaceAll(s, "]", "")
	btns := strings.Split(s, " ")

	set := make(map[int]struct{})

	stack := []int{0}
	stackPointer := 0

	for len(stack) > stackPointer {
		display := stack[stackPointer]

		for _, btn := range btns {
			val := pressBtn(btn, display)
			if val > 9999 {
				continue
			}
			_, found := set[val]
			if !found {
				set[val] = struct{}{}
				stack = append(stack, val)
			}
		}
		stackPointer++
	}

	sum := 0
	for n := range set {
		sum += n
	}
	fmt.Printf("PartTwo: %d\n", sum)
}

func pressBtn(btnVal string, display int) int {
	if strings.Contains(btnVal, "*") {
		n, _ := strconv.ParseInt(btnVal[1:], 10, 32)
		display *= int(n)
	} else if strings.Contains(btnVal, "/") {
		n, _ := strconv.ParseInt(btnVal[1:], 10, 32)
		display /= int(n)
	} else if strings.Contains(btnVal, "->") {
		ns := strings.Split(btnVal, "->")
		n, _ := strconv.ParseInt(strings.ReplaceAll(fmt.Sprintf("%d", display), ns[0], ns[1]), 10, 32)
		display = int(n)
	} else if btnVal == "oct" {
		oct := strconv.FormatInt(int64(display), 8)
		n, _ := strconv.ParseInt(oct, 10, 32)
		display = int(n)
	} else if btnVal == "bksp" {
		display /= 10
	} else { //number input
		n, _ := strconv.ParseInt(btnVal, 10, 32)
		display = display*10 + int(n)
	}
	return display
}
