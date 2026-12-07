package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/hvieira512/advent-of-code-2026/utils"
)

func main() {
	buttons := parse(strings.Join(utils.ReadLines("input.txt"), " "))

	fmt.Println("Part 1:", solve(buttons, 3, math.MaxInt))
	fmt.Println("Part 2:", solve(buttons, math.MaxInt, 9999))
}

func atoi(s string) int {
	n, _ := strconv.Atoi(s)
	return n
}

func parse(line string) []func(int) int {
	var buttons []func(int) int

	for token := range strings.FieldsSeq(line) {
		token = strings.Trim(token, "[]")
		from, to, replace := strings.Cut(token, "->")

		switch {
		case token == "oct":
			buttons = append(buttons, func(v int) int { return atoi(strconv.FormatInt(int64(v), 8)) })
		case token == "bksp":
			buttons = append(buttons, func(v int) int { return v / 10 })
		case token[0] == '*':
			n := atoi(token[1:])
			buttons = append(buttons, func(v int) int { return v * n })
		case token[0] == '/':
			n := atoi(token[1:])
			buttons = append(buttons, func(v int) int { return v / n })
		case replace:
			buttons = append(buttons, func(v int) int { return atoi(strings.ReplaceAll(strconv.Itoa(v), from, to)) })
		default:
			buttons = append(buttons, func(v int) int { return atoi(strconv.Itoa(v) + token) })
		}
	}

	return buttons
}

func solve(buttons []func(int) int, presses, limit int) int {
	seen := map[int]bool{0: true}
	current := []int{0}

	for ; presses > 0 && len(current) > 0; presses-- {
		var next []int

		for _, value := range current {
			for _, press := range buttons {
				if result := press(value); result <= limit && !seen[result] {
					seen[result] = true
					next = append(next, result)
				}
			}
		}

		current = next
	}

	sum := 0
	for value := range seen {
		sum += value
	}

	return sum
}
