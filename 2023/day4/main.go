package main

import (
	"fmt"
	"slices"
	"strings"

	"adventofcode/utils"
)

func main() {
	lines := utils.ReadLines("input.txt")
	copies := make([]int, len(lines))
	part1, part2 := 0, 0

	for i, line := range lines {
		_, numbers, _ := strings.Cut(line, ":")
		left, right, _ := strings.Cut(numbers, "|")
		winning := strings.Fields(left)

		matches := 0
		for _, n := range strings.Fields(right) {
			if slices.Contains(winning, n) {
				matches++
			}
		}

		part1 += 1 << matches >> 1
		copies[i]++
		for j := i + 1; j <= i+matches; j++ {
			copies[j] += copies[i]
		}
		part2 += copies[i]
	}

	fmt.Println("Part 1:", part1)
	fmt.Println("Part 2:", part2)
}
