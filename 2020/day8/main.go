package main

import (
	"fmt"

	"github.com/hvieira512/advent-of-code-2020/utils"
)

type instruction struct {
	op  string
	arg int
}

func main() {
	lines := utils.ReadLines("input.txt")
	program := make([]instruction, len(lines))
	for i, line := range lines {
		fmt.Sscanf(line, "%s %d", &program[i].op, &program[i].arg)
	}

	part1, _ := run(program)

	fmt.Println("Part 1:", part1)
	fmt.Println("Part 2:", part2(program))
}

func run(program []instruction) (int, bool) {
	acc, i := 0, 0
	visited := map[int]bool{}

	for i >= 0 && i < len(program) && !visited[i] {
		visited[i] = true
		switch program[i].op {
		case "acc":
			acc += program[i].arg
		case "jmp":
			i += program[i].arg - 1
		}
		i++
	}

	return acc, i == len(program)
}

func part2(program []instruction) int {
	swap := map[string]string{"jmp": "nop", "nop": "jmp"}

	for i, ins := range program {
		if swap[ins.op] == "" {
			continue
		}
		program[i].op = swap[ins.op]
		if acc, ok := run(program); ok {
			return acc
		}
		program[i] = ins
	}

	return 0
}
