package main

import (
	"fmt"

	"github.com/hvieira512/aoc2024/cmd/utils"
)

type point struct{ r, c int }

func main() {
	track := utils.Lines("cmd/day20/input.txt")

	var pos point
	for r, row := range track {
		for c := range row {
			if row[c] == 'S' {
				pos = point{r, c}
			}
		}
	}

	path := []point{pos}
	for track[pos.r][pos.c] != 'E' {
		for _, d := range []point{{1, 0}, {-1, 0}, {0, -1}, {0, 1}} {
			n := point{pos.r + d.r, pos.c + d.c}
			if track[n.r][n.c] != '#' && (len(path) < 2 || n != path[len(path)-2]) {
				pos = n
				break
			}
		}
		path = append(path, pos)
	}

	fmt.Println("Part 1:", cheats(path, 2, 100))
	fmt.Println("Part 2:", cheats(path, 20, 100))
}

func cheats(path []point, length, save int) int {
	count := 0
	for i, a := range path {
		for j := i + save; j < len(path); j++ {
			b := path[j]
			dist := max(a.r-b.r, b.r-a.r) + max(a.c-b.c, b.c-a.c)
			if dist <= length && j-i-dist >= save {
				count++
			}
		}
	}
	return count
}
