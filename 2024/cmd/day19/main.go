package main

import (
	"fmt"
	"strings"

	"github.com/hvieira512/aoc2024/cmd/utils"
)

func main() {
	lines := utils.Lines("cmd/day19/input.txt")
	patterns := strings.Split(lines[0], ", ")
	memo := map[string]int{}

	var ways func(string) int
	ways = func(design string) int {
		if design == "" {
			return 1
		}
		if n, ok := memo[design]; ok {
			return n
		}
		n := 0
		for _, p := range patterns {
			if strings.HasPrefix(design, p) {
				n += ways(design[len(p):])
			}
		}
		memo[design] = n
		return n
	}

	p1, p2 := 0, 0
	for _, design := range lines[2:] {
		if n := ways(design); n > 0 {
			p1++
			p2 += n
		}
	}

	fmt.Println("Part 1:", p1)
	fmt.Println("Part 2:", p2)
}
