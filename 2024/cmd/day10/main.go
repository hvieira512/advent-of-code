package main

import (
	"fmt"

	"github.com/hvieira512/aoc2024/cmd/utils"
)

type point struct{ r, c int }

func main() {
	grid := utils.Lines("cmd/day10/input.txt")

	p1, p2 := 0, 0
	for r, row := range grid {
		for c := range row {
			if row[c] == '0' {
				ends := map[point]int{}
				trails(grid, point{r, c}, ends)
				p1 += len(ends)
				for _, n := range ends {
					p2 += n
				}
			}
		}
	}

	fmt.Println("Part 1:", p1)
	fmt.Println("Part 2:", p2)
}

func trails(grid []string, p point, ends map[point]int) {
	h := grid[p.r][p.c]
	if h == '9' {
		ends[p]++
		return
	}
	for _, d := range []point{{-1, 0}, {1, 0}, {0, -1}, {0, 1}} {
		n := point{p.r + d.r, p.c + d.c}
		if n.r >= 0 && n.c >= 0 && n.r < len(grid) && n.c < len(grid[0]) && grid[n.r][n.c] == h+1 {
			trails(grid, n, ends)
		}
	}
}
