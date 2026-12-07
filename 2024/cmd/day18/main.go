package main

import (
	"fmt"
	"sort"

	"github.com/hvieira512/aoc2024/cmd/utils"
)

const size, fallen = 70, 1024

type point struct{ x, y int }

func main() {
	var bytes []point
	for _, line := range utils.Lines("cmd/day18/input.txt") {
		var p point
		fmt.Sscanf(line, "%d,%d", &p.x, &p.y)
		bytes = append(bytes, p)
	}

	blocked := sort.Search(len(bytes), func(n int) bool { return steps(bytes[:n+1]) < 0 })

	fmt.Println("Part 1:", steps(bytes[:fallen]))
	fmt.Printf("Part 2: %d,%d\n", bytes[blocked].x, bytes[blocked].y)
}

func steps(bytes []point) int {
	seen := map[point]bool{{0, 0}: true}
	for _, b := range bytes {
		seen[b] = true
	}

	queue := []point{{0, 0}}
	for d := 0; len(queue) > 0; d++ {
		var next []point
		for _, p := range queue {
			if p == (point{size, size}) {
				return d
			}
			for _, n := range []point{{p.x + 1, p.y}, {p.x - 1, p.y}, {p.x, p.y + 1}, {p.x, p.y - 1}} {
				if n.x >= 0 && n.y >= 0 && n.x <= size && n.y <= size && !seen[n] {
					seen[n] = true
					next = append(next, n)
				}
			}
		}
		queue = next
	}
	return -1
}
