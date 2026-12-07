package main

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"

	"github.com/hvieira512/aoc2025/cmd/utils"
)

func main() {
	lines := utils.ReadLines("cmd/day5/input.txt")
	blank := slices.Index(lines, "")

	ranges := make([][2]int, blank)
	for i, line := range lines[:blank] {
		fmt.Sscanf(line, "%d-%d", &ranges[i][0], &ranges[i][1])
	}
	slices.SortFunc(ranges, func(a, b [2]int) int { return cmp.Compare(a[0], b[0]) })

	merged := ranges[:1]
	for _, r := range ranges[1:] {
		if last := &merged[len(merged)-1]; r[0] <= last[1]+1 {
			last[1] = max(last[1], r[1])
		} else {
			merged = append(merged, r)
		}
	}

	part1, part2 := 0, 0
	for _, line := range lines[blank+1:] {
		id, _ := strconv.Atoi(line)
		if slices.ContainsFunc(merged, func(r [2]int) bool { return r[0] <= id && id <= r[1] }) {
			part1++
		}
	}
	for _, r := range merged {
		part2 += r[1] - r[0] + 1
	}

	fmt.Println("Part 1:", part1)
	fmt.Println("Part 2:", part2)
}
