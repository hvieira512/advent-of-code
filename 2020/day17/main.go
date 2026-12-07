package main

import (
	"fmt"

	"github.com/hvieira512/advent-of-code-2020/utils"
)

type cube [4]int

func main() {
	active := map[cube]bool{}
	for y, row := range utils.ReadLines("input.txt") {
		for x, c := range row {
			if c == '#' {
				active[cube{x, y}] = true
			}
		}
	}

	fmt.Println("Part 1:", simulate(active, 3))
	fmt.Println("Part 2:", simulate(active, 4))
}

func simulate(active map[cube]bool, dims int) int {
	offsets := 1
	for range dims {
		offsets *= 3
	}

	for range 6 {
		neighbors := map[cube]int{}
		for p := range active {
			for d := range offsets {
				if d == offsets/2 {
					continue
				}
				q := p
				for i, n := 0, d; i < dims; i, n = i+1, n/3 {
					q[i] += n%3 - 1
				}
				neighbors[q]++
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

	return len(active)
}
