package main

import (
	"fmt"
	"strings"

	"github.com/hvieira512/aoc2025/cmd/utils"
)

func main() {
	lines := utils.ReadLines("cmd/day7/input.txt")
	beams := map[int]int{strings.IndexByte(lines[0], 'S'): 1}

	splits := 0
	for _, line := range lines[1:] {
		next := map[int]int{}
		for x, n := range beams {
			if line[x] == '^' {
				splits++
				next[x-1] += n
				next[x+1] += n
			} else {
				next[x] += n
			}
		}
		beams = next
	}

	timelines := 0
	for _, n := range beams {
		timelines += n
	}

	fmt.Println("Part 1:", splits)
	fmt.Println("Part 2:", timelines)
}
