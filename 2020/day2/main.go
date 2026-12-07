package main

import (
	"fmt"
	"strings"

	"github.com/hvieira512/advent-of-code-2020/utils"
)

func main() {
	part1, part2 := 0, 0

	for _, line := range utils.ReadLines("input.txt") {
		var lo, hi int
		var letter byte
		var password string
		fmt.Sscanf(line, "%d-%d %c: %s", &lo, &hi, &letter, &password)

		if n := strings.Count(password, string(letter)); n >= lo && n <= hi {
			part1++
		}
		if (password[lo-1] == letter) != (password[hi-1] == letter) {
			part2++
		}
	}

	fmt.Println("Part 1:", part1)
	fmt.Println("Part 2:", part2)
}
