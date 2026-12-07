package main

import (
	"fmt"
	"strings"

	"github.com/hvieira512/advent-of-code-2020/utils"
)

func main() {
	part1, part2 := 0, 0

	for _, group := range utils.ReadLinesBlocks("input.txt") {
		people := strings.Fields(group)
		counts := map[rune]int{}
		for _, answer := range strings.Join(people, "") {
			counts[answer]++
		}

		part1 += len(counts)
		for _, n := range counts {
			if n == len(people) {
				part2++
			}
		}
	}

	fmt.Println("Part 1:", part1)
	fmt.Println("Part 2:", part2)
}
