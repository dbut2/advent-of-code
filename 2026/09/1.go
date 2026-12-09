package main

import (
	"fmt"
	"math/bits"
	"strings"

	"github.com/dbut2/advent-of-code/pkg/space"
	. "github.com/dbut2/advent-of-code/pkg/std"
)

// | takes 2 microseconds to print.
//- takes 3 microseconds to print.
//F takes 5 microseconds to print.
//7 takes 7 microseconds to print.
//L takes 11 microseconds to print.
//J takes 13 microseconds to print.

func solve(input Grid) int {
	dirs := []space.Direction{space.Up, space.Down, space.Left, space.Right}
	conns := []string{"|LJ", "|F7", "-7J", "-FL"}
	shapes := map[int]byte{0b0011: '|', 0b1100: '-', 0b1010: 'F', 0b0110: '7', 0b1001: 'L', 0b0101: 'J'}

	for changed := true; changed; {
		changed = false

		for cell, v := range input.Cells() {
			if *v != '.' {
				continue
			}

			must, can := 0, 0
			for i, d := range dirs {
				switch n := input.Get(cell.Move(d)); {
				case n == nil || *n == '#':
				case *n == '.':
					can |= 1 << i
				case strings.IndexByte(conns[i^1], *n) >= 0:
					must |= 1 << i
					can |= 1 << i
				}
			}

			switch {
			case bits.OnesCount(uint(must)) == 2:
				*v = shapes[must]
			case bits.OnesCount(uint(can)) == 2:
				*v = shapes[can]
			default:
				continue
			}
			changed = true
		}
	}

	total := 0
	for cell, v := range input.Cells() {
		if i := strings.IndexByte("|-F7LJ", *v); i >= 0 {
			total += []int{2, 3, 5, 7, 11, 13}[i] * (1 + cell[1] + 1000*cell[0])
		}
	}
	return total
}

func main() {
	h := New(solve)
	h.Expect(1, 290521)
	h.Expect(2, 50104)
	h.Expect(3, 1853455)
	h.Run()
}

// hack: resolve unused import for quicker first run
func init() {
	_ = Sum[int]
	_ = fmt.Println
}
