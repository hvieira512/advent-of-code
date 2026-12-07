package main

import (
	"fmt"
	"strings"

	"github.com/hvieira512/advent-of-code-2019/utils"
)

func main() {
	parent := map[string]string{}
	for _, line := range utils.ReadLines("input.txt") {
		left, right, _ := strings.Cut(line, ")")
		parent[right] = left
	}

	p1 := 0
	for object := range parent {
		p1 += len(ancestors(parent, object))
	}

	fmt.Println("Part 1:", p1)
	fmt.Println("Part 2:", transfers(parent))
}

func transfers(parent map[string]string) int {
	dist := map[string]int{}
	for i, a := range ancestors(parent, "YOU") {
		dist[a] = i
	}
	for i, a := range ancestors(parent, "SAN") {
		if d, ok := dist[a]; ok {
			return d + i
		}
	}
	return -1
}

func ancestors(parent map[string]string, object string) []string {
	var path []string
	for object != "COM" {
		object = parent[object]
		path = append(path, object)
	}
	return path
}
