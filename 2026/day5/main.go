package main

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/hvieira512/advent-of-code-2026/utils"
)

type ButtonType uint8

const (
	Append ButtonType = iota
	Multiply
	Divide
	Replace
	Oct
	Backspace
)

type Button struct {
	kind ButtonType
	a, b int64
}

func parse(lines []string) ([]Button, error) {
	var buttons []Button

	for _, line := range lines {
		for token := range strings.FieldsSeq(line) {
			token = strings.Trim(token, "[]")

			var (
				btn Button
				err error
			)

			switch {
			case token == "oct":
				btn.kind = Oct

			case token == "bksp":
				btn.kind = Backspace

			case strings.HasPrefix(token, "*"):
				btn.kind = Multiply
				btn.a, err = strconv.ParseInt(token[1:], 10, 64)

			case strings.HasPrefix(token, "/"):
				btn.kind = Divide
				btn.a, err = strconv.ParseInt(token[1:], 10, 64)

			case strings.Contains(token, "->"):
				parts := strings.SplitN(token, "->", 2)

				btn.kind = Replace
				btn.a, err = strconv.ParseInt(parts[0], 10, 64)
				if err == nil {
					btn.b, err = strconv.ParseInt(parts[1], 10, 64)
				}

			default:
				btn.kind = Append
				btn.a, err = strconv.ParseInt(token, 10, 64)
			}

			if err != nil {
				return nil, fmt.Errorf("invalid button %q: %w", token, err)
			}

			buttons = append(buttons, btn)
		}
	}

	return buttons, nil
}

func digits(v int64) int64 {
	pow := int64(10)

	for v >= 10 {
		v /= 10
		pow *= 10
	}

	return pow
}

func apply(value int64, btn Button) int64 {
	switch btn.kind {
	case Append:
		if value == 0 {
			return btn.a
		}
		return value*digits(btn.a) + btn.a

	case Multiply:
		return value * btn.a

	case Divide:
		return value / btn.a

	case Replace:
		s := strconv.FormatInt(value, 10)
		s = strings.ReplaceAll(s,
			strconv.FormatInt(btn.a, 10),
			strconv.FormatInt(btn.b, 10))

		result, _ := strconv.ParseInt(s, 10, 64)
		return result

	case Oct:
		s := strconv.FormatInt(value, 8)
		result, _ := strconv.ParseInt(s, 10, 64)
		return result

	case Backspace:
		return value / 10
	}

	return value
}

func solve(buttons []Button, presses int, limit int64) int64 {
	reachable := map[int64]struct{}{0: {}}
	current := []int64{0}

	for step := 0; step < presses && len(current) > 0; step++ {
		var next []int64

		for _, value := range current {
			for _, btn := range buttons {
				result := apply(value, btn)
				if result > limit {
					continue
				}

				if _, seen := reachable[result]; !seen {
					reachable[result] = struct{}{}
					next = append(next, result)
				}
			}
		}

		current = next
	}

	var sum int64
	for value := range reachable {
		sum += value
	}

	return sum
}

func main() {
	buttons, err := parse(utils.ReadLines("input.txt"))
	if err != nil {
		panic(err)
	}

	fmt.Println("Part 1:", solve(buttons, 3, math.MaxInt64))
	fmt.Println("Part 2:", solve(buttons, math.MaxInt, 9999))
}
