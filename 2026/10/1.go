package main

import (
	"fmt"
	"math"

	"github.com/dbut2/advent-of-code/pkg/graphs"
	. "github.com/dbut2/advent-of-code/pkg/std"
)

func solve(inputs []Grid) int {
	total := 1

	for _, input := range inputs {
		distance := 0

		robots := Set[Cell]{}
		shelters := Set[Cell]{}

		g := graphs.New[Cell]()

		for cell, v := range input.Cells() {
			if *v == '#' {
				continue
			}
			if *v == '@' {
				robots.Add(cell)
			}
			if *v == 'S' {
				shelters.Add(cell)
			}

			for n, w := range input.Adjacent(cell) {
				if !input.Inside(n) {
					continue
				}
				if *w == '#' {
					continue
				}
				g.Connect(cell, n, 1)
				g.Connect(n, cell, 1)
			}
		}

		distances := map[Cell]map[Cell]int{}
		for r := range robots.Seq {
			distances[r] = map[Cell]int{}
			for s := range shelters.Seq {
				if d := g.Minimise(r, s); d != -1 {
					distances[r][s] = d
				}
			}
		}

		// each robot needs its own shelter, so try every assignment
		taken := Set[Cell]{}
		var dfs func([]Cell) int
		dfs = func(left []Cell) int {
			if len(left) == 0 {
				return 0
			}

			best := math.MaxInt
			for s, d := range distances[left[0]] {
				if taken.Contains(s) {
					continue
				}
				taken.Add(s)
				if rest := dfs(left[1:]); rest != math.MaxInt {
					best = min(best, d+rest)
				}
				taken.Remove(s)
			}
			return best
		}
		distance = dfs(robots.Slice())

		total *= distance
	}

	return total
}

func main() {
	h := New(solve)
	h.Expect(1, 48384)
	h.Run()
}

// hack: resolve unused import for quicker first run
func init() {
	_ = Sum[int]
	_ = fmt.Println
}
