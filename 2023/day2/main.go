package main

import (
	"fmt"
	"strconv"
	"strings"

	"adventofcode/utils"
)

func main() {
	part1, part2 := 0, 0

	for _, line := range utils.ReadLines("input.txt") {
		game, sets, _ := strings.Cut(line, ": ")
		id, _ := strconv.Atoi(strings.TrimPrefix(game, "Game "))

		most := map[string]int{}
		fields := strings.Fields(strings.NewReplacer(",", "", ";", "").Replace(sets))
		for i := 0; i < len(fields); i += 2 {
			n, _ := strconv.Atoi(fields[i])
			most[fields[i+1]] = max(most[fields[i+1]], n)
		}

		if most["red"] <= 12 && most["green"] <= 13 && most["blue"] <= 14 {
			part1 += id
		}
		part2 += most["red"] * most["green"] * most["blue"]
	}

	fmt.Println("Part 1:", part1)
	fmt.Println("Part 2:", part2)
}
