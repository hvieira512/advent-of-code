package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/hvieira512/advent-of-code-2020/utils"
)

func main() {
	rules, tickets := parse(utils.ReadLines("input.txt"))

	fmt.Println("Part 1:", part1(rules, tickets))
}

type Rule struct {
	start, end int
}

func parse(data []string) ([]Rule, [][]int) {
	var rules []Rule
	var tickets [][]int

	for _, ruleStr := range data[0 : slices.Index(data, "your ticket:")-1] {
		for part := range strings.SplitSeq(ruleStr, " ") {
			if !strings.Contains(part, "-") {
				continue
			}

			start, end, _ := strings.Cut(part, "-")
			min, _ := strconv.Atoi(start)
			max, _ := strconv.Atoi(end)
			rules = append(rules, Rule{min, max})
		}
	}
	for _, row := range data[slices.Index(data, "nearby tickets:")+1:] {
		ticketValues := strings.SplitSeq(row, ",")

		var ticket []int
		for valueStr := range ticketValues {
			value, _ := strconv.Atoi(valueStr)
			ticket = append(ticket, value)
		}
		tickets = append(tickets, ticket)
	}

	return rules, tickets
}

func valid(value int, rules []Rule) bool {
	for _, rule := range rules {
		if value >= rule.start && value <= rule.end {
			return true
		}
	}
	return false
}

func part1(rules []Rule, tickets [][]int) int {
	total := 0

	for _, ticket := range tickets {
		for _, value := range ticket {
			if !valid(value, rules) {
				total += value
			}
		}
	}

	return total
}
