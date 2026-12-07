package main

import (
	"fmt"
	"strconv"

	"adventofcode/utils"
)

func isDigit(c byte) bool {
	return c >= '0' && c <= '9'
}

func main() {
	grid := utils.ReadLines("input.txt")
	gears := map[[2]int][]int{}
	part1, part2 := 0, 0

	for r, row := range grid {
		for c := 0; c < len(row); c++ {
			if !isDigit(row[c]) {
				continue
			}

			end := c
			for end < len(row) && isDigit(row[end]) {
				end++
			}
			n, _ := strconv.Atoi(row[c:end])

			symbol := false
			for i := max(r-1, 0); i <= min(r+1, len(grid)-1); i++ {
				for j := max(c-1, 0); j <= min(end, len(grid[i])-1); j++ {
					if ch := grid[i][j]; ch != '.' && !isDigit(ch) {
						symbol = true
						if ch == '*' {
							gears[[2]int{i, j}] = append(gears[[2]int{i, j}], n)
						}
					}
				}
			}
			if symbol {
				part1 += n
			}

			c = end
		}
	}

	for _, nums := range gears {
		if len(nums) == 2 {
			part2 += nums[0] * nums[1]
		}
	}

	fmt.Println("Part 1:", part1)
	fmt.Println("Part 2:", part2)
}
