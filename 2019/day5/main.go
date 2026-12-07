package main

import (
	"fmt"

	"github.com/hvieira512/advent-of-code-2019/utils"
)

func main() {
	outputs := utils.Intcode(utils.ReadProgram("input.txt"), 1)
	fmt.Println("Part 1:", outputs[len(outputs)-1])
}
