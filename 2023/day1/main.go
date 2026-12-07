package main

import (
	"fmt"
	"strings"

	"adventofcode/utils"
)

func main() {
	lines := utils.ReadLines("input.txt")
	words := []string{"zero", "one", "two", "three", "four", "five", "six", "seven", "eight", "nine"}

	fmt.Println("Part 1:", solve(lines, nil))
	fmt.Println("Part 2:", solve(lines, words))
}

func digit(s string, words []string) (int, bool) {
	if s[0] >= '0' && s[0] <= '9' {
		return int(s[0] - '0'), true
	}
	for value, word := range words {
		if strings.HasPrefix(s, word) {
			return value, true
		}
	}
	return 0, false
}

func solve(lines, words []string) int {
	sum := 0

	for _, line := range lines {
		for i := range line {
			if d, ok := digit(line[i:], words); ok {
				sum += 10 * d
				break
			}
		}
		for i := len(line) - 1; i >= 0; i-- {
			if d, ok := digit(line[i:], words); ok {
				sum += d
				break
			}
		}
	}

	return sum
}
