package main

import (
	"fmt"
	"slices"
	"strconv"

	"github.com/hvieira512/advent-of-code-2019/utils"
)

func main() {
	var lo, hi int
	fmt.Sscanf(utils.ReadLines("input.txt")[0], "%d-%d", &lo, &hi)

	p1, p2 := 0, 0
	for n := lo; n <= hi; n++ {
		r := runs(n)
		if slices.ContainsFunc(r, func(x int) bool { return x >= 2 }) {
			p1++
		}
		if slices.Contains(r, 2) {
			p2++
		}
	}

	fmt.Println("Part 1:", p1)
	fmt.Println("Part 2:", p2)
}

func runs(n int) []int {
	s := strconv.Itoa(n)
	out := []int{1}
	for i := 1; i < len(s); i++ {
		switch {
		case s[i] < s[i-1]:
			return nil
		case s[i] == s[i-1]:
			out[len(out)-1]++
		default:
			out = append(out, 1)
		}
	}
	return out
}
