package main

import (
	"fmt"

	"github.com/hvieira512/aoc2025/cmd/utils"
)

func main() {
	var grid [][]byte
	for _, line := range utils.ReadLines("cmd/day4/input.txt") {
		grid = append(grid, []byte(line))
	}

	part1 := remove(grid)
	part2 := part1
	for n := remove(grid); n > 0; n = remove(grid) {
		part2 += n
	}

	fmt.Println("Part 1:", part1)
	fmt.Println("Part 2:", part2)
}

func remove(grid [][]byte) int {
	var cells [][2]int

	for x := range grid {
		for y := range grid[x] {
			if grid[x][y] != '@' {
				continue
			}

			adjacent := -1
			for nx := max(x-1, 0); nx <= min(x+1, len(grid)-1); nx++ {
				for ny := max(y-1, 0); ny <= min(y+1, len(grid[nx])-1); ny++ {
					if grid[nx][ny] == '@' {
						adjacent++
					}
				}
			}

			if adjacent < 4 {
				cells = append(cells, [2]int{x, y})
			}
		}
	}

	for _, c := range cells {
		grid[c[0]][c[1]] = '.'
	}

	return len(cells)
}
