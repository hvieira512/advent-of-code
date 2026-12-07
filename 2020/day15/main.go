package main

import (
	"fmt"
	"strings"

	"github.com/hvieira512/advent-of-code-2020/utils"
)

func main() {
	start := utils.Ints(strings.Split(utils.ReadLines("input.txt")[0], ","))

	fmt.Println("Part 1:", play(start, 2020))
	fmt.Println("Part 2:", play(start, 30000000))
}

func play(start []int, turns int) int {
	spoken := make([]int, turns)
	for i, n := range start[:len(start)-1] {
		spoken[n] = i + 1
	}

	last := start[len(start)-1]
	for turn := len(start); turn < turns; turn++ {
		previous := spoken[last]
		spoken[last] = turn
		last = 0
		if previous != 0 {
			last = turn - previous
		}
	}

	return last
}
