package main

import (
	"github.com/dbut2/advent-of-code/pkg/harness"
	"github.com/dbut2/advent-of-code/pkg/space"
	. "github.com/dbut2/advent-of-code/pkg/std"
)

func solve(input Grid) int {
	count := 0

	cells := input.FindAll(func(cell space.Cell, b byte) bool {
		return b == '#'
	})

	for _, a := range cells {
		for _, b := range cells {
			if a == b {
				continue
			}

			// for all pairs of # in the input, find the direction vector
			// between the two, then follow that path around in a square
			dir := a.DirectionTo(b)
			c := b.Move(dir.Rotate())
			d := c.Move(dir.Rotate().Rotate())

			if v := input.Get(c); v == nil || *v != '#' {
				continue
			}
			if v := input.Get(d); v == nil || *v != '#' {
				continue
			}

			count++
		}
	}

	// given a square a->b->c->d, we find this square 4 times from (a,b),(b,c)...
	return count / 4
}

func main() {
	h := harness.New(solve)
	h.Expect(3, 1)
	h.Expect(4, 5)
	h.Run()
}
