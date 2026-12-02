package main

import (
	"fmt"

	"github.com/hvieira512/advent-of-code-2026/utils"
)

const colors = "roygbv"

func main() {
	program := utils.ReadLines("example.txt")[0]

	fmt.Println("Part 1:", solve(program, false))
	fmt.Println("Part 2:", solve(program, true))
}

func solve(program string, greedy bool) int {
	var remaining [len(colors)]int

	for _, color := range program {
		for i, c := range colors {
			if color == c {
				remaining[i]++
				break
			}
		}
	}

	position, distance := 0, 0

	for range program {
		bestMove, bestColor := 0, 0

		for color, count := range remaining {
			if count == 0 {
				continue
			}

			move := (color - position + len(colors)) % len(colors)
			if move == 0 {
				move = len(colors)
			}

			if !greedy || move > bestMove {
				bestMove, bestColor = move, color
			}

			if !greedy {
				break
			}
		}

		distance += bestMove
		position = bestColor
		remaining[bestColor]--
	}

	return distance
}
