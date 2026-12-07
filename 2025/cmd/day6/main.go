package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/hvieira512/aoc2025/cmd/utils"
)

func main() {
	var rows [][]string
	for _, line := range utils.ReadLines("cmd/day6/input.txt") {
		rows = append(rows, strings.Fields(line))
	}
	nums, ops := rows[:len(rows)-1], rows[len(rows)-1]

	total := 0
	for col, op := range ops {
		result, _ := strconv.Atoi(nums[0][col])
		for _, row := range nums[1:] {
			v, _ := strconv.Atoi(row[col])
			if op == "*" {
				result *= v
			} else {
				result += v
			}
		}
		total += result
	}

	fmt.Println("Part 1:", total)
}
