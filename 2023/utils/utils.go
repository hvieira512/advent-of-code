package utils

import (
	"os"
	"strconv"
	"strings"
)

func ReadLines(path string) []string {
	raw, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	return strings.Split(strings.TrimSpace(string(raw)), "\n")
}

func Ints(s string) []int {
	var nums []int
	for _, field := range strings.Fields(s) {
		n, _ := strconv.Atoi(field)
		nums = append(nums, n)
	}
	return nums
}
