package main

import (
	"fmt"
	"strconv"

	"github.com/hvieira512/advent-of-code-2019/utils"
)

func main() {
	p1, p2 := 0, 0
	for _, line := range utils.ReadLines("input.txt") {
		mass, _ := strconv.Atoi(line)
		p1 += mass/3 - 2
		for mass = mass/3 - 2; mass > 0; mass = mass/3 - 2 {
			p2 += mass
		}
	}

	fmt.Println("Part 1:", p1)
	fmt.Println("Part 2:", p2)
}
