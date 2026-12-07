package main

import (
	"fmt"
	"strings"

	"github.com/hvieira512/aoc2022/cmd/utils"
)

func main() {
	sacks := utils.ReadLines("cmd/day3/input.txt")

	p1, p2 := 0, 0
	for i, s := range sacks {
		p1 += priority(s[:len(s)/2], s[len(s)/2:])
		if i%3 == 2 {
			p2 += priority(sacks[i-2], sacks[i-1], s)
		}
	}

	fmt.Println("Part 1:", p1)
	fmt.Println("Part 2:", p2)
}

func priority(first string, others ...string) int {
	for _, c := range first {
		shared := true
		for _, o := range others {
			shared = shared && strings.ContainsRune(o, c)
		}
		if shared {
			if c >= 'a' {
				return int(c-'a') + 1
			}
			return int(c-'A') + 27
		}
	}
	return 0
}
