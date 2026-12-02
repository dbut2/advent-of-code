package main

import (
	"github.com/dbut2/advent-of-code/pkg/harness"
)

func solve(input []int) int {
	counts := map[int]int{}
	for _, n := range input {
		counts[n]++
	}

	a, b, c := input[0], input[1], input[2]
	for n, count := range counts {
		if count < counts[a] {
			a, b, c = n, a, b
			continue
		}

		if count < counts[b] {
			b, c = n, b
			continue
		}

		if count < counts[c] {
			c = n
			continue
		}
	}

	return a * b * c
}

func main() {
	h := harness.New(solve)
	h.Expect(1, 193050)
	h.Run()
}
