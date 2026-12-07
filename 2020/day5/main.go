package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/hvieira512/advent-of-code-2020/utils"
)

func main() {
	binary := strings.NewReplacer("F", "0", "B", "1", "L", "0", "R", "1")

	var ids []int
	for _, line := range utils.ReadLines("input.txt") {
		id, _ := strconv.ParseInt(binary.Replace(line), 2, 0)
		ids = append(ids, int(id))
	}
	slices.Sort(ids)

	seat := 0
	for i := 1; seat == 0 && i < len(ids); i++ {
		if ids[i]-ids[i-1] == 2 {
			seat = ids[i] - 1
		}
	}

	fmt.Println("Part 1:", ids[len(ids)-1])
	fmt.Println("Part 2:", seat)
}
