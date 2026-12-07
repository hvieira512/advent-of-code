package main

import (
	"fmt"

	"github.com/hvieira512/aoc2022/cmd/utils"
)

func main() {
	p1, p2 := 0, 0
	for _, line := range utils.ReadLines("cmd/day4/input.txt") {
		var a, b, c, d int
		fmt.Sscanf(line, "%d-%d,%d-%d", &a, &b, &c, &d)
		if (a <= c && d <= b) || (c <= a && b <= d) {
			p1++
		}
		if a <= d && c <= b {
			p2++
		}
	}

	fmt.Println("Part 1:", p1)
	fmt.Println("Part 2:", p2)
}
