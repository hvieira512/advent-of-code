package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	data, _ := os.ReadFile("cmd/day13/input.txt")

	p1, p2 := 0, 0
	for _, block := range strings.Split(strings.TrimSpace(string(data)), "\n\n") {
		var ax, ay, bx, by, px, py int
		fmt.Sscanf(block, "Button A: X+%d, Y+%d\nButton B: X+%d, Y+%d\nPrize: X=%d, Y=%d", &ax, &ay, &bx, &by, &px, &py)
		p1 += tokens(ax, ay, bx, by, px, py)
		p2 += tokens(ax, ay, bx, by, px+10000000000000, py+10000000000000)
	}

	fmt.Println("Part 1:", p1)
	fmt.Println("Part 2:", p2)
}

func tokens(ax, ay, bx, by, px, py int) int {
	det := ax*by - bx*ay
	if det == 0 {
		return 0
	}
	a := (px*by - py*bx) / det
	b := (ax*py - ay*px) / det
	if a*ax+b*bx != px || a*ay+b*by != py {
		return 0
	}
	return 3*a + b
}
