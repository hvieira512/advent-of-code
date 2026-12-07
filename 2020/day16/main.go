package main

import (
	"fmt"
	"math/bits"
	"slices"
	"strings"

	"github.com/hvieira512/advent-of-code-2020/utils"
)

type rule struct {
	name               string
	lo1, hi1, lo2, hi2 int
}

func (r rule) matches(v int) bool {
	return v >= r.lo1 && v <= r.hi1 || v >= r.lo2 && v <= r.hi2
}

func ticket(line string) []int {
	return utils.Ints(strings.Split(line, ","))
}

func main() {
	lines := utils.ReadLines("input.txt")
	mineAt := slices.Index(lines, "your ticket:")

	var rules []rule
	for _, line := range lines[:mineAt-1] {
		name, ranges, _ := strings.Cut(line, ": ")
		r := rule{name: name}
		fmt.Sscanf(ranges, "%d-%d or %d-%d", &r.lo1, &r.hi1, &r.lo2, &r.hi2)
		rules = append(rules, r)
	}

	mine := ticket(lines[mineAt+1])
	valid := [][]int{mine}
	errorRate := 0

	for _, line := range lines[slices.Index(lines, "nearby tickets:")+1:] {
		t, ok := ticket(line), true
		for _, v := range t {
			if !slices.ContainsFunc(rules, func(r rule) bool { return r.matches(v) }) {
				errorRate += v
				ok = false
			}
		}
		if ok {
			valid = append(valid, t)
		}
	}

	candidates := make([]uint, len(mine))
	for col := range mine {
		for i, r := range rules {
			if !slices.ContainsFunc(valid, func(t []int) bool { return !r.matches(t[col]) }) {
				candidates[col] |= 1 << i
			}
		}
	}

	product := 1
	for range mine {
		col := slices.IndexFunc(candidates, func(c uint) bool { return bits.OnesCount(c) == 1 })
		i := bits.TrailingZeros(candidates[col])
		if strings.HasPrefix(rules[i].name, "departure") {
			product *= mine[col]
		}
		for c := range candidates {
			candidates[c] &^= 1 << i
		}
	}

	fmt.Println("Part 1:", errorRate)
	fmt.Println("Part 2:", product)
}
