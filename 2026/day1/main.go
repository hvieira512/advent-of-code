package main

import (
	"fmt"
	"sort"
	"strconv"

	"github.com/hvieira512/advent-of-code-2026/utils"
)

func main() {
	numbers := parse(utils.ReadLines("input.txt"))

	fmt.Println("Part 1:", solve(numbers, true))
	fmt.Println("Part 2:", solve(numbers, false))
}

func parse(data []string) map[int]int {
	numbers := make(map[int]int)

	for _, row := range data {
		n, err := strconv.Atoi(row)
		if err != nil {
			continue
		}

		numbers[n]++
	}

	return numbers
}

func solve(numbers map[int]int, descending bool) int {
	values := make([]int, 0, len(numbers))

	for n := range numbers {
		values = append(values, n)
	}

	sort.Slice(values, func(i, j int) bool {
		a, b := numbers[values[i]], numbers[values[j]]

		if a == b {
			return values[i] < values[j]
		}

		if descending {
			return a > b
		}

		return a < b
	})

	result := 1
	for _, n := range values[:3] {
		result *= n
	}

	return result
}
