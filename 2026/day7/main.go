package main

import (
	"fmt"
	"maps"
	"math"
	"strings"

	"github.com/hvieira512/advent-of-code-2026/utils"
)

type equation struct {
	coef map[string]float64
	rhs  [2]float64
}

func main() {
	locations := solve(utils.ReadLines("input.txt"))

	for part, name := range []string{"SHOVEL", "X"} {
		p := locations[name]
		fmt.Printf("Part %d: %.0f,%.0f\n", part+1, p[0], p[1])
	}
}

func parse(line string) equation {
	f := strings.Fields(line)
	eq := equation{coef: map[string]float64{f[0]: 1}}

	switch f[2] {
	case "at":
		fmt.Sscanf(f[3], "%f,%f", &eq.rhs[0], &eq.rhs[1])
	case "between":
		eq.coef[f[0]] = 2
		eq.coef[f[3]]--
		eq.coef[f[5]]--
	default:
		eq.coef[f[4]]--
		fmt.Sscanf(f[2], "%f,%f", &eq.rhs[0], &eq.rhs[1])
	}

	return eq
}

func (a *equation) subtract(b equation, k float64) {
	for name, c := range b.coef {
		if a.coef[name] -= k * c; math.Abs(a.coef[name]) < 1e-9 {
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

		var pivot string
		for name, c := range eq.coef {
			if pivot == "" || math.Abs(c) > math.Abs(eq.coef[pivot]) {
				pivot = name
			}
		}
		if pivot == "" {
			continue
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
