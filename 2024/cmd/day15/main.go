package main

import (
	"fmt"
	"os"
	"strings"
)

type point struct{ r, c int }

func (p point) add(d point) point { return point{p.r + d.r, p.c + d.c} }

var dirs = map[rune]point{'^': {-1, 0}, '>': {0, 1}, 'v': {1, 0}, '<': {0, -1}}

func main() {
	data, _ := os.ReadFile("cmd/day15/input.txt")
	grid, moves, _ := strings.Cut(string(data), "\n\n")

	cells := map[point]byte{}
	var robot point
	for r, row := range strings.Split(grid, "\n") {
		for c := range row {
			switch row[c] {
			case '@':
				robot = point{r, c}
			case '#', 'O':
				cells[point{r, c}] = row[c]
			}
		}
	}

	for _, m := range strings.ReplaceAll(moves, "\n", "") {
		d := dirs[m]
		free := robot.add(d)
		for cells[free] == 'O' {
			free = free.add(d)
		}
		if cells[free] == '#' {
			continue
		}
		robot = robot.add(d)
		if cells[robot] == 'O' {
			delete(cells, robot)
			cells[free] = 'O'
		}
	}

	sum := 0
	for p, v := range cells {
		if v == 'O' {
			sum += 100*p.r + p.c
		}
	}

	fmt.Println("Part 1:", sum)
}
