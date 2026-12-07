package main

import (
	"fmt"
	"strings"

	"adventofcode/utils"
)

func main() {
	lines := utils.ReadLines("input.txt")
	_, t, _ := strings.Cut(lines[0], ":")
	_, d, _ := strings.Cut(lines[1], ":")
	times, distances := utils.Ints(t), utils.Ints(d)

	part1 := 1
	for i := range times {
		part1 *= ways(times[i], distances[i])
	}

	fmt.Println("Part 1:", part1)
	fmt.Println("Part 2:", ways(utils.Ints(strings.ReplaceAll(t, " ", ""))[0], utils.Ints(strings.ReplaceAll(d, " ", ""))[0]))
}

func ways(time, distance int) int {
	n := 0
	for hold := 1; hold < time; hold++ {
		if hold*(time-hold) > distance {
			n++
		}
	}
	return n
}
