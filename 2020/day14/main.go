package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/hvieira512/advent-of-code-2020/utils"
)

func main() {
	lines := utils.ReadLines("input.txt")

	fmt.Println("Part 1:", run(lines, false))
	fmt.Println("Part 2:", run(lines, true))
}

func bits(mask string, c rune) int {
	n, _ := strconv.ParseInt(strings.Map(func(r rune) rune {
		if r == c {
			return '1'
		}
		return '0'
	}, mask), 2, 64)
	return int(n)
}

func run(lines []string, floating bool) int {
	mem := map[int]int{}
	var ones, zeros, xs int

	for _, line := range lines {
		if mask, ok := strings.CutPrefix(line, "mask = "); ok {
			ones, zeros, xs = bits(mask, '1'), bits(mask, '0'), bits(mask, 'X')
			continue
		}

		var addr, value int
		fmt.Sscanf(line, "mem[%d] = %d", &addr, &value)

		if !floating {
			mem[addr] = value&^zeros | ones
			continue
		}

		addr = (addr | ones) &^ xs
		for sub := xs; ; sub = (sub - 1) & xs {
			mem[addr|sub] = value
			if sub == 0 {
				break
			}
		}
	}

	sum := 0
	for _, v := range mem {
		sum += v
	}
	return sum
}
