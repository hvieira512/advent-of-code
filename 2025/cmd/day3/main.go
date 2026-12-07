package main

import (
	"fmt"
	"strconv"

	"github.com/hvieira512/aoc2025/cmd/utils"
)

func main() {
	part1, part2 := 0, 0
	for _, bank := range utils.ReadLines("cmd/day3/input.txt") {
		part1 += joltage(bank, 2)
		part2 += joltage(bank, 12)
	}

	fmt.Println("Part 1:", part1)
	fmt.Println("Part 2:", part2)
}

func joltage(bank string, k int) int {
	stack := make([]byte, 0, k)

	for i := range len(bank) {
		for len(stack) > 0 && stack[len(stack)-1] < bank[i] && len(stack)-1+len(bank)-i >= k {
			stack = stack[:len(stack)-1]
		}
		if len(stack) < k {
			stack = append(stack, bank[i])
		}
	}

	n, _ := strconv.Atoi(string(stack))
	return n
}
