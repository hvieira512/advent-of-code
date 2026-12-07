package main

import (
	"fmt"

	"github.com/hvieira512/aoc2024/cmd/utils"
)

type point struct{ r, c int }

func main() {
	grid := utils.Lines("cmd/day8/input.txt")
	antennas := map[byte][]point{}
	for r, row := range grid {
		for c := range row {
			if row[c] != '.' {
				antennas[row[c]] = append(antennas[row[c]], point{r, c})
			}
		}
	}
	in := func(p point) bool { return p.r >= 0 && p.c >= 0 && p.r < len(grid) && p.c < len(grid[0]) }

	p1, p2 := map[point]bool{}, map[point]bool{}
	for _, ps := range antennas {
		for _, a := range ps {
			for _, b := range ps {
				if a == b {
					continue
				}
				d := point{b.r - a.r, b.c - a.c}
				if p := (point{a.r - d.r, a.c - d.c}); in(p) {
					p1[p] = true
				}
				for p := a; in(p); p = (point{p.r + d.r, p.c + d.c}) {
					p2[p] = true
				}
			}
		}
	}

	fmt.Println("Part 1:", len(p1))
	fmt.Println("Part 2:", len(p2))
}
