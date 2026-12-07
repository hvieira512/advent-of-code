package main

import (
	"fmt"

	"github.com/hvieira512/aoc2024/cmd/utils"
)

func main() {
	grid := utils.Lines("cmd/day4/input.txt")
	at := func(r, c int) byte {
		if r < 0 || c < 0 || r >= len(grid) || c >= len(grid[r]) {
			return 0
		}
		return grid[r][c]
	}

	p1, p2 := 0, 0
	for r := range grid {
		for c := range grid[r] {
			for dr := -1; dr <= 1; dr++ {
				for dc := -1; dc <= 1; dc++ {
					word := ""
					for i := range 4 {
						word += string(at(r+dr*i, c+dc*i))
					}
					if word == "XMAS" {
						p1++
					}
				}
			}

			d1 := string([]byte{at(r-1, c-1), grid[r][c], at(r+1, c+1)})
			d2 := string([]byte{at(r-1, c+1), grid[r][c], at(r+1, c-1)})
			if (d1 == "MAS" || d1 == "SAM") && (d2 == "MAS" || d2 == "SAM") {
				p2++
			}
		}
	}

	fmt.Println("Part 1:", p1)
	fmt.Println("Part 2:", p2)
}
