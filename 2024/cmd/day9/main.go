package main

import (
	"fmt"
	"strings"

	"github.com/hvieira512/aoc2024/cmd/utils"
)

type span struct{ pos, size int }

func main() {
	diskmap := strings.TrimSpace(utils.Lines("cmd/day9/input.txt")[0])

	var disk []int
	var files, blanks []span
	for i, ch := range diskmap {
		n := int(ch - '0')
		id := -1
		if i%2 == 0 {
			id = i / 2
			files = append(files, span{len(disk), n})
		} else if n > 0 {
			blanks = append(blanks, span{len(disk), n})
		}
		for range n {
			disk = append(disk, id)
		}
	}

	fmt.Println("Part 1:", compact(disk))
	fmt.Println("Part 2:", defrag(files, blanks))
}

func compact(disk []int) int {
	sum := 0
	for i, j := 0, len(disk)-1; i <= j; i++ {
		for disk[i] == -1 && i < j {
			if disk[j] != -1 {
				disk[i], disk[j] = disk[j], -1
			}
			j--
		}
		if disk[i] != -1 {
			sum += i * disk[i]
		}
	}
	return sum
}

func defrag(files, blanks []span) int {
	sum := 0
	for id := len(files) - 1; id >= 0; id-- {
		f := &files[id]
		for i, b := range blanks {
			if b.pos >= f.pos {
				blanks = blanks[:i]
				break
			}
			if f.size <= b.size {
				f.pos = b.pos
				blanks[i] = span{b.pos + f.size, b.size - f.size}
				break
			}
		}
		for x := f.pos; x < f.pos+f.size; x++ {
			sum += id * x
		}
	}
	return sum
}
