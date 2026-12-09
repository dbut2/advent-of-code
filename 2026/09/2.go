package main

import (
	"fmt"
	"slices"
	"strings"

	"github.com/dbut2/advent-of-code/pkg/space"
	. "github.com/dbut2/advent-of-code/pkg/std"
)

func solve(input Grid) int {
	connects := map[byte][]space.Direction{
		'|': {space.Up, space.Down},
		'-': {space.Left, space.Right},
		'F': {space.Down, space.Right},
		'7': {space.Down, space.Left},
		'L': {space.Up, space.Right},
		'J': {space.Up, space.Left},
	}

	// disjoint set of tiles joined by traces
	parent := map[space.Cell]space.Cell{}
	for cell := range input.Cells() {
		parent[cell] = cell
	}
	tiles := len(input.FindAll(func(_ space.Cell, v byte) bool { return v != '#' }))
	joined := 0

	for changed := true; changed; {
		changed = false

		for cell, v := range input.Cells() {
			if *v == '.' {
				var must, could []space.Direction
				for _, d := range []space.Direction{space.Up, space.Down, space.Left, space.Right} {
					neighbour := input.Get(cell.Move(d))
					if neighbour == nil {
						continue
					}

					a, b := cell, cell.Move(d)
					for parent[a] != a {
						a = parent[a]
					}
					for parent[b] != b {
						b = parent[b]
					}

					switch {
					case slices.Contains(connects[*neighbour], d.Multiply(-1)):
						must = append(must, d)
					// joining two tiles already on one trace closes a loop, which only works for the last join
					case *neighbour == '.' && (a != b || joined == tiles-1):
						could = append(could, d)
					}
				}

				dirs := must
				if len(must) < 2 {
					dirs = append(must, could...)
				}
				for shape, ds := range connects {
					if len(dirs) == 2 && slices.Contains(dirs, ds[0]) && slices.Contains(dirs, ds[1]) {
						*v = shape
						changed = true
					}
				}
			}

			for _, d := range connects[*v] {
				a, b := cell, cell.Move(d)
				for parent[a] != a {
					a = parent[a]
				}
				for parent[b] != b {
					b = parent[b]
				}
				if a != b {
					parent[a] = b
					joined++
				}
			}
		}
	}

	sum := 0
	for cell, v := range input.Cells() {
		if i := strings.IndexByte("|-F7LJ", *v); i >= 0 {
			sum += []int{2, 3, 5, 7, 11, 13}[i] * (1 + cell[1] + 1000*cell[0])
		}
	}
	return sum
}

func main() {
	h := New(solve)
	h.Expect(1, 662985)
	h.Expect(2, 50104)
	h.Expect(3, 2663193)
	h.Run()
}

// hack: resolve unused import for quicker first run
func init() {
	_ = Sum[int]
	_ = fmt.Println
}
