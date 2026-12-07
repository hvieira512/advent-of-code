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

type Intcode struct {
	mem []int
	ip  int
}

func NewIntcode(program []int) *Intcode {
	return &Intcode{mem: slices.Clone(program)}
}

func (c *Intcode) Halted() bool {
	return c.mem[c.ip] == 99
}

func (c *Intcode) Run(inputs ...int) []int {
	var outputs []int
	b2i := func(b bool) int {
		if b {
			return 1
		}
		return 0
	}

	for !c.Halted() {
		mem, i := c.mem, c.ip
		param := func(n int) *int {
			if mem[i]/[]int{100, 1000, 10000}[n-1]%10 == 1 {
				return &mem[i+n]
			}
			return &mem[mem[i+n]]
		}

		switch op := mem[i] % 100; op {
		case 1:
			*param(3) = *param(1) + *param(2)
			c.ip += 4
		case 2:
			*param(3) = *param(1) * *param(2)
			c.ip += 4
		case 3:
			if len(inputs) == 0 {
				return outputs
			}
			*param(1), inputs = inputs[0], inputs[1:]
			c.ip += 2
		case 4:
			outputs = append(outputs, *param(1))
			c.ip += 2
		case 5, 6:
			if (*param(1) != 0) == (op == 5) {
				c.ip = *param(2)
			} else {
				c.ip += 3
			}
		case 7:
			*param(3) = b2i(*param(1) < *param(2))
			c.ip += 4
		case 8:
			*param(3) = b2i(*param(1) == *param(2))
			c.ip += 4
		}
	}

	return outputs
}
