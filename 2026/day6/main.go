package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/hvieira512/advent-of-code-2026/utils"
)

type point struct{ x, y int }

func main() {
	pos, side := grid(parse(utils.ReadLines("input.txt")))

	for id, p := range pos {
		if p == (point{side / 2, side / 2}) {
			fmt.Println("Part 1:", id)
		}
	}

	p := orient(pos, map[int]point{1: {47, 30}, 2: {29, 59}, 3: {56, 35}}, 2026)
	fmt.Printf("Part 2: %d,%d\n", p.x, p.y)
}

func parse(lines []string) map[int][]int {
	graph := map[int][]int{}

	for _, line := range lines {
		id, rest, _ := strings.Cut(line, "-")
		a, _ := strconv.Atoi(id)

		for s := range strings.SplitSeq(rest, ",") {
			b, _ := strconv.Atoi(s)
			graph[a] = append(graph[a], b)
			graph[b] = append(graph[b], a)
		}
	}

	return graph
}

func bfs(graph map[int][]int, start int) map[int]int {
	dist := map[int]int{start: 0}
	queue := []int{start}

	for len(queue) > 0 {
		curr := queue[0]
		queue = queue[1:]

		for _, next := range graph[curr] {
			if _, seen := dist[next]; !seen {
				dist[next] = dist[curr] + 1
				queue = append(queue, next)
			}
		}
	}

	return dist
}

func grid(graph map[int][]int) (map[int]point, int) {
	var corners []int
	for id, neighbours := range graph {
		if len(neighbours) == 2 {
			corners = append(corners, id)
		}
	}

	d0 := bfs(graph, corners[0])

	c1 := corners[1]
	for _, c := range corners[2:] {
		if d0[c] < d0[c1] {
			c1 = c
		}
	}
	side, d1 := d0[c1], bfs(graph, c1)

	pos := map[int]point{}
	for id, a := range d0 {
		col := (a - d1[id] + side) / 2
		pos[id] = point{a - col, col}
	}

	return pos, side
}

func orient(pos, anchors map[int]point, target int) point {
	manhattan := func(a, b point) int { return utils.Abs(a.x-b.x) + utils.Abs(a.y-b.y) }
	spacing := manhattan(anchors[1], anchors[2]) / manhattan(pos[1], pos[2])

	for _, m := range [8][4]int{
		{1, 0, 0, 1}, {0, -1, 1, 0}, {-1, 0, 0, -1}, {0, 1, -1, 0},
		{1, 0, 0, -1}, {-1, 0, 0, 1}, {0, 1, 1, 0}, {0, -1, -1, 0},
	} {
		place := func(id int) point {
			dx, dy := pos[id].x-pos[1].x, pos[id].y-pos[1].y
			return point{
				anchors[1].x + spacing*(m[0]*dx+m[1]*dy),
				anchors[1].y + spacing*(m[2]*dx+m[3]*dy),
			}
		}

		if place(2) == anchors[2] && place(3) == anchors[3] {
			return place(target)
		}
	}

	panic("no orientation fits the anchors")
}
