package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"adventofcode/utils"
)

type hand struct {
	cards string
	bid   int
}

func strength(cards string, joker bool) string {
	order := "23456789TJQKA"
	if joker {
		order = "J23456789TQKA"
	}

	counts := map[rune]int{}
	jokers := 0
	for _, c := range cards {
		if joker && c == 'J' {
			jokers++
		} else {
			counts[c]++
		}
	}

	kind, most := 0, 0
	for _, n := range counts {
		kind += n * n
		most = max(most, n)
	}
	kind += (most+jokers)*(most+jokers) - most*most

	return string(rune('a'+kind)) + strings.Map(func(c rune) rune {
		return 'a' + rune(strings.IndexRune(order, c))
	}, cards)
}

func winnings(hands []hand, joker bool) int {
	slices.SortFunc(hands, func(a, b hand) int {
		return strings.Compare(strength(a.cards, joker), strength(b.cards, joker))
	})

	total := 0
	for i, h := range hands {
		total += (i + 1) * h.bid
	}
	return total
}

func main() {
	var hands []hand
	for _, line := range utils.ReadLines("input.txt") {
		cards, bid, _ := strings.Cut(line, " ")
		n, _ := strconv.Atoi(bid)
		hands = append(hands, hand{cards, n})
	}

	fmt.Println("Part 1:", winnings(hands, false))
	fmt.Println("Part 2:", winnings(hands, true))
}
