package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/hvieira512/aoc2025/cmd/utils"
)

func main() {
	part1, part2 := 0, 0

	for r := range strings.SplitSeq(utils.ReadLines("cmd/day2/input.txt")[0], ",") {
		var lo, hi int
		fmt.Sscanf(r, "%d-%d", &lo, &hi)

		for id := lo; id <= hi; id++ {
			s := strconv.Itoa(id)
			if repeats(s, 2) {
				part1 += id
			}
			for k := 2; k <= len(s); k++ {
				if repeats(s, k) {
					part2 += id
					break
				}
			}
		}
	}

	fmt.Println("Part 1:", part1)
	fmt.Println("Part 2:", part2)
}

func repeats(s string, k int) bool {
	n := len(s) / k
	if len(s)%k != 0 {
		return false
	}
	for i := n; i < len(s); i += n {
		if s[i:i+n] != s[:n] {
			return false
		}
	}
	return true
}
