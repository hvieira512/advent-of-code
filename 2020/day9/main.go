package main

import (
	"fmt"
	"slices"

	"github.com/hvieira512/advent-of-code-2020/utils"
)

const preamble = 25

func main() {
	nums := utils.Ints(utils.ReadLines("input.txt"))
	invalid := part1(nums)

	fmt.Println("Part 1:", invalid)
	fmt.Println("Part 2:", part2(nums, invalid))
}

func part1(nums []int) int {
	for i := preamble; i < len(nums); i++ {
		if !pairSums(nums[i-preamble:i], nums[i]) {
			return nums[i]
		}
	}
	return -1
}

func pairSums(window []int, target int) bool {
	for i, a := range window {
		for _, b := range window[i+1:] {
			if a+b == target {
				return true
			}
		}
	}
	return false
}

func part2(nums []int, target int) int {
	for i := range nums {
		sum := nums[i]
		for j := i + 1; j < len(nums) && sum < target; j++ {
			if sum += nums[j]; sum == target {
				window := nums[i : j+1]
				return slices.Min(window) + slices.Max(window)
			}
		}
	}
	return -1
}
