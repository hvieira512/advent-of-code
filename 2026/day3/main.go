package main

import (
	"fmt"

	"github.com/hvieira512/advent-of-code-2026/utils"
)

func main() {
	grid := utils.ReadLines("input.txt")

	fmt.Println("Part 1:", squares(grid, false))
	fmt.Println("Part 2:", squares(grid, true))
}

func squares(grid []string, rotated bool) int {
	tree := func(r, c int) bool {
		return r >= 0 && r < len(grid) && c >= 0 && c < len(grid[r]) && grid[r][c] == '#'
	}

	var trees [][2]int
	for r, row := range grid {
		for c := range row {
			if tree(r, c) {
				trees = append(trees, [2]int{r, c})
			}
		}
	}

	count := 0

	for i, a := range trees {
		for _, b := range trees[i+1:] {
			dr, dc := b[0]-a[0], b[1]-a[1]

			if !rotated {
				if dr == 0 && tree(a[0]+dc, a[1]) && tree(b[0]+dc, b[1]) {
					count++
				}
				continue
			}

			if tree(a[0]-dc, a[1]+dr) && tree(b[0]-dc, b[1]+dr) {
				count++
			}
			if tree(a[0]+dc, a[1]-dr) && tree(b[0]+dc, b[1]-dr) {
				count++
			}
		}
	}

	if rotated {
		return count / 4
	}

	return count
}
