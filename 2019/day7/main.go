package main

import (
	"fmt"

	"github.com/hvieira512/advent-of-code-2019/utils"
)

func main() {
	program := utils.ReadProgram("input.txt")

	fmt.Println("Part 1:", best(program, []int{0, 1, 2, 3, 4}))
	fmt.Println("Part 2:", best(program, []int{5, 6, 7, 8, 9}))
}

func best(program, phases []int) int {
	result := 0
	for _, p := range permutations(phases) {
		result = max(result, thrust(program, p))
	}
	return result
}

func thrust(program, phases []int) int {
	amps := make([]*utils.Intcode, len(phases))
	for i, phase := range phases {
		amps[i] = utils.NewIntcode(program)
		amps[i].Run(phase)
	}

	signal := 0
	for !amps[len(amps)-1].Halted() {
		for _, amp := range amps {
			out := amp.Run(signal)
			signal = out[len(out)-1]
		}
	}
	return signal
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
