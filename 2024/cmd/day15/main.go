package main

import (
	"fmt"
	"os"
	"strings"
)

type point struct{ r, c int }

var dirs = map[rune]point{'^': {-1, 0}, '>': {0, 1}, 'v': {1, 0}, '<': {0, -1}}

func main() {
	data, _ := os.ReadFile("cmd/day15/input.txt")
	grid, moves, _ := strings.Cut(string(data), "\n\n")
	moves = strings.ReplaceAll(moves, "\n", "")
	wide := strings.NewReplacer("#", "##", "O", "[]", ".", "..", "@", "@.").Replace(grid)

	fmt.Println("Part 1:", solve(grid, moves))
	fmt.Println("Part 2:", solve(wide, moves))
}

func solve(text, moves string) int {
	var grid [][]byte
	var robot point
	for r, row := range strings.Split(strings.TrimSpace(text), "\n") {
		if c := strings.IndexByte(row, '@'); c >= 0 {
			robot = point{r, c}
		}
		grid = append(grid, []byte(row))
	}

	for _, m := range moves {
		if push(grid, robot, dirs[m]) {
			robot = point{robot.r + dirs[m].r, robot.c + dirs[m].c}
		}
	}

	sum := 0
	for r, row := range grid {
		for c, v := range row {
			if v == 'O' || v == '[' {
				sum += 100*r + c
			}
		}
	}
	return sum
}

func push(grid [][]byte, robot, d point) bool {
	queue := []point{robot}
	seen := map[point]bool{robot: true}
	for i := 0; i < len(queue); i++ {
		n := point{queue[i].r + d.r, queue[i].c + d.c}
		next := []point{n}
		switch grid[n.r][n.c] {
		case '#':
			return false
		case '.':
			continue
		case '[':
			next = append(next, point{n.r, n.c + 1})
		case ']':
			next = append(next, point{n.r, n.c - 1})
		}
		for _, p := range next {
			if !seen[p] {
				seen[p] = true
				queue = append(queue, p)
			}
		}
	}

	for i := len(queue) - 1; i >= 0; i-- {
		p := queue[i]
		grid[p.r+d.r][p.c+d.c], grid[p.r][p.c] = grid[p.r][p.c], '.'
	}
	return true
}
