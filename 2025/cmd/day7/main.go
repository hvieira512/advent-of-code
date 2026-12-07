package main

import (
	"fmt"
	"strings"

	"github.com/hvieira512/aoc2025/cmd/utils"
)

func main() {
	lines := utils.ReadLines("cmd/day7/input.txt")
	beams := map[int]bool{strings.IndexByte(lines[0], 'S'): true}

	splits := 0
	for _, line := range lines[1:] {
		next := map[int]bool{}
		for x := range beams {
			if line[x] == '^' {
				splits++
				next[x-1], next[x+1] = true, true
			} else {
				next[x] = true
			}
		}
		beams = next
	}

	fmt.Println("Part 1:", splits)
}
