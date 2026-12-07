package main

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/hvieira512/aoc2022/cmd/utils"
)

func main() {
	elves := []int{0}
	for _, line := range utils.ReadLines("cmd/day1/input.txt") {
		if line == "" {
			elves = append(elves, 0)
			continue
		}
		n, _ := strconv.Atoi(line)
		elves[len(elves)-1] += n
	}

	slices.Sort(elves)
	slices.Reverse(elves)

	fmt.Println("Part 1:", elves[0])
	fmt.Println("Part 2:", elves[0]+elves[1]+elves[2])
}
