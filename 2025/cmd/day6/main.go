package main

import (
	"fmt"
	"os"
	"strconv"
	"strings"
)

func main() {
	raw, err := os.ReadFile("cmd/day6/input.txt")
	if err != nil {
		panic(err)
	}
	lines := strings.Split(strings.TrimRight(string(raw), "\n"), "\n")

	width := 0
	for _, line := range lines {
		width = max(width, len(line))
	}
	for i := range lines {
		lines[i] += strings.Repeat(" ", width-len(lines[i]))
	}
	nums, ops := lines[:len(lines)-1], lines[len(lines)-1]

	part1, part2, start := 0, 0, 0
	for col := 0; col <= width; col++ {
		if col < width && strings.Trim(column(lines, col), " ") != "" {
			continue
		}

		var rows, cols []string
		for _, line := range nums {
			rows = append(rows, line[start:col])
		}
		for c := start; c < col; c++ {
			cols = append(cols, column(nums, c))
		}

		op := strings.TrimSpace(ops[start:col])
		part1 += apply(op, rows)
		part2 += apply(op, cols)
		start = col + 1
	}

	fmt.Println("Part 1:", part1)
	fmt.Println("Part 2:", part2)
}

func column(lines []string, col int) string {
	b := make([]byte, len(lines))
	for i, line := range lines {
		b[i] = line[col]
	}
	return string(b)
}

func apply(op string, terms []string) int {
	result, _ := strconv.Atoi(strings.TrimSpace(terms[0]))
	for _, t := range terms[1:] {
		v, _ := strconv.Atoi(strings.TrimSpace(t))
		if op == "*" {
			result *= v
		} else {
			result += v
		}
	}
	return result
}
