package main

import (
	"fmt"

	"github.com/hvieira512/aoc2024/cmd/utils"
)

type point struct{ r, c int }

var dirs = []point{{-1, 0}, {0, 1}, {1, 0}, {0, -1}}

func main() {
	grid := utils.Lines("cmd/day12/input.txt")
	plant := func(p point) byte {
		if p.r < 0 || p.c < 0 || p.r >= len(grid) || p.c >= len(grid[0]) {
			return 0
		}
		return grid[p.r][p.c]
	}

	seen := map[point]bool{}
	p1, p2 := 0, 0
	for r, row := range grid {
		for c := range row {
			start := point{r, c}
			if seen[start] {
				continue
			}
			seen[start] = true

			area, perimeter, corners := 0, 0, 0
			for queue := []point{start}; len(queue) > 0; queue = queue[1:] {
				p := queue[0]
				area++
				for i, d := range dirs {
					n := point{p.r + d.r, p.c + d.c}
					e := dirs[(i+1)%4]
					same := plant(n) == row[c]
					sameE := plant(point{p.r + e.r, p.c + e.c}) == row[c]
					sameDiag := plant(point{n.r + e.r, n.c + e.c}) == row[c]
					if (!same && !sameE) || (same && sameE && !sameDiag) {
						corners++
					}
					if !same {
						perimeter++
					} else if !seen[n] {
						seen[n] = true
						queue = append(queue, n)
					}
				}
			}
			p1 += area * perimeter
			p2 += area * corners
		}
	}

	fmt.Println("Part 1:", p1)
	fmt.Println("Part 2:", p2)
}
