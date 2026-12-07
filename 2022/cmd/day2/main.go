package main

import (
	"fmt"

	"github.com/hvieira512/aoc2022/cmd/utils"
)

func main() {
	part1, part2 := 0, 0

	for _, line := range utils.ReadLines("cmd/day2/input.txt") {
		opponent, second := int(line[0]-'A'), int(line[2]-'X')

		part1 += second + 1 + 3*((second-opponent+4)%3)
		part2 += (opponent+second+2)%3 + 1 + 3*second
	}

	fmt.Println("Part 1:", part1)
	fmt.Println("Part 2:", part2)
}
