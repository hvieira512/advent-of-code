package main

import (
	"fmt"
	"slices"

	"github.com/hvieira512/advent-of-code-2020/utils"
)

func main() {
	nums := utils.Ints(utils.ReadLines("input.txt"))
	nums = append(nums, 0, slices.Max(nums)+3)
	slices.Sort(nums)

	diffs := map[int]int{}
	ways := map[int]int{0: 1}
	for i, n := range nums[1:] {
		diffs[n-nums[i]]++
		ways[n] = ways[n-1] + ways[n-2] + ways[n-3]
	}

	fmt.Println("Part 1:", diffs[1]*diffs[3])
	fmt.Println("Part 2:", ways[nums[len(nums)-1]])
}
