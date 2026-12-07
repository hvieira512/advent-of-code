package main

import (
	"fmt"
	"strings"

	"adventofcode/utils"
)

func main() {
	lines := utils.ReadLines("input.txt")
	_, s, _ := strings.Cut(lines[0], ":")

	var maps [][][]int
	for _, line := range lines[1:] {
		if strings.HasSuffix(line, "map:") {
			maps = append(maps, nil)
		} else if line != "" {
			maps[len(maps)-1] = append(maps[len(maps)-1], utils.Ints(line))
		}
	}

	lowest := -1
	for _, v := range utils.Ints(s) {
		for _, m := range maps {
			for _, r := range m {
				if v >= r[1] && v < r[1]+r[2] {
					v += r[0] - r[1]
					break
				}
			}
		}
		if lowest < 0 || v < lowest {
			lowest = v
		}
	}

	fmt.Println("Part 1:", lowest)
}
