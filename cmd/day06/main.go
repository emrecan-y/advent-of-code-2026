package main

import (
	"aoc2026/internal/utils"
	"fmt"
	"math"
	"strings"
)

var (
	conns map[string]map[string]struct{}
)

func main() {
	conns = make(map[string]map[string]struct{})

	// Parse input like this -> 5-7,6,2
	for _, line := range utils.ReadDayInput(6) {
		c := strings.Split(line, "-")
		cLeft := c[0]
		cRight := strings.SplitSeq(c[1], ",")

		_, found := conns[cLeft]
		if !found {
			conns[cLeft] = make(map[string]struct{})
		}

		for v := range cRight {
			conns[cLeft][v] = struct{}{}

			_, found := conns[v]
			if !found {
				conns[v] = make(map[string]struct{})
			}
			conns[v][cLeft] = struct{}{}

		}
	}

	partOne()
	partTwo()
}

func partOne() {
	var min string
	minCount := math.MaxInt
	for start := range conns {
		count := floodStepCount(start)
		if count < minCount {
			min = start
			minCount = count
		}
	}

	fmt.Printf("PartOne: %s\n", min)
}

func floodStepCount(start string) int {
	visited := make(map[string]struct{})

	next := []string{start}
	visited[start] = struct{}{}

	stepCount := 0
	for {
		nextNext := []string{}
		for _, n := range next {
			for c := range conns[n] {
				_, found := visited[c]
				if !found {
					nextNext = append(nextNext, c)
					visited[c] = struct{}{}
				}
			}
		}
		if len(nextNext) > 0 {
			stepCount++
			next = nextNext
		} else {
			break
		}
	}
	return stepCount
}

func partTwo() {
	fmt.Printf("PartTwo: %d\n", 0)
}

type Coord struct {
	x, y int
}
