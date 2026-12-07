package main

import (
	"fmt"
	"strings"

	"github.com/hvieira512/advent-of-code-2020/utils"
)

func main() {
	grid := utils.ReadLines("input.txt")

	fmt.Println("Part 1:", solve(grid, 4, false))
	fmt.Println("Part 2:", solve(grid, 5, true))
}

func solve(grid []string, tolerance int, far bool) int {
	for {
		next, changed := make([]string, len(grid)), false

		for r, row := range grid {
			line := []byte(row)
			for c := range line {
				switch n := occupied(grid, r, c, far); {
				case line[c] == 'L' && n == 0:
					line[c] = '#'
				case line[c] == '#' && n >= tolerance:
					line[c] = 'L'
				}
			}
			next[r] = string(line)
			changed = changed || next[r] != row
		}

		if !changed {
			return strings.Count(strings.Join(grid, ""), "#")
		}
		grid = next
	}
}

func occupied(grid []string, row, col int, far bool) int {
	count := 0
	for dr := -1; dr <= 1; dr++ {
		for dc := -1; dc <= 1; dc++ {
			if dr == 0 && dc == 0 {
				continue
			}
			r, c := row+dr, col+dc
			for far && inside(grid, r, c) && grid[r][c] == '.' {
				r, c = r+dr, c+dc
			}
			if inside(grid, r, c) && grid[r][c] == '#' {
				count++
			}
		}
	}
	return count
}

func inside(grid []string, r, c int) bool {
	return r >= 0 && r < len(grid) && c >= 0 && c < len(grid[r])
}
