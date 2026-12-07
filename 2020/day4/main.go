package main

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/hvieira512/advent-of-code-2020/utils"
)

var rules = map[string]func(string) bool{
	"byr": func(v string) bool { return len(v) == 4 && between(v, 1920, 2002) },
	"iyr": func(v string) bool { return len(v) == 4 && between(v, 2010, 2020) },
	"eyr": func(v string) bool { return len(v) == 4 && between(v, 2020, 2030) },
	"hgt": func(v string) bool {
		if n, ok := strings.CutSuffix(v, "cm"); ok {
			return between(n, 150, 193)
		}
		n, ok := strings.CutSuffix(v, "in")
		return ok && between(n, 59, 76)
	},
	"hcl": regexp.MustCompile(`^#[0-9a-f]{6}$`).MatchString,
	"ecl": regexp.MustCompile(`^(amb|blu|brn|gry|grn|hzl|oth)$`).MatchString,
	"pid": regexp.MustCompile(`^[0-9]{9}$`).MatchString,
}

func between(v string, lo, hi int) bool {
	n, err := strconv.Atoi(v)
	return err == nil && n >= lo && n <= hi
}

func main() {
	part1, part2 := 0, 0

	for _, passport := range utils.ReadLinesBlocks("input.txt") {
		fields := map[string]string{}
		for _, field := range strings.Fields(passport) {
			key, value, _ := strings.Cut(field, ":")
			fields[key] = value
		}

		present, valid := true, true
		for key, check := range rules {
			value, ok := fields[key]
			present = present && ok
			valid = valid && ok && check(value)
		}

		if present {
			part1++
		}
		if valid {
			part2++
		}
	}

	fmt.Println("Part 1:", part1)
	fmt.Println("Part 2:", part2)
}
