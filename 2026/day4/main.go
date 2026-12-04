package main

import (
	"fmt"
	"strings"

	"github.com/hvieira512/advent-of-code-2026/utils"
)

func main() {
	data := utils.ReadLines("input.txt")

	fmt.Println("Part 1:", part1(data))
	fmt.Println("Part 2:", run(strings.Join(data, "")))
}

func part1(data []string) int {
	total := 0

	for _, barcode := range data {
		total += run(barcode)
	}

	return total
}

func run(target string) int {
	n := len(target)

	for pattern := 1; pattern <= n; pattern++ {
		valid := true
		colors := make([]byte, pattern)

		for i := range n {
			if target[i] == '?' {
				continue
			}

			idx := i % pattern

			if colors[idx] != 0 && colors[idx] != target[i] {
				valid = false
				break
			}

			colors[idx] = target[i]
		}

		if valid {
			return pattern
		}
	}

	return n
}
