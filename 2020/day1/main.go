package main

import (
	"fmt"

	"github.com/hvieira512/advent-of-code-2020/utils"
)

func main() {
	nums := utils.Ints(utils.ReadLines("input.txt"))

	fmt.Println("Part 1:", part1(nums))
	fmt.Println("Part 2:", part2(nums))
}

func part1(nums []int) int {
	for i, a := range nums {
		for _, b := range nums[:i] {
			if a+b == 2020 {
				return a * b
			}
		}
	}
	return 0
}

func part2(nums []int) int {
	for i, a := range nums {
		for j, b := range nums[:i] {
			for _, c := range nums[:j] {
				if a+b+c == 2020 {
					return a * b * c
				}
			}
		}
	}
	return 0
}
