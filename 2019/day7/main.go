package main

import (
	"fmt"

	"github.com/hvieira512/advent-of-code-2019/utils"
)

func main() {
	program := utils.ReadProgram("input.txt")

	best := 0
	for _, phases := range permutations([]int{0, 1, 2, 3, 4}) {
		signal := 0
		for _, phase := range phases {
			signal = utils.Intcode(program, phase, signal)[0]
		}
		best = max(best, signal)
	}

	fmt.Println("Part 1:", best)
}

func permutations(xs []int) [][]int {
	if len(xs) <= 1 {
		return [][]int{xs}
	}
	var out [][]int
	for i, x := range xs {
		rest := append(append([]int{}, xs[:i]...), xs[i+1:]...)
		for _, p := range permutations(rest) {
			out = append(out, append([]int{x}, p...))
		}
	}
	return out
}
