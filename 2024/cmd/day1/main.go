package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/hvieira512/aoc2024/cmd/utils"
)

func main() {
	var left, right []int
	counts := map[int]int{}
	for _, line := range utils.Lines("cmd/day1/input.txt") {
		f := strings.Fields(line)
		l, _ := strconv.Atoi(f[0])
		r, _ := strconv.Atoi(f[1])
		left, right = append(left, l), append(right, r)
		counts[r]++
	}
	slices.Sort(left)
	slices.Sort(right)

	p1, p2 := 0, 0
	for i, l := range left {
		p1 += max(l-right[i], right[i]-l)
		p2 += l * counts[l]
	}

	fmt.Println("Part 1:", p1)
	fmt.Println("Part 2:", p2)
}
