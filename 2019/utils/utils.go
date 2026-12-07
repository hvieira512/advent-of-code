package utils

import (
	"os"
	"slices"
	"strconv"
	"strings"
)

func ReadLines(path string) []string {
	raw, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	return strings.Split(strings.TrimSpace(string(raw)), "\n")
}

func Abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

func ReadProgram(path string) []int {
	var program []int
	for s := range strings.SplitSeq(ReadLines(path)[0], ",") {
		n, _ := strconv.Atoi(s)
		program = append(program, n)
	}
	return program
}

func Intcode(program []int, inputs ...int) []int {
	mem := slices.Clone(program)
	var outputs []int

	for i := 0; mem[i] != 99; {
		op := mem[i] % 100
		param := func(n int) *int {
			if mem[i]/[]int{100, 1000, 10000}[n-1]%10 == 1 {
				return &mem[i+n]
			}
			return &mem[mem[i+n]]
		}
		b2i := func(b bool) int {
			if b {
				return 1
			}
			return 0
		}

		switch op {
		case 1:
			*param(3) = *param(1) + *param(2)
			i += 4
		case 2:
			*param(3) = *param(1) * *param(2)
			i += 4
		case 3:
			*param(1), inputs = inputs[0], inputs[1:]
			i += 2
		case 4:
			outputs = append(outputs, *param(1))
			i += 2
		case 5, 6:
			if (*param(1) != 0) == (op == 5) {
				i = *param(2)
			} else {
				i += 3
			}
		case 7:
			*param(3) = b2i(*param(1) < *param(2))
			i += 4
		case 8:
			*param(3) = b2i(*param(1) == *param(2))
			i += 4
		}
	}

	return outputs
}
