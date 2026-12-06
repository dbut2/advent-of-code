package main

import (
	"github.com/dbut2/advent-of-code/pkg/graphs"
	"github.com/dbut2/advent-of-code/pkg/harness"
	"github.com/dbut2/advent-of-code/pkg/lists"
	"github.com/dbut2/advent-of-code/pkg/sets"
)

func solve(input [][]int) int {
	g := graphs.New[int]()
	for _, line := range input {
		from, to := line[0], line[1:]
		to[0] = -to[0]
		for _, t := range to {
			g.Connect(from, t, 1)
			g.Connect(t, from, 1)
		}
	}

	queue := lists.Queue[int]{}
	seen := sets.Set[int]{}
	for n, edges := range g.Edges {
		if len(edges) < 4 {
			queue = append(queue, n)
			seen.Add(n)
		}
	}

	last := 0
	for len(queue) > 0 {
		n := queue[0]
		queue = queue[1:]
		last = n

		for next := range g.Edges[n] {
			if seen[next] {
				continue
			}
			seen.Add(next)
			queue = append(queue, next)
		}
	}

	return last
}

func main() {
	h := harness.New(solve)
	h.Expect(1, 6)
	h.Run()
}
