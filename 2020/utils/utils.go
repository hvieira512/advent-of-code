package utils

import (
	"os"
	"strconv"
	"strings"
)

func read(path, sep string) []string {
	raw, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	return strings.Split(strings.TrimSpace(string(raw)), sep)
}

func ReadLines(path string) []string {
	return read(path, "\n")
}

func ReadLinesBlocks(path string) []string {
	return read(path, "\n\n")
}

func Ints(strs []string) []int {
	nums := make([]int, len(strs))
	for i, s := range strs {
		nums[i], _ = strconv.Atoi(s)
	}
	return nums
}

func Abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
