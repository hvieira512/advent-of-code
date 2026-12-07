package main

import (
	"fmt"
	"image"
	"math"
	"strconv"
	"strings"

	"github.com/hvieira512/advent-of-code-2019/utils"
)

func main() {
	lines := utils.ReadLines("input.txt")
	wire1, wire2 := walk(lines[0]), walk(lines[1])

	p1, p2 := math.MaxInt, math.MaxInt
	for p, steps1 := range wire1 {
		if steps2, ok := wire2[p]; ok {
			p1 = min(p1, utils.Abs(p.X)+utils.Abs(p.Y))
			p2 = min(p2, steps1+steps2)
		}
	}

	fmt.Println("Part 1:", p1)
	fmt.Println("Part 2:", p2)
}

func walk(row string) map[image.Point]int {
	dirs := map[byte]image.Point{'R': {1, 0}, 'L': {-1, 0}, 'U': {0, 1}, 'D': {0, -1}}
	visited := map[image.Point]int{}
	var pos image.Point
	total := 0

	for move := range strings.SplitSeq(row, ",") {
		n, _ := strconv.Atoi(move[1:])
		for range n {
			pos = pos.Add(dirs[move[0]])
			total++
			if _, seen := visited[pos]; !seen {
				visited[pos] = total
			}
		}
	}

	return visited
}
