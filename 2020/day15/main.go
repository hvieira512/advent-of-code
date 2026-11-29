package main

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/hvieira512/advent-of-code-2020/utils"
)

func main() {
	data := parse(utils.ReadLines("input.txt")[0])

	fmt.Println("Part 1:", run(data, 2020))
	fmt.Println("Part 2:", run(data, 30000000))
}

func parse(row string) []int {
	values := []int{}

	for number := range strings.SplitSeq(row, ",") {
		value, _ := strconv.Atoi(number)
		values = append(values, value)
	}

	return values
}

func run(data []int, target int) int {
	spoken := make([]int, target)

	for i := 0; i < len(data)-1; i++ {
		spoken[data[i]] = i + 1
	}

	last := data[len(data)-1]

	for turn := len(data); turn < target; turn++ {
		previous := spoken[last]

		spoken[last] = turn

		if previous == 0 {
			last = 0
		} else {
			last = turn - previous
		}
	}

	return last
}
