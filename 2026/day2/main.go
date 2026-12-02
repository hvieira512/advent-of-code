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
		remaining[index(color)]++
	}

	position, distance := 0, 0

	for range program {
		bestMove, bestColor := 0, 0

		for color, count := range remaining {
			if count == 0 {
				continue
			}

			move := movement(position, color)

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

func movement(position, target int) int {
	move := (target - position + len(colors)) % len(colors)

	if move == 0 {
		return len(colors)
	}

	return move
}

func index(color rune) int {
	for i, c := range colors {
		if c == color {
			return i
		}
	}

	return -1
}
