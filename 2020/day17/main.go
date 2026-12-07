package main

import (
	"fmt"

	"github.com/hvieira512/advent-of-code-2020/utils"
)

type cube [3]int

func main() {
	active := map[cube]bool{}
	for y, row := range utils.ReadLines("input.txt") {
		for x, c := range row {
			if c == '#' {
				active[cube{x, y, 0}] = true
			}
		}
	}

	for range 6 {
		neighbors := map[cube]int{}
		for p := range active {
			for d := range 27 {
				if d != 13 {
					neighbors[cube{p[0] + d%3 - 1, p[1] + d/3%3 - 1, p[2] + d/9 - 1}]++
				}
			}
		}

		next := map[cube]bool{}
		for p, n := range neighbors {
			if n == 3 || n == 2 && active[p] {
				next[p] = true
			}
		}
		active = next
	}

	fmt.Println("Part 1:", len(active))
}
