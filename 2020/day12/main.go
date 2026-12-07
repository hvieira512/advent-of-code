package main

import (
	"fmt"
	"strconv"

	"github.com/hvieira512/advent-of-code-2020/utils"
)

func main() {
	lines := utils.ReadLines("input.txt")

	fmt.Println("Part 1:", navigate(lines, 1, 0, false))
	fmt.Println("Part 2:", navigate(lines, 10, 1, true))
}

func navigate(lines []string, dx, dy int, waypoint bool) int {
	x, y := 0, 0
	mx, my := &x, &y
	if waypoint {
		mx, my = &dx, &dy
	}

	for _, line := range lines {
		v, _ := strconv.Atoi(line[1:])
		switch line[0] {
		case 'N':
			*my += v
		case 'S':
			*my -= v
		case 'E':
			*mx += v
		case 'W':
			*mx -= v
		case 'L':
			v = 360 - v
			fallthrough
		case 'R':
			for range v / 90 {
				dx, dy = dy, -dx
			}
		case 'F':
			x, y = x+dx*v, y+dy*v
		}
	}

	return utils.Abs(x) + utils.Abs(y)
}
