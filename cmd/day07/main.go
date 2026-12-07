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
	dayInput = utils.ReadDayInput(7)

	partOne()
	partTwo()
}

func partOne() {
	coords := map[string]Coord{}
	instructions := map[string]string{}

	for _, line := range dayInput {
		// input: A is at 10606,13707
		split := strings.Split(line, " is ")
		location := split[0]
		instruction := split[1]

		if strings.HasPrefix(instruction, "at ") {
			coords[location] = parseCoord(instruction[3:])
		} else {
			instructions[location] = instruction
		}
	}

	const SHOVEL = "SHOVEL"

	for len(instructions) > 0 {
		_, found := coords[SHOVEL]
		if found {
			break
		}

		for location, inst := range instructions {

			if strings.Contains(inst, " from ") {
				//input: G is +0,-0 from H
				split := strings.Split(inst, " from ")
				coord, found := coords[split[1]]
				if !found {
					continue
				}
				delta := parseCoord(split[0])
				coords[location] = Coord{coord.x + delta.x, coord.y + delta.y}
			} else {
				//input: D is between E and B
				ls := inst[len("between "):]
				split := strings.Split(ls, " and ")
				coord1, found1 := coords[split[0]]
				coord2, found2 := coords[split[1]]
				if !found1 || !found2 {
					continue
				}
				coords[location] = getCoordsBetween(coord1, coord2)
			}
			delete(instructions, location)
			break
		}
	}

	fmt.Printf("PartOne: %d,%d\n", coords[SHOVEL].x, coords[SHOVEL].y)
}

func partTwo() {
	fmt.Printf("PartTwo: %d\n", 0)
}

type Coord struct {
	x, y int
}

// input: 12,34
func parseCoord(s string) Coord {
	c := strings.Split(s, ",")
	x, _ := strconv.ParseInt(c[0], 10, 32)
	y, _ := strconv.ParseInt(c[1], 10, 32)
	return Coord{int(x), int(y)}
}

func getCoordsBetween(c1, c2 Coord) Coord {
	var x, y int
	if c1.x > c2.x {
		x = (c1.x-c2.x)/2 + c2.x
	} else {
		x = (c2.x-c1.x)/2 + c1.x
	}
	if c1.y > c2.y {
		y = (c1.y-c2.y)/2 + c2.y
	} else {
		y = (c2.y-c1.y)/2 + c1.y
	}
	return Coord{x, y}
}
