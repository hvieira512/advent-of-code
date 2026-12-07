package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/hvieira512/aoc2024/cmd/utils"
)

func main() {
	p1, p2 := 0, 0
	for _, line := range utils.Lines("cmd/day2/input.txt") {
		var report []int
		for _, f := range strings.Fields(line) {
			n, _ := strconv.Atoi(f)
			report = append(report, n)
		}

		if safe(report) {
			p1++
			p2++
			continue
		}
		for i := range report {
			if safe(slices.Delete(slices.Clone(report), i, i+1)) {
				p2++
				break
			}
		}
	}

	fmt.Println("Part 1:", p1)
	fmt.Println("Part 2:", p2)
}

func safe(report []int) bool {
	sign := 1
	if report[0] > report[1] {
		sign = -1
	}
	for i := 1; i < len(report); i++ {
		if d := sign * (report[i] - report[i-1]); d < 1 || d > 3 {
			return false
		}
	}
	return true
}
