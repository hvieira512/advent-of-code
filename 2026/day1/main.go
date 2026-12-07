package main

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strconv"

	"github.com/hvieira512/advent-of-code-2026/utils"
)

func main() {
	counts := map[int]int{}
	for _, row := range utils.ReadLines("input.txt") {
		if n, err := strconv.Atoi(row); err == nil {
			counts[n]++
		}
	}

	fmt.Println("Part 1:", solve(counts, -1))
	fmt.Println("Part 2:", solve(counts, 1))
}

func solve(counts map[int]int, order int) int {
	values := slices.Collect(maps.Keys(counts))
	slices.SortFunc(values, func(a, b int) int {
		return cmp.Or(order*cmp.Compare(counts[a], counts[b]), cmp.Compare(a, b))
	})

	return values[0] * values[1] * values[2]
}
