package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/hvieira512/aoc2024/cmd/utils"
)

func main() {
	rules := map[string]bool{}
	p1, p2 := 0, 0
	for _, line := range utils.Lines("cmd/day5/input.txt") {
		if strings.Contains(line, "|") {
			rules[line] = true
			continue
		}
		if line == "" {
			continue
		}

		pages := strings.Split(line, ",")
		cmp := func(a, b string) int {
			if rules[a+"|"+b] {
				return -1
			}
			if rules[b+"|"+a] {
				return 1
			}
			return 0
		}
		if slices.IsSortedFunc(pages, cmp) {
			n, _ := strconv.Atoi(pages[len(pages)/2])
			p1 += n
		} else {
			slices.SortFunc(pages, cmp)
			n, _ := strconv.Atoi(pages[len(pages)/2])
			p2 += n
		}
	}

	fmt.Println("Part 1:", p1)
	fmt.Println("Part 2:", p2)
}
