package main

import (
	"fmt"
	"strings"

	"github.com/hvieira512/advent-of-code-2026/utils"
)

const colors = "roygbv"

func main() {
	program := utils.ReadLines("input.txt")[0]

	fmt.Println("Part 1:", solve(program, false))
	fmt.Println("Part 2:", solve(program, true))
}

func solve(program string, greedy bool) int {
	var remaining [len(colors)]int
	for _, c := range program {
		remaining[strings.IndexRune(colors, c)]++
	}

	position, distance := 0, 0

	for range program {
		best, bestMove := 0, 0

		for color, count := range remaining {
			if count == 0 {
				continue
			}

			if move := (color-position+len(colors)-1)%len(colors) + 1; move > bestMove {
				best, bestMove = color, move
			}

			if !greedy {
				break
			}
		}

		distance += bestMove
		position = best
		remaining[best]--
	}

	return distance
}
