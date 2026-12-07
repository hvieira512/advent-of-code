package main

import (
	"fmt"

	"github.com/hvieira512/advent-of-code-2019/utils"
)

func main() {
	program := utils.ReadProgram("input.txt")

	for part, id := range []int{1, 5} {
		outputs := utils.NewIntcode(program).Run(id)
		fmt.Printf("Part %d: %d\n", part+1, outputs[len(outputs)-1])
	}
}
