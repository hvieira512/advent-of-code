package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/hvieira512/advent-of-code-2020/utils"
)

func main() {
	lines := utils.ReadLines("input.txt")
	timestamp, _ := strconv.Atoi(lines[0])

	minWait, part1 := math.MaxInt, 0
	t, step := 0, 1

	for offset, s := range strings.Split(lines[1], ",") {
		bus, err := strconv.Atoi(s)
		if err != nil {
			continue
		}

		if wait := (bus - timestamp%bus) % bus; wait < minWait {
			minWait, part1 = wait, wait*bus
		}

		for (t+offset)%bus != 0 {
			t += step
		}
		step *= bus
	}

	fmt.Println("Part 1:", part1)
	fmt.Println("Part 2:", t)
}
