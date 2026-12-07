package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/hvieira512/aoc2024/cmd/utils"
)

type key struct{ stone, steps int }

var memo = map[key]int{}

func main() {
	stones := strings.Fields(utils.Lines("cmd/day11/input.txt")[0])

	for part, blinks := range []int{25, 75} {
		total := 0
		for _, s := range stones {
			n, _ := strconv.Atoi(s)
			total += count(n, blinks)
		}
		fmt.Printf("Part %d: %d\n", part+1, total)
	}
}

func count(stone, steps int) int {
	if steps == 0 {
		return 1
	}
	if v, ok := memo[key{stone, steps}]; ok {
		return v
	}

	var result int
	s := strconv.Itoa(stone)
	switch {
	case stone == 0:
		result = count(1, steps-1)
	case len(s)%2 == 0:
		l, _ := strconv.Atoi(s[:len(s)/2])
		r, _ := strconv.Atoi(s[len(s)/2:])
		result = count(l, steps-1) + count(r, steps-1)
	default:
		result = count(stone*2024, steps-1)
	}

	memo[key{stone, steps}] = result
	return result
}
