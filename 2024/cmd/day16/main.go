package main

import (
	"container/heap"
	"fmt"
	"math"

	"github.com/hvieira512/aoc2024/cmd/utils"
)

type state struct{ r, c, dr, dc int }

type item struct {
	cost int
	state
}

type queue []item

func (q queue) Len() int           { return len(q) }
func (q queue) Less(i, j int) bool { return q[i].cost < q[j].cost }
func (q queue) Swap(i, j int)      { q[i], q[j] = q[j], q[i] }
func (q *queue) Push(x any)        { *q = append(*q, x.(item)) }
func (q *queue) Pop() any {
	old := *q
	x := old[len(old)-1]
	*q = old[:len(old)-1]
	return x
}

func main() {
	grid := utils.Lines("cmd/day16/input.txt")
	var start state
	for r, row := range grid {
		for c := range row {
			if row[c] == 'S' {
				start = state{r, c, 0, 1}
			}
		}
	}

	lowest := map[state]int{start: 0}
	from := map[state][]state{}
	best := math.MaxInt
	var ends []state

	q := &queue{{0, start}}
	for q.Len() > 0 {
		cur := heap.Pop(q).(item)
		s := cur.state
		if cur.cost > lowest[s] {
			continue
		}
		if grid[s.r][s.c] == 'E' {
			if cur.cost > best {
				break
			}
			best = cur.cost
			ends = append(ends, s)
		}

		for _, n := range []item{
			{cur.cost + 1, state{s.r + s.dr, s.c + s.dc, s.dr, s.dc}},
			{cur.cost + 1000, state{s.r, s.c, s.dc, -s.dr}},
			{cur.cost + 1000, state{s.r, s.c, -s.dc, s.dr}},
		} {
			if grid[n.r][n.c] == '#' {
				continue
			}
			l, ok := lowest[n.state]
			if ok && n.cost > l {
				continue
			}
			if !ok || n.cost < l {
				lowest[n.state] = n.cost
				from[n.state] = nil
			}
			from[n.state] = append(from[n.state], s)
			heap.Push(q, n)
		}
	}

	seen := map[state]bool{}
	tiles := map[[2]int]bool{}
	for len(ends) > 0 {
		s := ends[len(ends)-1]
		ends = ends[:len(ends)-1]
		if seen[s] {
			continue
		}
		seen[s] = true
		tiles[[2]int{s.r, s.c}] = true
		ends = append(ends, from[s]...)
	}

	fmt.Println("Part 1:", best)
	fmt.Println("Part 2:", len(tiles))
}
