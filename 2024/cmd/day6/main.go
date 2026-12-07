package main

import (
	"fmt"
	"strings"

	"github.com/hvieira512/aoc2024/cmd/utils"
)

type point struct{ r, c int }

var dirs = []point{{-1, 0}, {0, 1}, {1, 0}, {0, -1}}

func main() {
	grid := utils.Lines("cmd/day6/input.txt")
	var start point
	for r, row := range grid {
		if c := strings.IndexByte(row, '^'); c >= 0 {
			start = point{r, c}
		}
	}

	path, _ := walk(grid, start, point{-1, -1})
	loops := 0
	for p := range path {
		if p != start {
			if _, loop := walk(grid, start, p); loop {
				loops++
			}
		}
	}

	fmt.Println("Part 1:", len(path))
	fmt.Println("Part 2:", loops)
}

func walk(grid []string, pos, block point) (map[point]bool, bool) {
	type state struct {
		pos point
		dir int
	}
	seen := map[state]bool{}
	path := map[point]bool{}
	dir := 0
	for {
		if seen[state{pos, dir}] {
			return path, true
		}
		seen[state{pos, dir}] = true
		path[pos] = true

		next := point{pos.r + dirs[dir].r, pos.c + dirs[dir].c}
		if next.r < 0 || next.c < 0 || next.r >= len(grid) || next.c >= len(grid[0]) {
			return path, false
		}
		if grid[next.r][next.c] == '#' || next == block {
			dir = (dir + 1) % 4
		} else {
			pos = next
		}
	}
}
