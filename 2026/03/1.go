package main

import (
	"github.com/dbut2/advent-of-code/pkg/harness"
)

func solve(input [][]byte) int {
	count := 0

	for x0, line := range input {
		for y0 := 0; y0 < len(line); y0++ {
			if line[y0] != '#' {
				continue
			}

			for y1 := y0 + 1; y1 < len(line); y1++ {
				if line[y1] != '#' {
					continue
				}

				// for two cells on a line x0, determine where line x1 is that forms a square
				x1 := x0 + y1 - y0
				if x1 >= len(input) {
					continue
				}

				if input[x1][y0] == '#' && input[x1][y1] == '#' {
					count++
				}
			}
		}

	}

	return count
}

func main() {
	h := harness.New(solve)
	h.Expect(1, 2)
	h.Expect(2, 30)
	h.Run()
}
