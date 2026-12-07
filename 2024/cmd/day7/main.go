package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/hvieira512/aoc2024/cmd/utils"
)

func main() {
	p1, p2 := 0, 0
	for _, line := range utils.Lines("cmd/day7/input.txt") {
		head, tail, _ := strings.Cut(line, ": ")
		target, _ := strconv.Atoi(head)
		var nums []int
		for _, f := range strings.Fields(tail) {
			n, _ := strconv.Atoi(f)
			nums = append(nums, n)
		}

		if solvable(target, nums, false) {
			p1 += target
		}
		if solvable(target, nums, true) {
			p2 += target
		}
	}

	fmt.Println("Part 1:", p1)
	fmt.Println("Part 2:", p2)
}

func solvable(target int, nums []int, concat bool) bool {
	last, rest := nums[len(nums)-1], nums[:len(nums)-1]
	if len(rest) == 0 {
		return target == last
	}
	if target%last == 0 && solvable(target/last, rest, concat) {
		return true
	}
	if target > last && solvable(target-last, rest, concat) {
		return true
	}
	if !concat {
		return false
	}
	t, l := strconv.Itoa(target), strconv.Itoa(last)
	if len(t) > len(l) && strings.HasSuffix(t, l) {
		n, _ := strconv.Atoi(t[:len(t)-len(l)])
		return solvable(n, rest, concat)
	}
	return false
}
