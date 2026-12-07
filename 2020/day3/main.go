package main

import (
	"fmt"

	"github.com/hvieira512/advent-of-code-2020/utils"
)

func main() {
	grid := utils.ReadLines("input.txt")

	product := 1
	for _, slope := range [][2]int{{1, 1}, {3, 1}, {5, 1}, {7, 1}, {1, 2}} {
		product *= trees(grid, slope[0], slope[1])
	}

	fmt.Println("Part 1:", trees(grid, 3, 1))
	fmt.Println("Part 2:", product)
}

func trees(grid []string, right, down int) int {
	count := 0
	for x, y := 0, 0; y < len(grid); x, y = x+right, y+down {
		if grid[y][x%len(grid[y])] == '#' {
			count++
		}
	}
	return count
}
