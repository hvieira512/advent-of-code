package main

import (
	"fmt"
	"strings"

	"github.com/hvieira512/advent-of-code-2026/utils"
)

func main() {
	data := utils.ReadLines("input.txt")

	total := 0
	for _, barcode := range data {
		total += period(barcode)
	}

	fmt.Println("Part 1:", total)
	fmt.Println("Part 2:", period(strings.Join(data, "")))
}

func period(s string) int {
next:
	for p := 1; p < len(s); p++ {
		colors := make([]byte, p)

		for i := range len(s) {
			if s[i] == '?' {
				continue
			}
			if c := colors[i%p]; c != 0 && c != s[i] {
				continue next
			}
			colors[i%p] = s[i]
		}

		return p
	}

	return len(s)
}
