package main

import (
	"fmt"
	"math"

	"github.com/dbut2/advent-of-code/pkg/graphs"
	"github.com/dbut2/advent-of-code/pkg/harness"
	"github.com/dbut2/advent-of-code/pkg/lists"
	"github.com/dbut2/advent-of-code/pkg/space"
)

func solve(input [][]int) string {
	//positions := []space.Cell{{11, 20}, {10, 22}, {12, 20}}
	positions := []space.Cell{{47, 30}, {29, 59}, {56, 35}}

	g := graphs.New[int]()
	for _, line := range input {
		from, to := line[0], line[1:]
		to[0] = -to[0]
		for _, t := range to {
			g.Connect(from, t, 1)
			g.Connect(t, from, 1)
		}
	}

	distances := map[int]map[int]int{}
	for corner, edges := range g.Edges {
		if len(edges) != 2 {
			continue
		}

		dist := map[int]int{corner: 0}
		queue := lists.Queue[int]{corner}
		for len(queue) > 0 {
			n := queue[0]
			queue = queue[1:]

			for next := range g.Edges[n] {
				if _, ok := dist[next]; ok {
					continue
				}
				dist[next] = dist[n] + 1
				queue = append(queue, next)
			}
		}
		distances[corner] = dist
	}

	side := int(math.Sqrt(float64(len(g.Nodes)))) - 1
	for _, da := range distances {
		for b, db := range distances {
			if da[b] != side {
				continue
			}

			cells := map[int]space.Cell{}
			for _, n := range []int{1, 2, 3, 2026} {
				left, right := da[n], db[n]
				y := (left + right - side) / 2
				x := left - y
				cells[n] = space.Cell{x, y}
			}

			offset := cells[1].DirectionTo(positions[0])
			if cells[2].Move(offset) != positions[1] || cells[3].Move(offset) != positions[2] {
				continue
			}

			p := cells[2026].Move(offset)
			return fmt.Sprintf("%d,%d", p[0], p[1])
		}
	}

	return ""
}

func main() {
	h := harness.New(solve)
	//h.Expect(1, "12,22")
	h.Run()
}
