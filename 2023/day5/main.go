package main

import (
	"fmt"
	"strings"

	"adventofcode/utils"
)

func main() {
	lines := utils.ReadLines("input.txt")
	_, s, _ := strings.Cut(lines[0], ":")
	seeds := utils.Ints(s)

	var maps [][][]int
	for _, line := range lines[1:] {
		if strings.HasSuffix(line, "map:") {
			maps = append(maps, nil)
		} else if line != "" {
			maps[len(maps)-1] = append(maps[len(maps)-1], utils.Ints(line))
		}
	}

	var singles, ranges [][2]int
	for i, seed := range seeds {
		singles = append(singles, [2]int{seed, seed + 1})
		if i%2 == 0 {
			ranges = append(ranges, [2]int{seed, seed + seeds[i+1]})
		}
	}

	fmt.Println("Part 1:", lowest(singles, maps))
	fmt.Println("Part 2:", lowest(ranges, maps))
}

func lowest(ranges [][2]int, maps [][][]int) int {
	for _, m := range maps {
		var next [][2]int

		for len(ranges) > 0 {
			r := ranges[len(ranges)-1]
			ranges = ranges[:len(ranges)-1]

			mapped := false
			for _, e := range m {
				lo, hi := max(r[0], e[1]), min(r[1], e[1]+e[2])
				if lo >= hi {
					continue
				}

				next = append(next, [2]int{lo + e[0] - e[1], hi + e[0] - e[1]})
				if r[0] < lo {
					ranges = append(ranges, [2]int{r[0], lo})
				}
				if hi < r[1] {
					ranges = append(ranges, [2]int{hi, r[1]})
				}
				mapped = true
				break
			}
			if !mapped {
				next = append(next, r)
			}
		}

		ranges = next
	}

	best := ranges[0][0]
	for _, r := range ranges {
		best = min(best, r[0])
	}
	return best
}
