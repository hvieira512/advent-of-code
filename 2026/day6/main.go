package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/hvieira512/advent-of-code-2026/utils"
)

func main() {
	data := parse(utils.ReadLines("input.txt"))

	fmt.Println("Part 1:", solve(data))

	anchors := map[int]point{1: {47, 30}, 2: {29, 59}, 3: {56, 35}}
	p := part2(data, anchors, 2026)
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

func solve(graph map[int][]int) int {
	var dists []map[int]int
	for id, neighbours := range graph {
		if len(neighbours) == 2 {
			dists = append(dists, bfs(graph, id))
		}
	}

	for id := range graph {
		d := dists[0][id]
		if dists[1][id] == d && dists[2][id] == d && dists[3][id] == d {
			return id
		}
	}

	return -1
}

type point struct{ x, y int }

func (p point) add(q point) point { return point{p.x + q.x, p.y + q.y} }
func (p point) sub(q point) point { return point{p.x - q.x, p.y - q.y} }

func grid(graph map[int][]int) map[int]point {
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

	return pos
}

func part2(graph map[int][]int, anchors map[int]point, target int) point {
	pos := grid(graph)

	orientations := [8][4]int{
		{1, 0, 0, 1}, {0, -1, 1, 0}, {-1, 0, 0, -1}, {0, 1, -1, 0},
		{1, 0, 0, -1}, {-1, 0, 0, 1}, {0, 1, 1, 0}, {0, -1, -1, 0},
	}

	for _, m := range orientations {
		turn := func(p point) point { return point{m[0]*p.x + m[1]*p.y, m[2]*p.x + m[3]*p.y} }

		// spacing between lights: ratio of Manhattan lengths of the 1→2 vectors
		v, w := pos[2].sub(pos[1]), anchors[2].sub(anchors[1])
		spacing := (utils.Abs(w.x) + utils.Abs(w.y)) / (utils.Abs(v.x) + utils.Abs(v.y))

		place := func(id int) point {
			p := turn(pos[id].sub(pos[1]))
			return anchors[1].add(point{p.x * spacing, p.y * spacing})
		}

		if place(2) == anchors[2] && place(3) == anchors[3] {
			return place(target)
		}
	}

	panic("no orientation fits the anchors")
}
