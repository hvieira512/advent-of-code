package main

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/hvieira512/advent-of-code-2020/utils"
)

type rules map[string]map[string]int

var bagPattern = regexp.MustCompile(`(\d+) (\w+ \w+) bags?`)

func main() {
	r := rules{}
	for _, line := range utils.ReadLines("input.txt") {
		color, contents, _ := strings.Cut(line, " bags contain ")
		r[color] = map[string]int{}
		for _, m := range bagPattern.FindAllStringSubmatch(contents, -1) {
			r[color][m[2]], _ = strconv.Atoi(m[1])
		}
	}

	containers := 0
	for color := range r {
		if r.contains(color, "shiny gold") {
			containers++
		}
	}

	fmt.Println("Part 1:", containers)
	fmt.Println("Part 2:", r.count("shiny gold"))
}

func (r rules) contains(outer, target string) bool {
	for inner := range r[outer] {
		if inner == target || r.contains(inner, target) {
			return true
		}
	}
	return false
}

func (r rules) count(color string) int {
	total := 0
	for inner, n := range r[color] {
		total += n * (1 + r.count(inner))
	}
	return total
}
