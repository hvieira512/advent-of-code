package main

import (
	"fmt"
	"maps"
	"math"
	"strconv"
	"strings"

	"github.com/hvieira512/advent-of-code-2026/utils"
)

type equation struct {
	coef map[string]float64
	rhs  [2]float64
}

func main() {
	locations := solve(utils.ReadLines("input.txt"))

	fmt.Println("Part 1:", format(locations, "SHOVEL"))
	fmt.Println("Part 2:", format(locations, "X"))
}

func format(locations map[string][2]float64, name string) string {
	p, ok := locations[name]
	x, y := math.Round(p[0]), math.Round(p[1])

	if !ok || math.Abs(x-p[0]) > 1e-6 || math.Abs(y-p[1]) > 1e-6 {
		panic(fmt.Sprintf("%s has no integer location: %v", name, p))
	}

	return fmt.Sprintf("%d,%d", int(x), int(y))
}

func coords(s string) [2]float64 {
	a, b, _ := strings.Cut(s, ",")
	x, _ := strconv.Atoi(a)
	y, _ := strconv.Atoi(b)
	return [2]float64{float64(x), float64(y)}
}

func parse(line string) equation {
	f := strings.Fields(line)
	eq := equation{coef: map[string]float64{f[0]: 1}}

	switch f[2] {
	case "at":
		eq.rhs = coords(f[3])
	case "between":
		eq.coef[f[0]] = 2
		eq.coef[f[3]]--
		eq.coef[f[5]]--
	default:
		eq.coef[f[4]]--
		eq.rhs = coords(f[2])
	}

	return eq
}

func (a *equation) subtract(b equation, k float64) {
	for name, c := range b.coef {
		a.coef[name] -= k * c
		if math.Abs(a.coef[name]) < 1e-9 {
			delete(a.coef, name)
		}
	}

	for i := range a.rhs {
		a.rhs[i] -= k * b.rhs[i]
	}
}

func solve(lines []string) map[string][2]float64 {
	pivots := map[string]*equation{}

	for _, line := range lines {
		eq := parse(line)

		for name, c := range maps.Clone(eq.coef) {
			if p, ok := pivots[name]; ok {
				eq.subtract(*p, c)
			}
		}

		if len(eq.coef) == 0 {
			continue
		}

		var pivot string
		for name, c := range eq.coef {
			if pivot == "" || math.Abs(c) > math.Abs(eq.coef[pivot]) {
				pivot = name
			}
		}

		k := eq.coef[pivot]
		for name := range eq.coef {
			eq.coef[name] /= k
		}
		for i := range eq.rhs {
			eq.rhs[i] /= k
		}

		for _, p := range pivots {
			if c, ok := p.coef[pivot]; ok {
				p.subtract(eq, c)
			}
		}

		pivots[pivot] = &eq
	}

	locations := map[string][2]float64{}
	for name, p := range pivots {
		if len(p.coef) == 1 {
			locations[name] = p.rhs
		}
	}

	return locations
}
