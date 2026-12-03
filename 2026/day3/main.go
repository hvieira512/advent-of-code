package main

import (
	"fmt"

	"github.com/hvieira512/advent-of-code-2026/utils"
)

type Point struct {
	x, y int
}

func main() {
	grid := utils.ReadLines("input.txt")
	trees := parseTrees(grid)

	fmt.Println("Part 1:", countSquares(grid, trees, false))
	fmt.Println("Part 2:", countSquares(grid, trees, true))
}

func parseTrees(grid []string) []Point {
	var trees []Point

	for r, row := range grid {
		for c := range row {
			if row[c] == '#' {
				trees = append(trees, Point{r, c})
			}
		}
	}

	return trees
}

func countSquares(grid []string, trees []Point, rotated bool) int {
	count := 0

	for i, a := range trees {
		for _, b := range trees[i+1:] {
			dx, dy := b.x-a.x, b.y-a.y

			if !rotated {
				if dy > 0 && dx == 0 &&
					hasTree(grid, Point{a.x + dy, a.y}) &&
					hasTree(grid, Point{b.x + dy, b.y}) {
					count++
				}
				continue
			}

			// Rotate 90 degrees clockwise
			if hasTree(grid, Point{a.x - dy, a.y + dx}) &&
				hasTree(grid, Point{b.x - dy, b.y + dx}) {
				count++
			}

			// Rotate 90 degrees counterclockwise
			if hasTree(grid, Point{a.x + dy, a.y - dx}) &&
				hasTree(grid, Point{b.x + dy, b.y - dx}) {
				count++
			}
		}
	}

	if rotated {
		return count / 4
	}

	return count
}

func hasTree(grid []string, p Point) bool {
	return p.x >= 0 && p.x < len(grid) &&
		p.y >= 0 && p.y < len(grid[p.x]) &&
		grid[p.x][p.y] == '#'
}
