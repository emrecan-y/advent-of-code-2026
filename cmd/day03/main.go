package main

import (
	"aoc2026/internal/utils"
	"fmt"
)

var (
	grid2d [][]rune
)

func main() {
	dayInput := utils.ReadDayInput(3)

	grid2d = make([][]rune, len(dayInput))
	for y, line := range dayInput {
		grid2d[y] = []rune(line)
	}

	partOne()
	partTwo()
}

func partOne() {
	squareCount := 0

	for y := 0; y < len(grid2d); y++ {
		for x := 0; x < len(grid2d[y]); x++ {
			if grid2d[y][x] != '#' {
				continue
			}
			for squareSize := 1; y+squareSize < len(grid2d) && x+squareSize < len(grid2d[y]); squareSize++ {
				if grid2d[y][x+squareSize] == '#' && grid2d[y+squareSize][x+squareSize] == '#' && grid2d[y+squareSize][x] == '#' {
					squareCount++
				}
			}
		}
	}
	fmt.Printf("PartOne: %d\n", squareCount)
}

func partTwo() {
	squareCount := 0

	for y := 0; y < len(grid2d); y++ {
		for x := 0; x < len(grid2d[y]); x++ {
			if grid2d[y][x] == '#' {
				squareCount += getRotatedCountByCoordinate(y, x)
			}
		}
	}
	fmt.Printf("PartTwo: %d\n", squareCount)
}

func getRotatedCountByCoordinate(y1, x1 int) int {
	squareCount := 0

	for y := 0; y+y1 < len(grid2d); y++ {
		for x := 1; x+x1 < len(grid2d[y]); x++ {

			//Point to the right of start
			y2 := y1 + y
			x2 := x1 + x
			if grid2d[y2][x2] != '#' {
				continue
			}

			//Point to the left/under of start
			y3 := y1 + x
			x3 := x1 - y
			if y3 >= len(grid2d) || x3 < 0 || grid2d[y3][x3] != '#' {
				continue
			}

			//Point mirroring starting point
			y4 := y2 + x
			x4 := x2 - y
			if y4 >= len(grid2d) || x4 < 0 || grid2d[y4][x4] != '#' {
				continue
			}

			//print(y1, x1, y2, x2, y3, x3, y4, x4)
			squareCount++
		}
	}
	return squareCount
}

func print(y1, x1, y2, x2, y3, x3, y4, x4 int) {
	for y := 0; y < len(grid2d); y++ {
		for x := 0; x < len(grid2d[y]); x++ {
			if y == y1 && x == x1 || y == y2 && x == x2 || y == y3 && x == x3 || y == y4 && x == x4 {
				fmt.Print("#")
			} else {
				fmt.Print(".")
			}
		}
		fmt.Println()
	}
	fmt.Println()
}
