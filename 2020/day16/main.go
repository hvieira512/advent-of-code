package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"github.com/hvieira512/advent-of-code-2020/utils"
)

func main() {
	rules, mine, tickets := parse(utils.ReadLines("input.txt"))

	fmt.Println("Part 1:", part1(rules, tickets))
	fmt.Println("Part 2:", part2(rules, mine, tickets))
}

type Rule struct {
	name   string
	ranges [][2]int
}

func (r Rule) matches(value int) bool {
	for _, rg := range r.ranges {
		if value >= rg[0] && value <= rg[1] {
			return true
		}
	}
	return false
}

func parseTicket(line string) []int {
	var ticket []int
	for value := range strings.SplitSeq(line, ",") {
		n, _ := strconv.Atoi(value)
		ticket = append(ticket, n)
	}
	return ticket
}

func parse(data []string) (rules []Rule, mine []int, tickets [][]int) {
	yourTicket := slices.Index(data, "your ticket:")
	nearbyTickets := slices.Index(data, "nearby tickets:")

	for _, line := range data[:yourTicket-1] {
		name, ranges, _ := strings.Cut(line, ":")
		rule := Rule{name: name}

		for part := range strings.SplitSeq(ranges, " or ") {
			start, end, _ := strings.Cut(part, "-")
			min, _ := strconv.Atoi(start)
			max, _ := strconv.Atoi(end)
			rule.ranges = append(rule.ranges, [2]int{min, max})
		}

		rules = append(rules, rule)
	}

	mine = parseTicket(data[yourTicket+1])

	for _, line := range data[nearbyTickets+1:] {
		tickets = append(tickets, parseTicket(line))
	}

	return
}

func validForAnyRule(value int, rules []Rule) bool {
	for _, rule := range rules {
		if rule.matches(value) {
			return true
		}
	}
	return false
}

func validTicket(ticket []int, rules []Rule) bool {
	for _, value := range ticket {
		if !validForAnyRule(value, rules) {
			return false
		}
	}
	return true
}

func part1(rules []Rule, tickets [][]int) int {
	total := 0

	for _, ticket := range tickets {
		for _, value := range ticket {
			if !validForAnyRule(value, rules) {
				total += value
			}
		}
	}

	return total
}

func part2(rules []Rule, mine []int, tickets [][]int) int64 {
	tickets = slices.DeleteFunc(tickets, func(ticket []int) bool {
		return !validTicket(ticket, rules)
	})
	tickets = append(tickets, mine)

	// Find possible rules for each column.
	possible := make([]map[int]bool, len(mine))

	for col := range mine {
		possible[col] = make(map[int]bool)

		for i, rule := range rules {
			if slices.ContainsFunc(tickets, func(ticket []int) bool {
				return !rule.matches(ticket[col])
			}) {
				continue
			}

			possible[col][i] = true
		}
	}

	assigned := make(map[int]int)

	for len(assigned) < len(mine) {
		for col, candidates := range possible {
			if len(candidates) != 1 {
				continue
			}

			var ruleIndex int
			for i := range candidates {
				ruleIndex = i
			}

			assigned[col] = ruleIndex

			for otherCol := range possible {
				delete(possible[otherCol], ruleIndex)
			}
		}
	}

	var total int64 = 1

	for col, ruleIndex := range assigned {
		if strings.HasPrefix(rules[ruleIndex].name, "departure") {
			total *= int64(mine[col])
		}
	}

	return total
}
