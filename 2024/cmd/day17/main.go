package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/hvieira512/aoc2024/cmd/utils"
)

func main() {
	lines := utils.Lines("cmd/day17/input.txt")
	var a int
	fmt.Sscanf(lines[0], "Register A: %d", &a)
	var program []int
	for _, s := range strings.Split(strings.TrimPrefix(lines[4], "Program: "), ",") {
		n, _ := strconv.Atoi(s)
		program = append(program, n)
	}

	var out []string
	for _, v := range run(program, a) {
		out = append(out, strconv.Itoa(v))
	}

	fmt.Println("Part 1:", strings.Join(out, ","))
	fmt.Println("Part 2:", find(program, 0, len(program)-1))
}

func run(program []int, a int) []int {
	b, c := 0, 0
	var out []int
	for ip := 0; ip < len(program); ip += 2 {
		op := program[ip+1]
		combo := []int{0, 1, 2, 3, a, b, c, 0}[op]
		switch program[ip] {
		case 0:
			a >>= combo
		case 1:
			b ^= op
		case 2:
			b = combo % 8
		case 3:
			if a != 0 {
				ip = op - 2
			}
		case 4:
			b ^= c
		case 5:
			out = append(out, combo%8)
		case 6:
			b = a >> combo
		case 7:
			c = a >> combo
		}
	}
	return out
}

func find(program []int, a, i int) int {
	if i < 0 {
		return a
	}
	for t := range 8 {
		next := a<<3 | t
		if slices.Equal(run(program, next), program[i:]) {
			if res := find(program, next, i-1); res != -1 {
				return res
			}
		}
	}
	return -1
}
