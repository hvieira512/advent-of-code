package main

import (
	"fmt"
	"math"

	"github.com/hvieira512/aoc2024/cmd/utils"
)

const width, height = 101, 103

type robot struct{ px, py, vx, vy int }

func main() {
	var robots []robot
	for _, line := range utils.Lines("cmd/day14/input.txt") {
		var r robot
		fmt.Sscanf(line, "p=%d,%d v=%d,%d", &r.px, &r.py, &r.vx, &r.vy)
		robots = append(robots, r)
	}

	best, bestSecond := math.MaxInt, 0
	for second := range width * height {
		if sf := safety(robots, second); sf < best {
			best, bestSecond = sf, second
		}
	}

	fmt.Println("Part 1:", safety(robots, 100))
	fmt.Println("Part 2:", bestSecond)
}

func safety(robots []robot, seconds int) int {
	var quads [4]int
	for _, r := range robots {
		x := ((r.px+r.vx*seconds)%width + width) % width
		y := ((r.py+r.vy*seconds)%height + height) % height
		if x != width/2 && y != height/2 {
			quads[2*(x/(width/2+1))+y/(height/2+1)]++
		}
	}
	return quads[0] * quads[1] * quads[2] * quads[3]
}
