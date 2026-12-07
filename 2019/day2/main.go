package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/hvieira512/advent-of-code-2019/utils"
)

func main() {
	var program []int
	for s := range strings.SplitSeq(utils.ReadLines("input.txt")[0], ",") {
		n, _ := strconv.Atoi(s)
		program = append(program, n)
	}

	fmt.Println("Part 1:", run(program, 12, 2))
	for i := range 10000 {
		if run(program, i/100, i%100) == 19690720 {
			fmt.Println("Part 2:", i)
			return
		}
	}
}

func run(program []int, noun, verb int) int {
	mem := slices.Clone(program)
	mem[1], mem[2] = noun, verb

	for i := 0; mem[i] != 99; i += 4 {
		a, b, c := mem[i+1], mem[i+2], mem[i+3]
		if mem[i] == 1 {
			mem[c] = mem[a] + mem[b]
		} else {
			mem[c] = mem[a] * mem[b]
		}
	}

	return mem[0]
}
