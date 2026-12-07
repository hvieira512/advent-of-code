package main

import (
	"fmt"
	"strconv"

	"github.com/hvieira512/aoc2025/cmd/utils"
)

func main() {
	dial, part1, part2 := 50, 0, 0

	for _, row := range utils.ReadLines("cmd/day1/input.txt") {
		n, _ := strconv.Atoi(row[1:])
		step := 1
		if row[0] == 'L' {
			step = -1
		}

		part2 += n / 100
		for range n % 100 {
			if dial = (dial + step + 100) % 100; dial == 0 {
				part2++
			}
		}
		if dial == 0 {
			part1++
		}
	}

	fmt.Println("Part 1:", part1)
	fmt.Println("Part 2:", part2)
}
